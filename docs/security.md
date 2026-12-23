# Storage and access

## Local tokens

The default data directory is `~/.local/share/keyring-t3`. Setting `XDG_DATA_HOME` moves it under that directory. The data folder uses mode 0700 and the database starts with mode 0600.

Keyring encrypts local token values and a copy of their metadata together using [age](https://pkg.go.dev/filippo.io/age) passphrase mode. It checks the metadata against the decrypted copy before using a local token. A stale write fails if another session updated the vault. Keep a private backup while the app is idle and keep the passphrase separately.

Public labels, provider names, purposes, saved and issued dates, expiry, check results and account handles are visible in the local index and may appear in chat history. Only use nonsecret text for these fields. A snapshot includes the same metadata.

KDialog runs on the machine hosting the MCP server. Check the requested operation before approving it. Viewing a local token opens a private desktop window. Anyone watching the screen can see it, and clipboard history may retain text you copy.

## Existing GitHub personal access tokens

Keyring can reference individual GitHub PATs you already store in the Linux Secret Service. It does not scan CLI configurations or copy the values into its database. Set up a local passphrase before using a reference.

The optional `desktop.json` file in the private data directory uses mode 0600. Add metadata only. This fictional example identifies an existing item by its service, account and optional purpose attribute. Each combination must identify exactly one item.

```json
[
  {
    "name": "Release automation",
    "service": "github.com",
    "account": "example-user",
    "selector": "releases",
    "purpose": "Publish release notes",
    "saved": "2026-05-01T10:00:00Z"
  }
]
```

Supported services are `github.com` and `github`. The selector matches the item's purpose attribute. The human-readable purpose is separate. Use the desktop item's creation timestamp for saved. Optional issued and expires dates use YYYY-MM-DD. Leave them out without provider evidence.

Reading the dashboard only reads the reference metadata and previous verification results. The operating system retains the token. Keyring requests a specific referenced PAT only after local passphrase approval for a GitHub check or repository listing. Manage or remove the underlying value in the desktop keyring. Remove stale reference metadata separately.

## Verification

Keyring sends the selected token to GitHub’s user endpoint or npm’s registry identity endpoint. GitHub repository listing uses the authenticated user's repositories endpoint. These requests reject redirects. A 401 means the provider rejected the credential. It doesn’t explain why. A verification result describes the last check and can become stale if a token changes outside Keyring.

A process with unrestricted access to your account could access an unlocked desktop keyring, alter files or impersonate a prompt. Only use trusted agent sessions. Keep untrusted agents in a separate account or on another machine.
