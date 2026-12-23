# Token workflow

## Snapshot fallback

Use an installed Keyring CLI that supports `snapshot`. Create a private temporary HTML file using `mktemp` and redirect `keyring snapshot` into it. In T3 Code, pass the absolute path to `html_preview` and then `html_render` using the reported height. Remove the file afterwards. The snapshot can search the current inventory but cannot modify it. If the host cannot render HTML, use `keyring list` and present the requested metadata as a flat table.

## Operations

Use `manage_credential` with the selected name and the requested operation. The desktop running Keyring handles approval and entry. A cancelled prompt ends that operation. If a call times out, refresh the inventory before retrying a change.

| Operation | Public arguments and behavior |
| --- | --- |
| setup | Create a local passphrase. The first add also supports setup. |
| add | Supply name and provider. Include account, tokenType (PAT, API key, OAuth token or Other), issued and expires when known. Dates use YYYY-MM-DD. |
| edit | Send the current name, optional rename, and any requested details. Preserve the existing expires date unless changing it. |
| check | Verify one GitHub or npm token with its provider. Report the returned login or failure without guessing. |
| replace | Replace a local token. Confirm the new identity and dates afterwards. |
| show | Only on a request to view or copy a local token. Let the user read the native window privately. |
| delete | Remove a local copy. Revocation at the provider is separate. |

Desktop references support verification and named GitHub operations. Manage their underlying values in the desktop keyring. For recent GitHub repositories call `github_repositories` with the exact token name. It returns up to 30 names. Never substitute the default CLI identity.

If the MCP tools are unavailable, check `keyring --help` for supported local commands. Use only public metadata in arguments. Do not extract credentials from provider settings, desktop stores or chat history.
