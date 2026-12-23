---
name: keyring
description: Open the Keyring dashboard in T3 Code, manage personal access tokens and API keys by alias, check expiry or provider authentication, and list GitHub repositories with a saved identity. For project environment files use Varte. Skip this skill for unrelated OS keychain or programming tasks.
---

# Keyring

Find the MCP tools on the server named `keyring`. The host may qualify tool names with the server name.

- For “open Keyring”, “show my vault” or a visual inventory, call `open_keyring` with an empty object. Let the interactive dashboard carry the list.
- For a question about a key, use `list_credentials`. Report only relevant metadata. Vault entries are encrypted copies. Linked sources indicate CLI configuration, which can outlive a login. An empty expiry means no date was recorded. Check timestamps before describing verification as recent.
- For an explicitly requested change, call `manage_credential` with the operation below. Use a public alias. Resolve ambiguous aliases before acting. A prompt opens on the Linux desktop running the server. Keep the call alive while the user completes it.
- Keep token values and passphrases inside Keyring's desktop dialogs. Never put them in chat, tool arguments, labels, environment variables or command lines. Do not read source config, vault contents, dialog contents, clipboard, old messages or process memory to obtain a secret.

| Operation | Arguments besides operation |
| --- | --- |
| setup | None. The first add or import also initializes the vault. |
| add | name, provider, optional expires (YYYY-MM-DD) |
| import-npm | name, optional expires. Copies the default npm registry token and preserves the original. |
| edit | name, rename, expires. Carry forward the old date unless the user changes it. An empty date clears it. |
| replace | name. A desktop dialog accepts a replacement. Review the expiry afterwards. |
| check | name. Sends a saved GitHub or npm token to that provider for verification. |
| show | name. Only when the user asks to see or copy it. The value stays in a desktop dialog. |
| delete | name. Removes only the local vault copy. Provider revocation is separate. |

For recent GitHub repository names, call `github_repositories` with the requested saved `name`, or omit it to use the linked GitHub CLI. Results cover up to 30 repositories. Respect the requested identity. Do not silently substitute another account or claim arbitrary provider operations are supported.

If MCP is unavailable, the installed `~/.local/bin/keyring` supports `list` and the operations above as subcommands. Check `--help` for positional arguments. Quote aliases safely. Only public labels and dates belong in arguments. Start a fresh T3 agent session after registration to load the interactive dashboard. When a prompt is cancelled, stop that operation. After an uncertain timeout, refresh metadata before retrying a change.
