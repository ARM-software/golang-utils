#!/usr/bin/env bash
##
## Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
## SPDX-License-Identifier: Apache-2.0
##
set -euo pipefail
module=$1
result=$2
source "${BASH_SOURCE[0]%/*}/progress.sh"
if [[ -n "$SKIP_RESULTS_FILE" ]]; then
  earlier=$(awk -F '\t' -v module="$module" '$1 == module { print $2; exit }' "$SKIP_RESULTS_FILE")
  if [[ "$earlier" != pass ]]; then
    echo "$GO_MODULE_TASK $module: skipped (prerequisite failed)"
    printf '%s\tskipped\n' "$module" > "$result"
    status=skipped
    exit 1
  fi
fi

run_task() {
  cd "$module" || return 1
  case "$GO_MODULE_TASK" in
    build) go build -tags "$BUILD_TAGS" -v ./... ;;
    download) GOWORK=off go mod download ;;
    analyze) go test -tags "$BUILD_TAGS" ./... -run TestDoesNotExist ;;
    generate) go generate -tags "$BUILD_TAGS" ./... ;;
    lint)
      set --
      if (( MAX_PARALLEL > 1 )); then
        set -- --allow-parallel-runners
        if [[ -n "${WORKER_GOMAXPROCS:-}" ]]; then set -- "$@" --concurrency "$GOMAXPROCS"; fi
      fi
      golangci-lint run ./... --build-tags "$BUILD_TAGS" --verbose \
        --output.text.print-issued-lines --output.text.print-linter-name \
        --output.tab.colors --max-issues-per-linter 0 --max-same-issues 0 "$@" ;;
    *) return 1 ;;
  esac
}

echo "$GO_MODULE_TASK $module"
status=pass
(run_task) || status=fail
printf '%s\t%s\n' "$module" "$status" > "$result"
[[ "$status" == pass ]]
