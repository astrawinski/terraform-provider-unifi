#!/usr/bin/env bash
set -euo pipefail

## Build the provider binary from the mono-repo layout.

repo_root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"

cd "${repo_root}/provider"
go build ./...
