#!/usr/bin/env bash
# Fails when a package under pkg/ with Go code has no README.md, or its README lacks a required
# section. The structure is in docs/package-readme-template.md.
set -euo pipefail

required=("## Overview" "## Usage" "## Configuration" "## API" "## Behavior")
status=0

while IFS= read -r dir; do
  # A package is a directory with non-test Go files; a directory of sub-packages only needs an index.
  ls "$dir"/*.go >/dev/null 2>&1 || continue
  ls "$dir"/*.go | grep -qv '_test\.go$' || continue
  readme="$dir/README.md"
  if [[ ! -f "$readme" ]]; then
    echo "::error file=$dir::missing README.md (see docs/package-readme-template.md)"
    status=1
    continue
  fi
  for heading in "${required[@]}"; do
    if ! grep -qxF "$heading" "$readme"; then
      echo "::error file=$readme::missing section \"$heading\""
      status=1
    fi
  done
done < <(find pkg -type d | sort)

exit $status
