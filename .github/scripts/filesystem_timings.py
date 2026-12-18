#
# Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
# SPDX-License-Identifier: Apache-2.0
#

"""Split gotestsum wall time at the first filesystem test and package result."""

import json
import sys
from datetime import datetime


def test_window(path):
    first = None
    with open(path, encoding="utf-8") as events:
        for line in events:
            event = json.loads(line)
            if event.get("Package") != "github.com/ARM-software/golang-utils/utils/filesystem":
                continue
            if first is None and event["Action"] == "run":
                first = datetime.fromisoformat(event["Time"]).timestamp()
            if event["Action"] == "pass" and not event.get("Test") and first is not None:
                return first, datetime.fromisoformat(event["Time"]).timestamp()
    raise ValueError("Missing filesystem test or package result in gotestsum events")


if __name__ == "__main__":
    path, mode, build, start, end = sys.argv[1:]
    first, last = test_window(path)
    print(
        f"| {mode} | {build} | {float(end) - float(start):.1f} | {first - float(start):.1f} "
        f"| {last - first:.1f} | {float(end) - last:.1f} |"
    )
