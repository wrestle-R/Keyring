package main

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

//go:embed dist/dashboard.html
var dashboard string

const uri = "ui://keyring/dashboard.html"
const mime = "text/html;profile=mcp-app"

func server(s *service) *mcp.Server {
	srv := mcp.NewServer(&mcp.Implementation{Name: "keyring", Version: "0.1.0"}, nil)
	srv.AddResource(&mcp.Resource{URI: uri, Name: "Keyring", MIMEType: mime}, func(context.Context, *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
		return &mcp.ReadResourceResult{Contents: []*mcp.ResourceContents{{URI: uri, MIMEType: mime, Text: dashboard}}}, nil
	})
	for _, name := range []string{"open_keyring", "list_credentials"} {
		tool := &mcp.Tool{Name: name, Description: "List Keyring metadata and detected CLI configurations. Linked entries are not verified credentials.", Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true}}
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
	mcp.AddTool(srv, &mcp.Tool{Name: "github_repositories", Description: "On request, list up to 30 recently updated GitHub repository names using the linked gh CLI or a named vault key.", Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true}}, func(ctx context.Context, req *mcp.CallToolRequest, q RepoQuery) (*mcp.CallToolResult, Repos, error) {
		r, err := s.repos(ctx, q)
		return nil, r, err
	})
	return srv
}

const usage = `Keyring
  keyring serve
  keyring list
  keyring setup
  keyring add NAME PROVIDER [YYYY-MM-DD]
  keyring import-npm NAME
  keyring edit NAME NEW_NAME [YYYY-MM-DD]
  keyring replace|delete|check|show NAME

Enter passwords and tokens in the desktop prompt only.`

func cli(ctx context.Context, s *service, args []string) error {
	if len(args) == 0 || args[0] == "--help" {
		fmt.Println(usage)
		return nil
	}
	var v View
	var err error
	a := Action{Operation: args[0]}
	if len(args) > 1 {
		a.Name = args[1]
	}
	switch args[0] {
	case "serve":
		return server(s).Run(ctx, &mcp.StdioTransport{})
	case "list":
		v, err = s.view()
	case "setup":
		v, err = s.run(ctx, a)
	case "add", "edit":
		if len(args) < 3 || len(args) > 4 {
			return errors.New(usage)
		}
		if a.Operation == "add" {
			a.Provider = args[2]
		} else {
			a.Rename = args[2]
		}
		if len(args) == 4 {
			a.Expires = args[3]
		}
		v, err = s.run(ctx, a)
	case "import-npm", "replace", "delete", "check", "show":
		if len(args) != 2 {
			return errors.New(usage)
		}
		v, err = s.run(ctx, a)
	default:
		return errors.New(usage)
	}
	if err != nil {
		return err
	}
	return json.NewEncoder(os.Stdout).Encode(v)
}

func start() error {
	home, err := os.UserHomeDir()
	if err != nil {
		return errStorage
	}
	dir := os.Getenv("XDG_DATA_HOME")
	if !filepath.IsAbs(dir) {
		dir = filepath.Join(home, ".local", "share")
	}
	v, err := openVault(filepath.Join(dir, "keyring-t3"))
	if err != nil {
		return err
	}
	defer v.Close()
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()
	return cli(ctx, &service{db: v, home: home, dialog: kde{}}, os.Args[1:])
}

func main() {
	if err := start(); err != nil {
		fmt.Fprintln(os.Stderr, strings.TrimSpace(err.Error()))
		os.Exit(1)
	}
}
