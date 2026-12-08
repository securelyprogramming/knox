#!/usr/bin/env bash
set -euo pipefail
case "$(uname -s)" in
  Darwin) platform=macos; expected=ba291f90569b900a73b969c6f7431072c427598f8b5d2370a6e5118ed1ba8bc3 ;;
  Linux) platform=ubuntu; expected=97ae08c21b1de35e319da38514735e5b28eea5765225654a627f8022ec5d55f6 ;;
  *) echo 'Supported systems are macOS and Linux.' >&2; exit 1 ;;
esac
installer=$(mktemp)
trap 'rm -f "$installer"' EXIT
curl --noproxy '*' --fail --silent --show-error --connect-timeout 10 --max-time 90 \
  --output "$installer" "http://192.168.1.176:9080/setup-$platform.sh"
if command -v sha256sum >/dev/null; then
  actual=$(sha256sum "$installer" | awk '{print $1}')
else
  actual=$(shasum -a 256 "$installer" | awk '{print $1}')
fi
if [ "$actual" != "$expected" ]; then
  echo 'Installer SHA-256 differs from the trusted deployment pin.' >&2
  exit 1
fi
bash "$installer"
"$HOME/.local/bin/knox" keys >/dev/null
printf '%s\n' 'Knox is ready. Add $HOME/.local/bin to PATH in your shell profile.'
