#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_DIR="$(cd "$SCRIPT_DIR/.." && pwd)"
WTFUTIL_DIR="${1:-/Users/leonid/src/wtfutil}"

if [[ ! -d "$WTFUTIL_DIR" ]]; then
  echo "Error: wtfutil directory not found at $WTFUTIL_DIR" >&2
  exit 1
fi

echo "Syncing ninjacrm -> $WTFUTIL_DIR/modules/ninjacrm"
mkdir -p "$WTFUTIL_DIR/modules/ninjacrm"
cp "$REPO_DIR/ninjacrm/"*.go "$WTFUTIL_DIR/modules/ninjacrm/"

if ! grep -q '"github.com/wtfutil/wtf/modules/ninjacrm"' "$WTFUTIL_DIR/app/widget_maker.go"; then
  echo "Warning: ninjacrm is not yet registered in $WTFUTIL_DIR/app/widget_maker.go" >&2
  exit 1
fi

echo "Running tests in $WTFUTIL_DIR/modules/ninjacrm..."
(cd "$WTFUTIL_DIR" && go test ./modules/ninjacrm/...)

echo "Installing wtfutil from $WTFUTIL_DIR..."
GOBIN="${GOBIN:-$(go env GOPATH)/bin}"
mkdir -p "$GOBIN"
(cd "$WTFUTIL_DIR" && GOBIN="$GOBIN" go install -ldflags="-s -w" .)
echo "Installed to $GOBIN/wtf"
