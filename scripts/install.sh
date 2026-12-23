#!/usr/bin/env bash
set -eu
cd "$(dirname "$0")/.."
test -x /usr/bin/kdialog || { echo "Install KDialog first." >&2; exit 1; }
bin="$HOME/.local/bin"
skill="$HOME/.agents/skills/keyring"
mkdir -p "$bin" "$(dirname "$skill")"
if [[ -e "$skill" || -L "$skill" ]]; then
  [[ "$skill" -ef "$PWD/skills/keyring" ]] || { echo "Another Keyring skill is already installed." >&2; exit 1; }
fi
if [[ -e "$bin/keyring" ]] && ! go version -m "$bin/keyring" | grep -Fq 'github.com/wrestle-R/Keyring'; then
  echo "Another keyring command already exists." >&2; exit 1
fi
npm --prefix Go-cli run build
install -m 0755 Go-cli/bin/keyring "$bin/keyring"
if [[ ! -e "$skill" ]]; then ln -s "$PWD/skills/keyring" "$skill"; fi
echo "Installed $bin/keyring and $skill"
