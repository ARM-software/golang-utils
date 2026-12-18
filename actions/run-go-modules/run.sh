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
cpus=$(nproc 2>/dev/null || sysctl -n hw.logicalcpu 2>/dev/null || echo "${NUMBER_OF_PROCESSORS:-1}")
if [[ ! "$cpus" =~ ^[1-9][0-9]*$ ]]; then cpus=1; fi
if [[ "$MAX_PARALLEL" == auto ]]; then
  MAX_PARALLEL=$cpus
  if [[ "$GO_MODULE_TASK" == lint ]]; then MAX_PARALLEL=1; fi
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
if [[ "${WORKER_GOMAXPROCS:-}" == auto ]]; then
  export GOMAXPROCS=$(( cpus > MAX_PARALLEL ? cpus / MAX_PARALLEL : 1 ))
elif [[ -n "${WORKER_GOMAXPROCS:-}" ]]; then
  if [[ ! "$WORKER_GOMAXPROCS" =~ ^[1-9][0-9]*$ ]]; then
    echo 'gomaxprocs must be empty, auto or a positive integer' >&2
    exit 2
  fi
  export GOMAXPROCS="$WORKER_GOMAXPROCS"
fi
echo "Running $GO_MODULE_TASK across $count modules (workers: $MAX_PARALLEL, GOMAXPROCS: ${GOMAXPROCS:-default})"

# xargs starts the next pending module as soon as a slot becomes available.
# Keep the sequential path live and buffer concurrent logs to avoid interleaving.
failed=0
SECONDS=0
xargs -0 -n 2 -P "$MAX_PARALLEL" bash "$worker" < "$state/jobs" || failed=1
elapsed=$SECONDS
echo "Finished $GO_MODULE_TASK across $count modules in ${elapsed}s"

summary=${GO_MODULE_TIMINGS_FILE:-${GITHUB_STEP_SUMMARY:-}}
if [[ -n "$summary" && -f "$state/0.time" ]]; then
  {
    printf '### %s: %d modules in %ds (workers: %d)\n\n' "$GO_MODULE_TASK" "$count" "$elapsed" "$MAX_PARALLEL"
    printf 'Slowest modules by elapsed time:\n\n| Module | Status | Duration |\n| --- | --- | ---: |\n'
    sort -nr "$state"/*.time | awk -F '\t' 'NR <= 5 {printf "| `%s` | %s | %ds |\n", $3, $2, $1}'
    printf '\n'
  } >> "$summary"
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
