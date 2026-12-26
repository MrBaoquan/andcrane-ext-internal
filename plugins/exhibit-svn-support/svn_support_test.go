package main

import (
	"context"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestSVNSupportDraftUsesProjectFactsAndIdentifiesGaps(t *testing.T) {
	draft, err := previewSVNReply("需要填项目表吗？谁建项目和展项仓库？平面资源是 Unity 还是 UE？提交后怎么交接和通知？",
		"12 月 3 日群内确认：设计侧在网页建展项仓库，制作并提交资源。无需填写项目表，提交流程沿用原方式。")
	if err != nil || draft.State != "draft" || !strings.Contains(draft.Text, "无需填写项目表") ||
		!strings.Contains(draft.ReviewReason, "引擎") || len(draft.References) < 2 ||
		draft.References[0].Title != "本次提供的项目流程确认" {
		t.Fatalf("expected draft with explicit gaps and source: %+v, %v", draft, err)
	}
}

func TestSVNNotificationDiagnosisPreservesSourcesAndFollowUp(t *testing.T) {
	withAgentProjects(t, exampleRegistry(t))
	in := svnDiagnosticRequest{ProjectID: "gallery", FeedbackID: "room:message-1", SourceKind: "group", Exhibit: "演示展项", Revision: "r297", Notification: "queued", Binding: "enabled", TargetGroup: "演示群"}
	result, err := diagnoseSVN(in)
	if err != nil || len(result.Checks) != 3 || result.Checks[0].Status != "missing" ||
		!strings.Contains(result.Checks[1].Fact, "送达待核对") || !strings.Contains(result.Checks[2].Fact, "演示群") {
		t.Fatalf("bad diagnostic result: %+v, %v", result, err)
	}
	invalid := in
	invalid.Revision = ""
	if _, err := diagnoseSVN(invalid); err == nil {
		t.Fatal("notification status was accepted without a revision")
	}

	first := requestFollowUp(t, in)
	if !strings.Contains(first.Draft, "已排队") || len(first.MessageRefs) != 1 || first.Todo.MessageRef != in.FeedbackID {
		t.Fatalf("follow-up lost the diagnosis or original message: %+v", first)
	}

	// Progress belongs exclusively to the host. The UI test also verifies
	// that re-ingesting this unchanged body preserves a needs_me receipt.
	in.Notification = "failed"
	next := requestFollowUp(t, in)
	if next.Todo != first.Todo || !strings.Contains(next.Draft, "投递失败") || len(next.MessageRefs) != 1 || next.MessageRefs[0] != in.FeedbackID {
		t.Fatalf("diagnosis refresh changed event identity or provenance: %+v", next)
	}
	for _, check := range result.Checks {
		if !strings.Contains(next.Draft, check.Source) {
			t.Fatalf("missing provenance %s", check.Source)
		}
	}
}

func TestSVNDiagnosticReadsRealLocalWorkingCopy(t *testing.T) {
	for _, name := range []string{"svn", "svnadmin"} {
		if _, err := exec.LookPath(name); err != nil {
			t.Skipf("missing %s", name)
		}
	}
	root := t.TempDir()
	repository := filepath.Join(root, "repo")
	copyPath := filepath.Join(root, "work@copy")
	for _, cmd := range []*exec.Cmd{
		exec.Command("svnadmin", "create", repository),
		exec.Command("svn", "mkdir", "-m", "initialize", localSVNTestURL(repository)+"/exhibit"),
		exec.Command("svn", "checkout", localSVNTestURL(repository)+"/exhibit", copyPath),
	} {
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%s: %v %s", cmd.Path, err, out)
		}
	}
	evidence := readLocalSVNRevision(context.Background(), copyPath, "297")
	if evidence.Status != "local" || !strings.Contains(evidence.Fact, "修订 r1，报障提到 r297") {
		t.Fatalf("wrong SVN revision provenance: %+v", evidence)
	}
}

func localSVNTestURL(path string) string {
	path = filepath.ToSlash(path)
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	return "file://" + strings.ReplaceAll(path, " ", "%20")
}
