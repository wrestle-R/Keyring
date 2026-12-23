---
name: keyring
description: Open the Keyring personal access token dashboard, find a token by account or purpose, verify its owner, or use an explicitly selected token. Use this for Keyring requests, not general OS keychain or project environment file tasks.
---

# Keyring

Use the Keyring MCP server or local Keyring CLI. Installing the skill alone does not install either one.

- For a dashboard, call `open_keyring` with an empty object. Keep the token name, account, purpose, saved date, issue date and expiry visible together. Use the [snapshot fallback](references/workflows.md) if the host lacks MCP Apps.
- For a question, use `list_credentials` and report only the relevant records. An account label is a hint. Only `verifiedAccount` identifies the login returned by the provider at the recorded check time. Flag a mismatch.
- A local save date, package publication, thread mention and provider issue date describe different events. Leave missing dates unknown. Do not infer a token from a CLI login or use another account as a fallback.
- For an authorized operation, follow the [token workflow](references/workflows.md). Resolve ambiguous aliases first. Keep token values and passphrases in the native prompt. Never ask for them in chat or put them in arguments, labels, logs, screenshots or tool results.
