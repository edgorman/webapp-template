#!/bin/bash
set -uo pipefail

if [ "${CLAUDE_CODE_REMOTE:-}" != "true" ]; then
  exit 0
fi
command -v claude >/dev/null 2>&1 && command -v jq >/dev/null 2>&1 || exit 0

settings="$CLAUDE_PROJECT_DIR/.claude/settings.json"
known="$(claude plugin marketplace list 2>/dev/null)"
installed="$(claude plugin list 2>/dev/null)"

{
  echo "claude-plugins-official anthropics/claude-plugins-official"
  jq -r '.extraKnownMarketplaces // {} | to_entries[]
    | select(.value.source.source == "github") | "\(.key) \(.value.source.repo)"' "$settings"
} | while read -r name repo; do
  grep -q "> $name\$" <<<"$known" && continue
  claude plugin marketplace add "$repo" >/dev/null 2>&1 \
    || echo "warning: could not add plugin marketplace $name ($repo)" >&2
done

jq -r '.enabledPlugins // {} | to_entries[] | select(.value == true) | .key' "$settings" \
  | while read -r plugin; do
    grep -q "> $plugin\$" <<<"$installed" && continue
    claude plugin install "$plugin" >/dev/null 2>&1 \
      || echo "warning: could not install plugin $plugin" >&2
  done
exit 0
