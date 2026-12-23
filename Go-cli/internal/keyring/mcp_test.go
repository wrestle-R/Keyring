package keyring

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestMCPSession(t *testing.T) {
	s, p := fixture(t)
	ctx := t.Context()
	a, b := mcp.NewInMemoryTransports()
	srv, err := server(s).Connect(ctx, a, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer srv.Close()
	client, err := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "1"}, nil).Connect(ctx, b, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	tools, err := client.ListTools(ctx, nil)
	if err != nil || len(tools.Tools) != 4 {
		t.Fatal("tools", err)
	}
	res, err := client.ReadResource(ctx, &mcp.ReadResourceParams{URI: uri})
	if err != nil || len(res.Contents) != 1 || res.Contents[0].MIMEType != mime || !strings.Contains(res.Contents[0].Text, "<title>Keyring</title>") {
		t.Fatal("resource", err)
	}
	p.answers = []string{pass, pass, fake}
	for _, call := range []*mcp.CallToolParams{
		{Name: "manage_credential", Arguments: Action{Operation: "add", Name: "demo", Provider: "GitHub"}},
		{Name: "open_keyring", Arguments: struct{}{}},
		{Name: "list_credentials", Arguments: struct{}{}},
	} {
		r, err := client.CallTool(ctx, call)
		if err != nil || r.IsError {
			t.Fatal("tool failed", call.Name, err, r)
		}
		raw, _ := json.Marshal(r)
		if !strings.Contains(string(raw), "demo") || strings.Contains(string(raw), pass) || strings.Contains(string(raw), fake) {
			t.Fatal("unexpected response")
		}
	}
}
