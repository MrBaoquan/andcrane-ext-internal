package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/MrBaoquan/himind-extensions/sdk/jsonrpc"
)

const namespace = "exhibit-svn-support."

func main() {
	if err := jsonrpc.Serve(os.Stdin, os.Stdout, handle); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func decode(params json.RawMessage, value any) bool {
	raw := bytes.TrimSpace(params)
	if len(raw) == 0 || raw[0] != '{' || !json.Valid(raw) {
		return false
	}
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	return d.Decode(value) == nil
}

func handle(req jsonrpc.Request) (any, *jsonrpc.Error) {
	invalid := jsonrpc.InvalidParams("请检查参数，仅可使用登记项目与目录编号")
	switch req.Method {
	case namespace + "projects":
		if !decode(req.Params, &struct{}{}) {
			return nil, invalid
		}
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		snap, err := loadAgentWorkspace(ctx)
		if err != nil {
			return nil, jsonrpc.InternalError("无法读取项目登记，请在 Agent 中确认访问权限并重试")
		}
		return snap.choices(), nil
	case namespace + "inspect", namespace + "follow-up":
		var in struct {
			Diagnostic *svnDiagnosticRequest `json:"diagnostic"`
		}
		if !decode(req.Params, &in) || in.Diagnostic == nil {
			return nil, invalid
		}
		// Re-evaluate on follow-up. Never accept a diagnosis supplied by a view.
		result, err := diagnoseSVN(*in.Diagnostic)
		if err != nil {
			return nil, jsonrpc.InvalidParams(err.Error())
		}
		if req.Method == namespace+"inspect" {
			return result, nil
		}
		draft, err := prepareFollowUp(result)
		if err != nil {
			return nil, jsonrpc.InvalidParams(err.Error())
		}
		return draft, nil
	case namespace + "preview":
		var in struct {
			Text         string `json:"text"`
			ProjectFacts string `json:"project_facts"`
		}
		if !decode(req.Params, &in) {
			return nil, invalid
		}
		reply, err := previewSVNReply(in.Text, in.ProjectFacts)
		if err != nil {
			return nil, jsonrpc.InvalidParams(err.Error())
		}
		return reply, nil
	default:
		return nil, &jsonrpc.Error{Code: -32601, Message: "未知的展项 SVN 能力"}
	}
}

// The view may send ONLY Todo after a separate confirmation. The host owns
// identity, project authorization, deduplication, status and all transitions.
type todoInput struct {
	SourceChannel string `json:"source_channel"`
	SourceRef     string `json:"source_ref"`
	ProjectID     string `json:"project_id"`
	Kind          string `json:"kind"`
	Summary       string `json:"summary"`
	MessageRef    string `json:"message_ref,omitempty"`
}

type followUp struct {
	Draft       string    `json:"draft"`
	MessageRefs []string  `json:"message_refs"`
	Todo        todoInput `json:"todo"`
}

func prepareFollowUp(result svnDiagnostic) (followUp, error) {
	if result.ProjectID == "" {
		return followUp{}, errors.New("跟进前请先选择已登记的项目")
	}
	// Changing evidence (e.g. queued → failed) refreshes the review draft
	// locally without changing the event or overwriting host-owned progress.
	key := []string{"revision", result.ProjectID, result.Exhibit, result.Revision}
	refs := []string{}
	if result.FeedbackID != "" {
		key = []string{"group", result.FeedbackID}
		refs = append(refs, result.FeedbackID)
	} else if result.Revision == "" || result.Exhibit == "" {
		return followUp{}, errors.New("跟进需要展项和修订号，或可唯一标识原消息的群消息引用")
	}
	encoded, _ := json.Marshal(key)
	title := "核查 SVN 提交后的钉钉通知"
	if result.Exhibit != "" {
		title += " · " + result.Exhibit
	}
	if result.Revision != "" {
		title += " r" + result.Revision
	}
	return followUp{Draft: result.followUpNotes(), MessageRefs: refs, Todo: todoInput{
		SourceChannel: "exhibit-svn", SourceRef: fmt.Sprintf("%x", sha256.Sum256(encoded)),
		ProjectID: result.ProjectID, Kind: "human", Summary: title, MessageRef: result.FeedbackID,
	}}, nil
}
