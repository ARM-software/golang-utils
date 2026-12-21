#!/usr/bin/env bash
##
## Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
## SPDX-License-Identifier: Apache-2.0
##
set -euo pipefail
module=$1
result=$2
source "${BASH_SOURCE[0]%/*}/../run-go-modules/progress.sh"
echo "test $module"
key="${module#./}"
key="${key//\//__}"
if [[ "$key" == . ]]; then key=root; fi
junit="$PWD/artifacts/junit/$key.xml"
profile="$PWD/artifacts/coverage/$key.out"

previous_status() {
  if [[ -z "$1" ]]; then
    echo 'not requested'
  elif [[ ! -f "$1" ]]; then
    echo missing
  else
    awk -F '\t' -v module="$module" '$1 == module { status=$2; exit } END { print status ? status : "missing" }' "$1"
  fi
}

generation=$(previous_status "$GENERATION_RESULTS")
lint=$(previous_status "$LINT_RESULTS")
failed=0
case "$lint" in fail|skipped|missing) failed=1 ;; esac
if [[ "$generation" == fail || "$generation" == skipped || "$generation" == missing ]]; then
  test=skipped
  failed=1
else
  test=pass
  if [[ -n "$TEST_GOOS" ]]; then export GOOS="$TEST_GOOS"; fi
  if [[ -n "$TEST_GOARCH" ]]; then export GOARCH="$TEST_GOARCH"; fi
  race_arg=''
  if [[ "$ENABLE_RACE" == true ]]; then race_arg=-race; fi
  started=$SECONDS
  echo "Starting gotestsum for $module (race: $ENABLE_RACE, coverage: atomic)"
  if ! (cd "$module" && gotestsum --format standard-verbose --junitfile "$junit" -- $race_arg \
      -covermode=atomic -coverprofile "$profile" -tags "$BUILD_TAGS" -timeout 30m ./...); then
    test=fail
    failed=1
  fi
  echo "Finished gotestsum for $module in $((SECONDS - started))s ($test)"
  if [[ ! -f "$junit" ]]; then failed=1; fi
fi
printf '%s\t%s\t%s\t%s\t%s\t%s\n' "$module" "$generation" "$lint" "$test" "$key.xml" "$key.out" > "$result"
status=$test
if [[ "$test" == pass && ! -f "$junit" ]]; then status=fail; fi
exit "$failed"
