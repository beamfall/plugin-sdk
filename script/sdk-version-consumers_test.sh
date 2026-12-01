#!/usr/bin/env bash
# Proves script/sdk-version-consumers.sh finds every kind of sdk.Version
# consumer in a fixture workspace (aliased and single-line imports, require
# blocks, bundle range literals) and ignores look-alikes: other identifiers,
# repos that do not require the SDK, and the SDK module itself.
set -euo pipefail
cd "$(dirname "$0")/.."

ws="$(mktemp -d "${TMPDIR:-/tmp}/beamfall-sdk-version-consumers.XXXXXX")"
trap 'rm -rf "$ws"' EXIT
trap 'rm -rf "$ws"; exit 130' INT
trap 'rm -rf "$ws"; exit 143' TERM

repo() { # name, then path=content pairs
  local name="$1"; shift
  mkdir -p "$ws/$name"
  git -C "$ws/$name" init -q
  local pair
  for pair in "$@"; do
    mkdir -p "$ws/$name/$(dirname "${pair%%=*}")"
    printf '%s\n' "${pair#*=}" >"$ws/$name/${pair%%=*}"
  done
  git -C "$ws/$name" add -A
}

repo beamfall-core \
  'go.mod=module example.com/core
require (
	github.com/beamfall/plugin-sdk v0.4.15
)' \
  'internal/plugin/inventory.go=package plugin

import (
	pluginsdk "github.com/beamfall/plugin-sdk"
)

var current = pluginsdk.Version
var label = pluginsdk.VersionLabel' \
  'internal/other/other.go=package other

import "github.com/beamfall/plugin-sdk/sdktest"

var _ = sdk.Version'
repo beamfall-plugin-foo \
  'go.mod=module example.com/foo
require github.com/beamfall/plugin-sdk v0.4.8' \
  'bundle.go=package foo

import sdk "github.com/beamfall/plugin-sdk"

var b = sdk.Bundle{
	SDKFloor:   "0.4.7",
	SDKCeiling: "0.4.8",
}

func pinned() string { return sdk.Version }'
repo unrelated 'go.mod=module example.com/unrelated' 'x.go=package x
var _ = sdk.Version'
repo beamfall-plugin-sdk 'go.mod=module github.com/beamfall/plugin-sdk' 'bundle.go=package sdk
const Version = "9.9.9"
var _ = sdk.Version'

out="$(script/sdk-version-consumers.sh "$ws")"
siblings="$(printf '%s\n' "$out" | grep -v -E '^(constant|matrix)	')"
want="$(printf '%s\t%s\t%s\t%s\n' \
  module beamfall-core go.mod 'requires github.com/beamfall/plugin-sdk v0.4.15' \
  reference beamfall-core internal/plugin/inventory.go:7 'var current = pluginsdk.Version' \
  module beamfall-plugin-foo go.mod 'requires github.com/beamfall/plugin-sdk v0.4.8' \
  reference beamfall-plugin-foo bundle.go:10 'func pinned() string { return sdk.Version }' \
  range beamfall-plugin-foo bundle.go:6 'SDKFloor:   "0.4.7",' \
  range beamfall-plugin-foo bundle.go:7 'SDKCeiling: "0.4.8",')"
if [ "$siblings" != "$want" ]; then
  echo "sibling consumers differ:" >&2
  diff <(printf '%s\n' "$want") <(printf '%s\n' "$siblings") >&2 || true
  exit 1
fi

constant="$(grep -E '^const Version = ' bundle.go)"
if ! printf '%s\n' "$out" | grep -q -F "constant	plugin-sdk	bundle.go:"; then
  echo "missing the SDK's own Version constant ($constant)" >&2
  exit 1
fi
rows="$(grep -c '"consumerID"' compatibility/matrix.json)"
listed="$(printf '%s\n' "$out" | grep -c '^matrix	')"
if [ "$rows" != "$listed" ]; then
  echo "matrix rows listed = $listed, matrix.json has $rows" >&2
  exit 1
fi
if script/sdk-version-consumers.sh "$ws/missing" 2>/dev/null; then
  echo "a missing workspace must fail" >&2
  exit 1
fi
echo "sdk-version-consumers: ok"
