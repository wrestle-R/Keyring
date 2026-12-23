package keyring

import (
	"context"
	_ "embed"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func serve(ctx context.Context, s *service) error { return server(s).Run(ctx, &mcp.StdioTransport{}) }

//go:embed dist/dashboard.html
var dashboard string

const uri = "ui://keyring/dashboard.html"
const mime = "text/html;profile=mcp-app"

func server(s *service) *mcp.Server {
	srv := mcp.NewServer(&mcp.Implementation{Name: "keyring", Version: "0.2.0"}, nil)
	srv.AddResource(&mcp.Resource{URI: uri, Name: "Keyring", MIMEType: mime}, func(context.Context, *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
		return &mcp.ReadResourceResult{Contents: []*mcp.ResourceContents{{URI: uri, MIMEType: mime, Text: dashboard}}}, nil
	})
	for _, name := range []string{"open_keyring", "list_credentials"} {
		tool := &mcp.Tool{Name: name, Description: "List personal access tokens with account, purpose, issue, saved and expiry dates. Only verifiedAccount is confirmed by the provider.", Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true}}
		if name == "open_keyring" {
			tool.Description = "Open the interactive Keyring credential dashboard. Use this when the user wants to see or manage their keys."
			tool.Meta = mcp.Meta{"ui": map[string]any{"resourceUri": uri}}
		}
		mcp.AddTool(srv, tool, func(ctx context.Context, req *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, View, error) {
			v, err := s.view()
			return nil, v, err
		})
	}
	mcp.AddTool(srv, &mcp.Tool{Name: "manage_credential", Description: "Manage one Keyring entry. Only on explicit request. No secrets in arguments or chat. A local KDialog asks the user for the vault passphrase and any token. Show reveals only on the Linux desktop. Check verifies a saved GitHub or npm token."}, func(ctx context.Context, req *mcp.CallToolRequest, a Action) (*mcp.CallToolResult, View, error) {
		ctx, cancel := context.WithTimeout(ctx, 3*time.Minute)
		defer cancel()
		v, err := s.run(ctx, a)
		return nil, v, err
	})
	mcp.AddTool(srv, &mcp.Tool{Name: "github_repositories", Description: "On request, list up to 30 recently updated GitHub repository names using a named GitHub personal access token.", Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true}}, func(ctx context.Context, req *mcp.CallToolRequest, q RepoQuery) (*mcp.CallToolResult, Repos, error) {
		r, err := s.repos(ctx, q)
		return nil, r, err
	})
	return srv
}
