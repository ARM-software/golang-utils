#!/usr/bin/env bash
##
## Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
## SPDX-License-Identifier: Apache-2.0
##

# Run one worker script per module. Workers write one TSV row to their second argument.
set -euo pipefail
cd "$GITHUB_WORKSPACE"
worker=$1
results=$2
if [[ "$MAX_PARALLEL" == auto ]]; then
  MAX_PARALLEL=$(nproc 2>/dev/null || sysctl -n hw.logicalcpu 2>/dev/null || echo "${NUMBER_OF_PROCESSORS:-1}")
fi
if [[ ! "$MAX_PARALLEL" =~ ^[1-9][0-9]*$ ]]; then
  echo 'max-parallel must be auto or a positive integer' >&2
  exit 2
fi

state=$(mktemp -d)
trap 'rm -rf "$state"' EXIT
count=0
while IFS= read -r module; do
  [[ -n "$module" ]] || continue
  printf '%s\0%s\0' "$module" "$state/$count" >> "$state/jobs"
  count=$((count + 1))
done <<< "$MODULES"
if (( count == 0 )); then echo 'No Go modules supplied or detected' >&2; exit 1; fi
if (( ${#MAX_PARALLEL} > ${#count} || MAX_PARALLEL > count )); then MAX_PARALLEL=$count; fi
export MAX_PARALLEL
echo "Running $GO_MODULE_TASK across $count modules with up to $MAX_PARALLEL concurrent processes"

# xargs starts the next pending module as soon as a slot becomes available.
# Keep the sequential path live and buffer concurrent logs to avoid interleaving.
failed=0
if (( MAX_PARALLEL == 1 )); then
  xargs -0 -n 2 -P 1 bash "$worker" < "$state/jobs" || failed=1
else
  xargs -0 -n 2 -P "$MAX_PARALLEL" bash -c \
    'exec bash "$0" "$1" "$2" > "$2.log" 2>&1' "$worker" < "$state/jobs" || failed=1
fi

for ((i=0; i<count; i++)); do
  if [[ -f "$state/$i.log" ]]; then cat "$state/$i.log"; fi
  if [[ ! -s "$state/$i" ]]; then
    echo "Missing result for module $((i + 1))" >&2
    failed=1
  elif [[ -n "$results" ]]; then
    cat "$state/$i" >> "$results"
  fi
done
exit "$failed"
