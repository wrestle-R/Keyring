# Keyring

I wanted to know which account a token belongs to and why I made it. A list of everything I’ve signed in to on my laptop doesn’t answer either question.

Keyring shows personal access tokens in a T3 Code thread. Search by account, purpose, provider or token name. **Verify** asks GitHub or npm which account owns a token. A saved label stays separate from what the provider confirms.

![Keyring with three fictional token records](docs/dashboard.png)

**Saved** means the key was recorded locally. **Issued** means the provider created it. Leave the issue date blank if you don’t know it.

## Install on Linux

Use a graphical session with KDialog, Go 1.26 or newer, a C compiler, Node.js and npm. Desktop keyring references also need Secret Service and secret-tool.

```sh
npm ci --prefix Dashboard
./scripts/install.sh
~/.local/bin/keyring list
```

In T3 Code, open **Settings → Tools** and register a command server named `keyring`. Use the absolute path to the installed binary and the argument `serve`. Open Keyring in a fresh agent session.

Choose **Add token**. Keep names and descriptions public. Enter the actual token and passphrase in the desktop prompts. Keep your passphrase safe. There’s no reset.

## Layout

- [Go-cli](Go-cli/README.md) contains the native CLI, MCP server and storage.
- [Dashboard](Dashboard/dashboard.jsx) is the React interface embedded in the binary.
- [The agent skill](skills/keyring/SKILL.md) covers dashboard access, metadata and named operations.
- [Storage and access](docs/security.md) explains what an agent can see and how to reference existing tokens.

## Test

```sh
npm --prefix Dashboard exec -- playwright install chromium
npm test --prefix Dashboard
npm test --prefix Go-cli
python3 scripts/smoke.py Go-cli/bin/keyring
```

The smoke test prints counts. The screenshot uses fictional accounts.
