#!/usr/bin/env bash
set -euo pipefail

## Run the SDK test suite from the mono-repo layout.

repo_root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"

cd "${repo_root}/sdk"
go test ./...
