#!/usr/bin/env bash
# Lists every consumer of plugin-sdk's Version constant, so the blast radius of
# an SDK bump is visible before it lands (CORE-0086). Output is one
# tab-separated line per consumer: KIND, REPO, LOCATION, DETAIL.
#
#   constant  this repo's `const Version` declaration
#   module    a sibling go.mod that requires github.com/beamfall/plugin-sdk
#   reference Go code that reads <alias>.Version from the SDK root package
#   range     a bundle SDKFloor/SDKCeiling literal that pins an SDK release
#   matrix    a compatibility matrix row and the SDK versions it proves
#
# Usage: script/sdk-version-consumers.sh [WORKSPACE]
# WORKSPACE defaults to the directory holding this repository's clone, where
# sibling checkouts (beamfall, beamfall-plugin-*) live. Tracked files only.
set -euo pipefail
cd "$(dirname "$0")/.."
readonly sdk_module="github.com/beamfall/plugin-sdk"

if [ $# -gt 1 ]; then
  echo "usage: $0 [WORKSPACE]" >&2
  exit 2
fi
if [ $# -eq 1 ]; then
  workspace="$1"
else
  common="$(git rev-parse --path-format=absolute --git-common-dir)"
  workspace="$(dirname "$(dirname "$common")")"
fi
[ -d "$workspace" ] || { echo "workspace $workspace is not a directory" >&2; exit 2; }

git grep -n -E '^const Version = "[^"]+"' -- bundle.go |
  awk -F: -v OFS='\t' '{ line=$1":"$2; sub(/^[^:]*:[^:]*:/, ""); print "constant", "plugin-sdk", line, $0 }'

GOWORK=off go run script/sdk-version-matrix.go

for repo in "$workspace"/*/; do
  repo="${repo%/}"
  name="$(basename "$repo")"
  [ -e "$repo/.git" ] && [ -f "$repo/go.mod" ] || continue
  grep -q "^module $sdk_module\$" "$repo/go.mod" && continue
  pin="$(awk -v m="$sdk_module" '$1 == m || ($1 == "require" && $2 == m) { print $NF; exit }' "$repo/go.mod")"
  [ -n "$pin" ] || continue
  printf 'module\t%s\tgo.mod\trequires %s %s\n' "$name" "$sdk_module" "$pin"

  (git -C "$repo" grep -l -E "^[[:space:]]*(import[[:space:]]+)?([A-Za-z_][A-Za-z0-9_]*[[:space:]]+)?\"$sdk_module\"" -- '*.go' || true) |
    while IFS= read -r file; do
      alias="$(sed -n -E "s#^[[:space:]]*(import[[:space:]]+)?([A-Za-z_][A-Za-z0-9_]*)[[:space:]]+\"$sdk_module\".*#\\2#p" "$repo/$file" | head -1)"
      alias="${alias:-sdk}"
      (grep -n -E "(^|[^A-Za-z0-9_.])$alias\\.Version([^A-Za-z0-9_]|\$)" "$repo/$file" || true) |
        while IFS= read -r hit; do
          detail="${hit#*:}"
          detail="$(printf '%s' "$detail" | sed -E 's/^[[:space:]]+//')"
          printf 'reference\t%s\t%s:%s\t%s\n' "$name" "$file" "${hit%%:*}" "$detail"
        done
    done

  (git -C "$repo" grep -n -E '^[[:space:]]*SDK(Floor|Ceiling):[[:space:]]*"[^"]+"' -- '*.go' ':!*_test.go' || true) |
    while IFS= read -r hit; do
      file="${hit%%:*}"
      rest="${hit#*:}"
      detail="$(printf '%s' "${rest#*:}" | sed -E 's/^[[:space:]]+//')"
      printf 'range\t%s\t%s:%s\t%s\n' "$name" "$file" "${rest%%:*}" "$detail"
    done
done
