# Keyring

I wanted to see which personal tokens I had on my laptop without pasting them into a T3 Code chat. Keyring opens that list inside the thread. A small desktop dialog handles the passphrase and token.

![Keyring dashboard with example credentials in an embedded test session](docs/dashboard.png)

**Vault** holds encrypted copies. **Linked** shows what GitHub CLI, npm, Vercel, Expo and Docker already manage. Seeing an entry there doesn't tell you whether it still works.

## Run it on Linux

You'll need a graphical session with KDialog, Go 1.26 or newer, a C compiler, Node.js and npm. From the repo root, run

```sh
npm ci
./scripts/install.sh
~/.local/bin/keyring list
```

The installer builds the binary and links the [Keyring skill](skills/keyring/SKILL.md) into your user skills directory. Keep the checkout in place for the skill.

In T3 Code under **Settings → Tools**, add a command server named `keyring`. Use the absolute path to `~/.local/bin/keyring` with the argument `serve`. Start a fresh agent session and ask it to open Keyring.

Choose **Add key** and enter a public name and provider. Finish in the desktop prompt. Save the vault passphrase somewhere safe. Losing it means losing access to the encrypted copies.

You can verify saved GitHub and npm tokens and list recent GitHub repositories. The npm import keeps the original in your user configuration. Anyone with full shell access to your account may still read that original. See [what the agent can access](docs/security.md).

## Check the build

```sh
npx playwright install chromium
npm test
python3 scripts/smoke.py ./keyring
```

The smoke test checks the MCP connection and reports counts only. The screenshot above uses test data.
