package keyring

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"strings"

	"golang.org/x/sys/unix"
)

type desktop interface {
	ask(context.Context, string) (string, error)
	show(context.Context, string, string) error
}

type kde struct{}

var errDialog = errors.New("Desktop prompt cancelled or unavailable. Run Keyring in a graphical Linux session with KDialog.")

func (kde) ask(ctx context.Context, label string) (string, error) {
	b, err := exec.CommandContext(ctx, "/usr/bin/kdialog", "--title", "Keyring", "--password", label).Output()
	defer clear(b)
	if err != nil {
		return "", errDialog
	}
	return strings.TrimSuffix(string(b), "\n"), nil
}

// KDialog reads an anonymous, memory-backed descriptor. Never put values in
// command arguments, on the clipboard, or in the MCP response.
func (kde) show(ctx context.Context, name, secret string) error {
	fd, err := unix.MemfdCreate("keyring", unix.MFD_CLOEXEC)
	if err != nil {
		return errDialog
	}
	f := os.NewFile(uintptr(fd), "keyring")
	defer f.Close()
	if _, err = f.WriteString(secret); err != nil {
		return errDialog
	}
	if _, err = f.Seek(0, 0); err != nil {
		return errDialog
	}
	cmd := exec.CommandContext(ctx, "/usr/bin/kdialog", "--title", "Keyring • "+name, "--textbox", "/proc/self/fd/3")
	cmd.ExtraFiles = []*os.File{f}
	if cmd.Run() != nil {
		return errDialog
	}
	return nil
}

func newPassword(ctx context.Context, d desktop, action string) (string, error) {
	if action != "" {
		action += ".\n"
	}
	p, err := d.ask(ctx, action+"Create a local vault passphrase (12+ characters). Keep a backup. There is no reset.")
	if err != nil {
		return "", err
	}
	if len([]rune(strings.TrimSpace(p))) < 12 {
		return "", errors.New("Use at least 12 characters for the passphrase.")
	}
	again, err := d.ask(ctx, "Confirm the new Keyring passphrase.")
	if err != nil {
		return "", err
	}
	if p != again {
		return "", errors.New("Passphrases did not match. No changes saved.")
	}
	return p, nil
}
