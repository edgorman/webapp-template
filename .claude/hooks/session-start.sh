#!/bin/bash
set -euo pipefail

if [ "${CLAUDE_CODE_REMOTE:-}" != "true" ]; then
  exit 0
fi

cd "$CLAUDE_PROJECT_DIR"

BIN_DIR="$HOME/.local/bin"
mkdir -p "$BIN_DIR"
echo "export PATH=\"$BIN_DIR:\$PATH\"" >>"$CLAUDE_ENV_FILE"
export PATH="$BIN_DIR:$PATH"

tf_version="$(sed -n 's/^terraform = "\([^"]*\)".*/\1/p' .prototools | head -1)"
if ! "$BIN_DIR/terraform" version 2>/dev/null | head -1 | grep -qx "Terraform v$tf_version"; then
  tf_tmp="$(mktemp -d)"
  trap 'rm -rf "$tf_tmp"' RETURN
  tf_zip="terraform_${tf_version}_linux_amd64.zip"
  curl -fsSL -o "$tf_tmp/$tf_zip" "https://releases.hashicorp.com/terraform/$tf_version/$tf_zip"
  curl -fsSL -o "$tf_tmp/SHA256SUMS" "https://releases.hashicorp.com/terraform/$tf_version/terraform_${tf_version}_SHA256SUMS"
  (cd "$tf_tmp" && grep " $tf_zip\$" SHA256SUMS | sha256sum -c -)
  unzip -q "$tf_tmp/$tf_zip" -d "$tf_tmp"
  mv "$tf_tmp/terraform" "$BIN_DIR/terraform"
  rm -rf "$tf_tmp"
  trap - RETURN
fi

# renovate: datasource=github-releases depName=moonrepo/proto extractVersion=^v(?<version>.+)$
proto_version='0.62.3'
moon_version="$(sed -n 's/^moon = "\([^"]*\)".*/\1/p' .prototools | head -1)"
if ! "$BIN_DIR/proto" --version 2>/dev/null | grep -qx "$proto_version"; then
  proto_tmp="$(mktemp -d)"
  trap 'rm -rf "$proto_tmp"' RETURN
  proto_asset='proto_cli-x86_64-unknown-linux-gnu.tar.xz'
  curl -fsSL -o "$proto_tmp/$proto_asset" \
    "https://github.com/moonrepo/proto/releases/download/v$proto_version/$proto_asset"
  curl -fsSL -o "$proto_tmp/$proto_asset.sha256" \
    "https://github.com/moonrepo/proto/releases/download/v$proto_version/$proto_asset.sha256"
  (cd "$proto_tmp" && sha256sum -c "$proto_asset.sha256")
  tar -xJf "$proto_tmp/$proto_asset" -C "$proto_tmp"
  mv "$proto_tmp/proto_cli-x86_64-unknown-linux-gnu/proto" "$BIN_DIR/proto"
  chmod +x "$BIN_DIR/proto"
  rm -rf "$proto_tmp"
  trap - RETURN
fi

if ! "$BIN_DIR/moon" --version 2>/dev/null | grep -qx "$moon_version"; then
  moon_tmp="$(mktemp -d)"
  trap 'rm -rf "$moon_tmp"' RETURN
  moon_asset='moon_cli-x86_64-unknown-linux-gnu.tar.xz'
  curl -fsSL -o "$moon_tmp/$moon_asset" \
    "https://github.com/moonrepo/moon/releases/download/v$moon_version/$moon_asset"
  curl -fsSL -o "$moon_tmp/$moon_asset.sha256" \
    "https://github.com/moonrepo/moon/releases/download/v$moon_version/$moon_asset.sha256"
  (cd "$moon_tmp" && sha256sum -c "$moon_asset.sha256")
  tar -xJf "$moon_tmp/$moon_asset" -C "$moon_tmp"
  mv "$moon_tmp/moon_cli-x86_64-unknown-linux-gnu/moon" "$BIN_DIR/moon"
  chmod +x "$BIN_DIR/moon"
  rm -rf "$moon_tmp"
  trap - RETURN
fi

echo 'export MOON_PLUGINS_USE_URL_DIST=true' >>"$CLAUDE_ENV_FILE"
echo 'export MOON_TOOLCHAIN_FORCE_GLOBALS=true' >>"$CLAUDE_ENV_FILE"

(cd services/backend && go mod download)

(cd services/frontend && npm ci)
(cd packages/api && npm ci)
