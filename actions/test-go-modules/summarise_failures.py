#
# Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
# SPDX-License-Identifier: Apache-2.0
#

"""Write a compact GitHub Actions summary from gotestsum's JUnit reports."""

import html
import os
from pathlib import Path
import sys
from xml.etree import ElementTree


def read_failures(report):
    for suite in ElementTree.parse(report).getroot().iter("testsuite"):
        for case in suite.findall("testcase"):
            for outcome in case.findall("failure") + case.findall("error"):
                package = case.get("classname") or suite.get("name", "Unknown package")
                name = case.get("name", "Unnamed test")
                detail = "\n".join(
                    line.rstrip()
                    for line in (outcome.text or "").strip().splitlines()
                    if not line.lstrip().startswith(("=== RUN ", "--- FAIL:"))
                )
                yield package, name, detail, outcome.get("message", "")


def write_summary(summary, artifacts):
    failures = []
    reports_with_failures = set()
    for report in sorted((artifacts / "junit").glob("*.xml")):
        try:
            reported = list(read_failures(report))
        except (OSError, ElementTree.ParseError) as error:
            print(f"Could not read {report.name}: {error}", file=sys.stderr)
            continue
        if reported:
            failures.extend(reported)
            reports_with_failures.add(report.name)

    failed_modules = []
    results = artifacts / "module-tests.tsv"
    if results.is_file():
        for row in results.read_text(encoding="utf-8").splitlines():
            module, _, _, status, report, _ = row.split("\t")
            if status == "fail" and report not in reports_with_failures:
                failed_modules.append(module)

    if not failures and not failed_modules:
        return

    summary.write(f"## Go test failures\n\nJUnit reported **{len(failures)}** failing test cases.\n\n")
    for module in failed_modules:
        summary.write(f"- <code>{html.escape(module)}</code>: the test command failed without a failing JUnit test case. See the test step log for this module.\n")
    if failed_modules:
        summary.write("\n")

    failed_cases = {(package, name) for package, name, _, _ in failures}
    detail_limit = min(12_000, 500_000 // max(1, len(failures)))
    output_bytes = 0
    for index, (package, name, detail, message) in enumerate(sorted(failures)):
        if not detail and any(p == package and n.startswith(name + "/") for p, n in failed_cases):
            detail = "See the failed subtests."
        detail = detail or message or "No diagnostic output recorded."
        if len(detail) > detail_limit:
            half = detail_limit // 2
            detail = f"{detail[:half]}\n\n… Output shortened; see the test step log for the rest …\n\n{detail[-half:]}"
        entry = (
            f"<details><summary><code>{html.escape(package)}: {html.escape(name)}</code></summary>\n\n"
            f"<pre>{html.escape(detail)}</pre>\n</details>\n\n"
        )
        output_bytes += len(entry.encode("utf-8"))
        if output_bytes > 750_000:
            summary.write(f"{len(failures) - index} more failures are listed in the test step log.\n")
            break
        summary.write(entry)


if __name__ == "__main__":
    with Path(os.environ["GITHUB_STEP_SUMMARY"]).open("a", encoding="utf-8") as summary_file:
        write_summary(summary_file, Path(sys.argv[1]))
