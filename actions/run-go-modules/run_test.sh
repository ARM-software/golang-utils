#!/usr/bin/env bash
##
## Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
## SPDX-License-Identifier: Apache-2.0
##
set -euo pipefail

action=$(cd "$(dirname "$0")" && pwd)
test_worker="$action/../test-go-modules/test.sh"
workspace=$(mktemp -d)
trap 'rm -rf "$workspace"' EXIT
cd "$workspace"
export GITHUB_WORKSPACE="$PWD" PATH="$PWD/bin:$PATH"
export GITHUB_STEP_SUMMARY="$PWD/summary"
unset GOMAXPROCS WORKER_GOMAXPROCS
export MODULES=$'./first\n./second module\n./third\n./skip'
export GO_MODULE_TASK=lint BUILD_TAGS=integration SKIP_RESULTS_FILE=generate.tsv
mkdir bin first 'second module' third skip
printf '%s\tpass\n' ./first './second module' ./third > generate.tsv
printf './skip\tfail\n' >> generate.tsv

# Hold the first worker until the second has failed and the third has started.
# This requires overlapping work and forces completion out of input order.
cat > bin/golangci-lint <<'EOF'
#!/usr/bin/env bash
set -eu
[[ " $* " == *' --allow-parallel-runners --concurrency 2 '* && "$GOMAXPROCS" == 2 ]]
case "${PWD##*/}" in
  first)
    for ((i=0; i<200; i++)); do
      if [[ -f ../third/started ]]; then exit 0; fi
      sleep 0.05
    done
    exit 1 ;;
  'second module') touch failed; exit 1 ;;
  third) [[ -f '../second module/failed' ]]; touch started ;;
  *) exit 1 ;;
esac
EOF
chmod +x bin/golangci-lint
printf '#!/usr/bin/env bash\necho 4\n' > bin/nproc
chmod +x bin/nproc

if WORKER_GOMAXPROCS=auto MAX_PARALLEL=2 bash "$action/run.sh" "$action/task.sh" results.tsv > log; then
  echo 'Expected the failed module to fail the action' >&2
  exit 1
fi
grep -Fxq 'Running lint across 4 modules (workers: 2, GOMAXPROCS: 2)' log
grep -Fq 'Finished lint ./second module: fail' log
grep -Fq '| `./skip` | skipped |' summary
printf './first\tpass\n./second module\tfail\n./third\tpass\n./skip\tskipped\n' | diff - results.tsv

printf '#!/usr/bin/env bash\n[[ " $* " != *" --allow-parallel-runners "* ]]\n' > bin/golangci-lint
export MODULES=$'./first\n./third'
export GO_MODULE_TIMINGS_FILE="$PWD/timings"
printf 'Test results\n' > "$GITHUB_STEP_SUMMARY"
MAX_PARALLEL=auto bash "$action/run.sh" "$action/task.sh" sequential.tsv > sequential.log
grep -Fq 'workers: 1, GOMAXPROCS: default' sequential.log
GOMAXPROCS=3 MAX_PARALLEL=1 bash "$action/run.sh" "$action/task.sh" '' > override.log
grep -Fq 'workers: 1, GOMAXPROCS: 3' override.log
printf '#!/usr/bin/env bash\n[[ "$GOMAXPROCS" == 1 ]]\n' > bin/go
chmod +x bin/go
GOMAXPROCS=3 WORKER_GOMAXPROCS=1 MAX_PARALLEL=2 GO_MODULE_TASK=build bash "$action/run.sh" "$action/task.sh" ''
printf './first\tpass\n./third\tpass\n' | diff - sequential.tsv
for invalid in 0 -1 abc; do
  if WORKER_GOMAXPROCS="$invalid" MAX_PARALLEL=2 bash "$action/run.sh" "$action/task.sh" ''; then
    echo "Unexpectedly accepted gomaxprocs=$invalid" >&2
    exit 1
  fi
  if MAX_PARALLEL="$invalid" bash "$action/run.sh" "$action/task.sh" ''; then
    echo "Unexpectedly accepted max-parallel=$invalid" >&2
    exit 1
  fi
done

# A lint failure must not suppress tests. A generation failure must.
cat > bin/gotestsum <<'EOF'
#!/usr/bin/env bash
set -eu
[[ "$PWD" != */skip && -z "${GOMAXPROCS:-}" ]]
while (( $# )); do
  case "$1" in
    --junitfile) touch "$2" ;;
    -coverprofile) printf 'mode: atomic\n' > "$2" ;;
  esac
  shift
done
EOF
chmod +x bin/gotestsum
mkdir -p artifacts/junit artifacts/coverage
export MODULES=$'./second module\n./skip\n./third'
export GENERATION_RESULTS=generate.tsv LINT_RESULTS=results.tsv
export TEST_GOOS='' TEST_GOARCH='' ENABLE_RACE=false
if GO_MODULE_TASK=test MAX_PARALLEL=auto bash "$action/run.sh" "$test_worker" tests.tsv > test.log; then
  echo 'Expected failed prerequisites to fail verification' >&2
  exit 1
fi
grep -Fxq 'Running test across 3 modules (workers: 3, GOMAXPROCS: default)' test.log
grep -Fq 'Finished test ./third: pass' test.log
printf 'Test results\n' | diff - "$GITHUB_STEP_SUMMARY"
grep -Fq '### lint:' timings
grep -Fq '### test:' timings
printf './second module\tpass\tfail\tpass\n./skip\tfail\tskipped\tskipped\n./third\tpass\tpass\tpass\n' | diff - <(cut -f1-4 tests.tsv)
[[ -f 'artifacts/junit/second module.xml' && -f artifacts/coverage/third.out ]]
