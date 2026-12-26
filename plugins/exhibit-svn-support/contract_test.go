package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/MrBaoquan/himind-extensions/sdk/jsonrpc"
)

func exampleRegistry(t *testing.T) agentWorkspace {
	t.Helper()
	return agentWorkspace{
		Revision:   "demo",
		Projects:   []agentProject{{"gallery", "演示项目", "active"}, {"other", "另一项目", "active"}, {"old", "已归档", "archived"}},
		Workspaces: []agentWorkspaceBinding{{"work", "gallery", t.TempDir()}, {"other-work", "other", t.TempDir()}},
	}
}

func withAgentProjects(t *testing.T, snap agentWorkspace) {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var request struct {
			Capability string
			Input      map[string]any
		}
		if r.Method != "POST" || r.URL.Path != "/invoke" || json.NewDecoder(r.Body).Decode(&request) != nil ||
			request.Capability != "workspace.registry.project.list" || request.Input == nil || len(request.Input) > 0 {
			t.Error("unexpected broker request")
			w.WriteHeader(400)
			return
		}
		if err := json.NewEncoder(w).Encode(map[string]any{"result": snap}); err != nil {
			t.Error(err)
		}
	}))
	t.Cleanup(server.Close)
	t.Setenv("HIMIND_CAPABILITY_BROKER_URL", server.URL+"/invoke")
	t.Setenv("HIMIND_CAPABILITY_BROKER_TOKEN", "fixture")
}

func requestFollowUp(t *testing.T, in svnDiagnosticRequest) followUp {
	t.Helper()
	req, err := jsonrpc.NewRequest(1, namespace+"follow-up", map[string]any{"diagnostic": in})
	if err != nil {
		t.Fatal(err)
	}
	data, rpcErr := handle(req)
	if rpcErr != nil {
		t.Fatal(rpcErr)
	}
	return data.(followUp)
}

func TestRegistrationAndReadOnlyContract(t *testing.T) {
	manifest, err := os.ReadFile("plugin.json")
	if err != nil {
		t.Fatal(err)
	}
	var plugin struct {
		ID           string
		Distribution []string `json:"distribution_targets"`
		Permissions  []string
		Dependencies []string `json:"capability_dependencies"`
		Contributes  struct {
			Views []struct {
				External []string `json:"external_capabilities"`
			}
		}
		Capabilities []struct {
			ID   string
			Risk string `json:"risk_level"`
		}
	}
	if err = json.Unmarshal(manifest, &plugin); err != nil {
		t.Fatal(err)
	}
	if plugin.ID != "com.himind.exhibit-svn-support" || !slices.Equal(plugin.Distribution, []string{"workbench"}) ||
		!slices.Equal(plugin.Permissions, []string{"filesystem.workspace.read"}) ||
		!slices.Equal(plugin.Dependencies, []string{"workspace.registry.project.list"}) ||
		len(plugin.Contributes.Views) != 1 || !slices.Equal(plugin.Contributes.Views[0].External, []string{"host.todo.ingest.v1"}) {
		t.Fatal("the workbench-only, read-only boundary changed")
	}
	var names []string
	for _, c := range plugin.Capabilities {
		if c.Risk != "read_only" {
			t.Errorf("unexpected risk for %s", c.ID)
		}
		names = append(names, c.ID)
	}
	slices.Sort(names)
	if !slices.Equal(names, []string{namespace + "follow-up", namespace + "inspect", namespace + "preview", namespace + "projects"}) {
		t.Fatal(names)
	}
}

func TestRegisteredDirectoriesAndProvenance(t *testing.T) {
	snap := exampleRegistry(t)
	withAgentProjects(t, snap)
	result, err := handle(jsonrpc.Request{Method: namespace + "projects", Params: json.RawMessage("{}")})
	if err != nil {
		t.Fatal(err)
	}
	choices := result.([]projectChoice)
	data, _ := json.Marshal(choices)
	if len(choices) != 2 || len(choices[0].Directories) != 1 || choices[0].Directories[0].ID != "work" ||
		strings.Contains(string(data), `"path"`) || !strings.Contains(string(data), `"id":"gallery"`) {
		t.Fatalf("unexpected registry projection: %s", data)
	}
	r, fail := diagnoseSVN(svnDiagnosticRequest{ProjectID: "gallery", WorkspaceID: "work"})
	if fail != nil || r.Project != "演示项目" || r.Checks[0].Status != "unavailable" {
		t.Fatalf("%+v %v", r, fail)
	}
	for _, bad := range []svnDiagnosticRequest{
		{ProjectID: "old"}, {ProjectID: "absent"}, {WorkspaceID: "work"}, {ProjectID: "gallery", WorkspaceID: "other-work"},
		{FeedbackID: "message"}, {FeedbackID: "private", SourceKind: "private"}, {SourceKind: "group"},
		{Revision: "0"}, {Revision: "r123\n"}, {Revision: "--password"}, {Revision: "1234567890123456789"},
		{Binding: "enabled"}, {Binding: "not-a-binding"}, {Notification: "invalid"}, {Notification: "failed", Revision: "10"},
		{Exhibit: "a\nb"}, {TargetGroup: strings.Repeat("界", 121)},
	} {
		if _, err := diagnoseSVN(bad); err == nil {
			t.Errorf("accepted invalid evidence %+v", bad)
		}
	}
}

func TestRejectUnregisteredInputsAndCallerState(t *testing.T) {
	t.Setenv("HIMIND_CAPABILITY_BROKER_URL", "")
	for _, test := range []struct{ method, params string }{
		{"projects", `{}`}, {"projects", `{"log_root":"secret"}`}, {"inspect", `{"diagnostic":{"project_id":"gallery"}}`},
		{"inspect", `{"diagnostic":{"path":"local"}}`}, {"inspect", `{"diagnostic":{"work_item_id":"wi-1"}}`},
		{"inspect", `{"diagnostic":{"source":{"private":true}}}`}, {"inspect", `null`}, {"inspect", `{"diagnostic":null}`},
		{"follow-up", `{"diagnostic":{},"status":"done"}`}, {"follow-up", `{"diagnostic":{"exhibit":"a","revision":"10"}}`},
		{"preview", `{"text":"  "}`}, {"host.todo.ingest.v1", `{}`},
	} {
		if _, err := handle(jsonrpc.Request{Method: namespace + test.method, Params: json.RawMessage(test.params)}); err == nil {
			t.Errorf("accepted %s %s", test.method, test.params)
		}
	}
}

func TestRejectIncompleteWorkspaceOrDuplicateIdentity(t *testing.T) {
	for label, mutate := range map[string]func(*agentWorkspace){
		"missing":    func(s *agentWorkspace) { s.Revision = "" },
		"incomplete": func(s *agentWorkspace) { s.Workspaces = nil },
		"project":    func(s *agentWorkspace) { s.Projects[1].ID = "gallery" },
		"unknown":    func(s *agentWorkspace) { s.Workspaces[0].ProjectID = "unknown" },
		"directory":  func(s *agentWorkspace) { s.Workspaces[1].ID = "work" },
	} {
		t.Run(label, func(t *testing.T) {
			s := exampleRegistry(t)
			mutate(&s)
			withAgentProjects(t, s)
			if _, err := loadAgentWorkspace(context.Background()); err == nil {
				t.Error("accepted malformed registry")
			}
		})
	}
	for _, path := range []string{"..", "file:///repo", "//server/share", "https://example.invalid/project", filepath.Join(t.TempDir(), "missing")} {
		if safeDirectory(path) {
			t.Errorf("unexpected local directory %q", path)
		}
	}
}

func TestStableReportedRevisionAndIndependentProjects(t *testing.T) {
	withAgentProjects(t, exampleRegistry(t))
	in := svnDiagnosticRequest{ProjectID: "gallery", Exhibit: "体验区", Revision: "r10"}
	first := requestFollowUp(t, in)
	if first.Todo.MessageRef != "" || first.Todo.Kind != "human" || first.Todo.SourceChannel != "exhibit-svn" ||
		!strings.Contains(first.Todo.Summary, "体验区 r10") {
		t.Fatal(first)
	}
	in.Revision = "10"
	in.Binding = "unbound"
	again := requestFollowUp(t, in)
	if again.Todo != first.Todo || again.Draft == first.Draft {
		t.Fatal("evidence refresh changed the incident")
	}
	in.ProjectID = "other"
	if requestFollowUp(t, in).Todo.SourceRef == first.Todo.SourceRef {
		t.Fatal("different project incidents collided")
	}
	in.FeedbackID, in.SourceKind = "room:ref", "group"
	group := requestFollowUp(t, in)
	in.ProjectID = "gallery"
	if requestFollowUp(t, in).Todo.SourceRef != group.Todo.SourceRef {
		t.Fatal("project change bypassed host conflict detection")
	}
	if _, err := prepareFollowUp(svnDiagnostic{ProjectID: "gallery", Exhibit: "体验区"}); err == nil {
		t.Fatal("accepted ambiguous incident")
	}
}

func TestNotificationAndBindingRemainReported(t *testing.T) {
	for _, notification := range []string{"not_found", "queued", "not_key", "policy_disabled", "not_configured", "failed", "delivered"} {
		for _, binding := range []string{"enabled", "paused", "unbound"} {
			in := svnDiagnosticRequest{Exhibit: "展项", Revision: "R10", Notification: notification, Binding: binding, TargetGroup: "测试群"}
			result, err := diagnoseSVN(in)
			if err != nil || result.Checks[0].Status != "missing" || result.Checks[1].Status != "reported" || result.Checks[2].Status != "reported" {
				t.Errorf("incorrect evidence classification %s %s: %v", notification, binding, err)
			}
		}
	}
}

func TestApprovedHelpExcerptsRequireReview(t *testing.T) {
	var pack topicPack
	var rules []ruleSet
	if json.Unmarshal(topicData, &pack) != nil || json.Unmarshal(ruleData, &rules) != nil || len(pack.Topics) != 6 ||
		len(rules) != 1 || len(rules[0].Rules) != 2 || len(svnSupportArticles(productName)) != 3 {
		t.Fatal("SVN corpus incomplete")
	}
	check := func(question string) {
		t.Helper()
		req, _ := jsonrpc.NewRequest(1, namespace+"preview", map[string]string{"text": question + "？"})
		data, err := handle(req)
		if err != nil {
			t.Fatal(err)
		}
		got := data.(supportReply)
		if got.State != "draft" || got.Text == "" || got.ReviewReason == "" || len(got.References) == 0 ||
			!strings.HasPrefix(got.References[0].URL, svnHelpRoot) {
			t.Errorf("missing evidence for %q: %+v", question, got)
		}
	}
	for _, topic := range pack.Topics {
		for _, intent := range topic.Intents {
			check(intent.Canonical)
			for _, example := range intent.Examples {
				check(example)
			}
		}
	}
	for _, rule := range rules[0].Rules {
		for _, question := range rule.Questions {
			check(question)
		}
	}
	review, err := previewSVNReply("谁负责建库？", "")
	if err != nil || review.State != "manual_review" || review.Text != "" || len(review.References) == 0 {
		t.Fatal(review)
	}
	if _, err := previewSVNReply(strings.Repeat("问", 1501), ""); err == nil {
		t.Error("accepted oversized question")
	}
	if _, err := previewSVNReply("提问", strings.Repeat("文", 3001)); err == nil {
		t.Error("accepted oversized facts")
	}
}
