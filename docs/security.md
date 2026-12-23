# What stays on the laptop

Keyring stores the vault in `$XDG_DATA_HOME/keyring-t3/keyring.db` or, by default, `~/.local/share/keyring-t3/keyring.db`. The directory uses mode 0700 and the database starts with mode 0600. Back up the database while Keyring is idle. Keep the passphrase separately. There is no password reset.

## What the agent sees

The agent can read credential labels, provider names, expiry dates, check results, configured CLI sources and Docker registry names. These fields are visible in SQLite and may persist in thread history. Use public labels. The agent can also request up to 30 GitHub repository names, including private repositories. An existing GitHub CLI login can service this request without a Keyring passphrase.

Keyring encrypts the complete credential list with [age](https://pkg.go.dev/filippo.io/age) using its passphrase mode. It checks the public index against the decrypted copy before use. Two sessions can read the vault at once. A stale write fails and requires a refresh. A full database rollback or deletion by another process remains possible.

## What a prompt authorizes

Keyring opens KDialog on the Linux host running the MCP server. Check the action, credential name and destination before entering a passphrase. Cancel unexpected prompts. Keyring asks again for each vault operation. The passphrase and decrypted data pass through process memory. Keyring does not guarantee memory erasure.

Viewing a token opens a desktop window using an anonymous memory file. Anyone who can see your screen can see it. If you copy the text, clipboard history may retain it. Keyring does not send the displayed value back to T3.

Verify sends the selected token only to GitHub's user API or npm's registry identity endpoint. Listing repositories with a saved key uses GitHub's repositories endpoint. These requests reject redirects. Verification records a point-in-time result. A date you enter is a reminder, not provider-side enforcement.

## What linked means

Discovery checks known settings for GitHub CLI, npm, Vercel CLI, Expo and Docker. It reads those local files to detect entries, and returns only metadata. Stale entries can remain after logout. Importing npm creates an independent encrypted copy. Rotate or revoke the original through the provider and update both copies as needed.

An unrestricted agent or malicious process running under your account may read the original CLI files, replace the binary, imitate prompts or inspect a desktop session. Only enable the server in trusted environments. For stronger separation, run untrusted agents under a separate account or on another machine.
