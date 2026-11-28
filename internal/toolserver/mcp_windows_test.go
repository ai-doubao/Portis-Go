package toolserver

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/ai-doubao/Portis-Go/internal/approval"
	"github.com/ai-doubao/Portis-Go/internal/ipc"
	"github.com/ai-doubao/Portis-Go/internal/sshrun"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const testAlias = "研发 / Dev #01"

type fakeAdapter struct{ sent string }

func (*fakeAdapter) Hosts(context.Context, string) (ipc.Response, error) {
	return ipc.Response{Reply: approval.Reply{Status: "ok"}, Hosts: []string{testAlias}}, nil
}

func (f *fakeAdapter) Run(_ context.Context, key, line string) (ipc.Response, error) {
	f.sent = key + " " + line
	code := 7
	return ipc.Response{Reply: approval.Reply{Status: "completed", Result: &sshrun.Result{ExitCode: &code, Stdout: "done\n"}}}, nil
}

func TestMCPTools(t *testing.T) {
	adapter := &fakeAdapter{}
	server := New("test", adapter, func() (string, error) { return "pairing-key", nil })
	s, c := mcp.NewInMemoryTransports()
	ss, err := server.Connect(t.Context(), s, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer ss.Close()
	client := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "1"}, nil)
	cs, err := client.Connect(t.Context(), c, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer cs.Close()
	tools, err := cs.ListTools(t.Context(), nil)
	if err != nil || len(tools.Tools) != 2 {
		t.Fatalf("list tools=%v, %v", tools, err)
	}
	hosts, err := cs.CallTool(t.Context(), &mcp.CallToolParams{Name: "list_hosts"})
	if err != nil || hosts.IsError || len(hosts.Content) != 1 || hosts.Content[0].(*mcp.TextContent).Text != `{"hosts":["`+testAlias+`"]}` {
		t.Fatalf("list hosts=%v, %v", hosts, err)
	}
	line := "[remote ssh][" + testAlias + "] pwd"
	reply, err := cs.CallTool(t.Context(), &mcp.CallToolParams{Name: "remote_ssh", Arguments: map[string]string{"request": line}})
	if err != nil || reply.IsError || len(reply.Content) != 1 {
		t.Fatalf("remote_ssh=%v, %v", reply, err)
	}
	var result approval.Reply
	if err := json.Unmarshal([]byte(reply.Content[0].(*mcp.TextContent).Text), &result); err != nil || result.Result == nil || result.Result.ExitCode == nil || *result.Result.ExitCode != 7 || result.Result.Stdout != "done\n" {
		t.Fatalf("wrong SSH output: %+v, %v", result, err)
	}
	bad, err := cs.CallTool(t.Context(), &mcp.CallToolParams{Name: "remote_ssh", Arguments: map[string]string{"request": "plain text"}})
	if err != nil || !bad.IsError || adapter.sent != "pairing-key "+line {
		t.Fatalf("invalid request reached the adapter or a valid request was changed: %v, %v", bad, err)
	}
}
