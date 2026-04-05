#!/usr/bin/env bash
set -euo pipefail

## Run provider package tests that do not require the acceptance-test harness.

repo_root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"

cd "${repo_root}/provider"
go list ./internal/provider/... | grep -v '/acctest$' | xargs go test
