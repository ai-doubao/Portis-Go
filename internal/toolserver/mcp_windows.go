// Package toolserver exposes Portis tools over MCP stdio.
package toolserver

import (
	"context"
	"encoding/json"

	"github.com/ai-doubao/Portis-Go/internal/ipc"
	"github.com/ai-doubao/Portis-Go/internal/request"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type Adapter interface {
	Hosts(context.Context, string) (ipc.Response, error)
	Run(context.Context, string, string) (ipc.Response, error)
}

type runArgs struct {
	Request string `json:"request" jsonschema:"One line in the form [remote ssh][alias] command. The Linux command follows the brackets."`
}

func New(version string, client Adapter, key func() (string, error)) *mcp.Server {
	s := mcp.NewServer(&mcp.Implementation{Name: "portis", Version: version}, nil)
	mcp.AddTool(s, &mcp.Tool{
		Name: "list_hosts", Description: "List the Portis host aliases paired with this adapter.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, any, error) {
		secret, err := key()
		if err != nil {
			return nil, nil, err
		}
		reply, err := client.Hosts(ctx, secret)
		if err != nil {
			return nil, nil, err
		}
		if reply.Status != "ok" {
			return toolReply(reply, true)
		}
		return toolReply(struct {
			Hosts []string `json:"hosts"`
		}{append([]string{}, reply.Hosts...)}, false)
	})
	mcp.AddTool(s, &mcp.Tool{
		Name: "remote_ssh", Description: "Run one command on a paired Linux host after the user approves it in Portis Desktop. Returns stdout, stderr, and the OpenSSH exit code.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, args runArgs) (*mcp.CallToolResult, any, error) {
		if _, err := request.Parse(args.Request); err != nil {
			return nil, nil, err
		}
		secret, err := key()
		if err != nil {
			return nil, nil, err
		}
		reply, err := client.Run(ctx, secret, args.Request)
		if err != nil {
			return nil, nil, err
		}
		return toolReply(reply, reply.Status != "completed")
	})
	return s
}

func toolReply(v any, isError bool) (*mcp.CallToolResult, any, error) {
	data, err := json.Marshal(v)
	if err != nil {
		return nil, nil, err
	}
	return &mcp.CallToolResult{IsError: isError, Content: []mcp.Content{&mcp.TextContent{Text: string(data)}}}, nil, nil
}
