# Keyring

I wanted to know which account a token belongs to and what type it is. A list of everything I’ve signed in to on my laptop doesn’t answer either question.

Keyring shows saved tokens in a T3 Code thread. Search by account, type, provider or token name. **Verify** asks GitHub or npm which account owns a token. A saved label stays separate from what the provider confirms.

![Keyring with three fictional token records](docs/dashboard.png)

**Saved** means the key was recorded locally. **Issued** means the provider created it. Leave the issue date blank if you don’t know it.

## Set up Keyring in T3 Code

On a Linux desktop with KDialog, copy this prompt into T3 Code. The full setup includes the skill.

```text
Install https://github.com/wrestle-R/Keyring on my machine.

Read the source and setup instructions, install the required
dependencies, build the CLI, register the MCP server globally
in T3 Code, and install the Keyring skill.

Help me set up my local vault using a private password prompt.
Never expose credentials in chat.

Verify everything works and explain how to open my dashboard.
```

Enter your passphrase only in the desktop prompt. Once setup finishes, start a new T3 Code thread and say **Open Keyring**.

## Install just the skill

If you already have the Keyring CLI or MCP server and only need the [agent skill](skills/keyring/SKILL.md), run

```sh
npx skills add wrestle-R/Mbappe-Special --skill keyring
```
