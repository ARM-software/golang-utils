#!/usr/bin/env bash
##
## Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
## SPDX-License-Identifier: Apache-2.0
##

# Sourced by each worker. Keep progress live while buffering detailed parallel logs.
SECONDS=0
status=fail
finish_module() {
  local elapsed=$SECONDS
  printf 'Finished %s %s: %s (%ds)\n' "$GO_MODULE_TASK" "$module" "$status" "$elapsed" >&3
  printf '%s\t%s\t%s\n' "$elapsed" "$status" "$module" > "$result.time"
}
printf 'Starting %s %s\n' "$GO_MODULE_TASK" "$module"
exec 3>&1
trap finish_module EXIT
if (( MAX_PARALLEL > 1 )); then
  exec > "$result.log" 2>&1
fi
