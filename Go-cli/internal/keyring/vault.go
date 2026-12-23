package keyring

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"slices"

	"filippo.io/age"
	_ "github.com/mattn/go-sqlite3"
)

// Only these fields may leave the process. The encrypted copy of the index
// also binds each credential to its provider before any operation is allowed.
type Entry struct {
	Name            string `json:"name"`
	Provider        string `json:"provider"`
	Expires         string `json:"expires,omitempty"`
	Updated         string `json:"updated,omitempty"`
	Checked         string `json:"checked,omitempty"`
	Status          string `json:"status,omitempty"`
	Account         string `json:"account,omitempty"`
	VerifiedAccount string `json:"verifiedAccount,omitempty"`
	TokenType       string `json:"tokenType,omitempty"`
	Issued          string `json:"issued,omitempty"`
	Saved           string `json:"saved,omitempty"`
	Desktop         bool   `json:"desktop,omitempty"`
}

type Record struct {
	Entry
	Secret string `json:"secret"`
}

type snapshot struct {
	revision  int64
	entries   []Entry
	encrypted []byte
}

type vault struct{ *sql.DB }

var (
	errStorage  = errors.New("Cannot access the local Keyring database.")
	errUnlock   = errors.New("Could not unlock Keyring. Check the passphrase and vault integrity.")
	errConflict = errors.New("Keyring changed in another session. Refresh and try again.")
)

func openVault(dir string) (*vault, error) {
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, errStorage
	}
	info, err := os.Lstat(dir)
	if err != nil || !info.IsDir() || info.Mode().Perm()&0077 != 0 {
		return nil, errors.New("Keyring needs a private data folder with mode 0700.")
	}
	path := filepath.Join(dir, "keyring.db")
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return nil, errStorage
	}
	f.Close()
	u := url.URL{Scheme: "file", Path: path, RawQuery: "_busy_timeout=5000&_secure_delete=on"}
	db, err := sql.Open("sqlite3", u.String())
	if err != nil {
		return nil, errStorage
	}
	db.SetMaxOpenConns(1)
	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS vault (
 id INTEGER PRIMARY KEY CHECK(id=1), revision INTEGER NOT NULL,
 inventory BLOB NOT NULL, ciphertext BLOB NOT NULL);
 CREATE TABLE IF NOT EXISTS desktop_checks (ref TEXT PRIMARY KEY, status TEXT NOT NULL, login TEXT NOT NULL, checked TEXT NOT NULL);
 INSERT OR IGNORE INTO vault VALUES(1,0,'[]',x'');`)
	if err != nil {
		db.Close()
		return nil, errStorage
	}
	return &vault{db}, nil
}

func (v *vault) load() (snapshot, error) {
	var s snapshot
	var raw []byte
	err := v.QueryRow("SELECT revision,inventory,ciphertext FROM vault WHERE id=1").Scan(&s.revision, &raw, &s.encrypted)
	if err != nil || json.Unmarshal(raw, &s.entries) != nil || (s.revision == 0 && len(s.entries) > 0) {
		return s, errStorage
	}
	return s, nil
}

func inventory(records []Record) []Entry {
	entries := make([]Entry, len(records))
	for i, r := range records {
		entries[i] = r.Entry
	}
	return entries
}

func (s snapshot) unlock(password string) ([]Record, error) {
	if s.revision == 0 {
		return []Record{}, nil
	}
	id, err := age.NewScryptIdentity(password)
	if err != nil {
		return nil, errUnlock
	}
	id.SetMaxWorkFactor(18)
	r, err := age.Decrypt(bytes.NewReader(s.encrypted), id)
	if err != nil {
		return nil, errUnlock
	}
	raw, err := io.ReadAll(r)
	defer clear(raw)
	var records []Record
	if err != nil || json.Unmarshal(raw, &records) != nil || !slices.Equal(inventory(records), s.entries) {
		return nil, errUnlock
	}
	return records, nil
}

// Optimistic locking keeps slow desktop prompts outside database transactions.
func (v *vault) save(revision int64, records []Record, password string) error {
	recipient, err := age.NewScryptRecipient(password)
	if err != nil {
		return errStorage
	}
	var encrypted bytes.Buffer
	w, err := age.Encrypt(&encrypted, recipient)
	if err != nil {
		return errStorage
	}
	if json.NewEncoder(w).Encode(records) != nil || w.Close() != nil {
		return errStorage
	}
	index, err := json.Marshal(inventory(records))
	if err != nil {
		return errStorage
	}
	result, err := v.Exec("UPDATE vault SET revision=revision+1,inventory=?,ciphertext=? WHERE revision=?", index, encrypted.Bytes(), revision)
	if err != nil {
		return errStorage
	}
	if n, err := result.RowsAffected(); err != nil || n != 1 {
		return errConflict
	}
	return nil
}
