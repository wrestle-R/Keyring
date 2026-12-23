package keyring

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
)

const usage = `Keyring
  keyring serve
  keyring list
  keyring snapshot
  keyring setup
  keyring add NAME PROVIDER [YYYY-MM-DD]
  keyring legacy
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
		return serve(ctx, s)
	case "snapshot":
		view, err := s.view()
		if err != nil {
			return err
		}
		data, err := json.Marshal(view)
		if err != nil {
			return err
		}
		// encoding/json escapes HTML delimiters even inside user-supplied labels.
		snapshot := strings.Replace(dashboard, "<body>", `<body class="snapshot"><script type="application/json" id="inventory">`+string(data)+`</script>`, 1)
		_, err = fmt.Fprint(os.Stdout, snapshot)
		return err
	case "legacy":
		v, err = s.legacy()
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
	case "replace", "delete", "check", "show":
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

func Run(args []string) error {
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
	return cli(ctx, &service{db: v, dir: filepath.Join(dir, "keyring-t3"), dialog: kde{}}, args)
}
