#!/usr/bin/env python3
"""Summarises one CI job for its section of the "CI results" comment: the steps
that failed, how many tests passed, failed and were skipped, and which failed.

Usage:
  test-summary.py steps                  failed steps of the running job (GitHub API)
  test-summary.py go <go-test.json>      `go test -json` output
  test-summary.py vitest <results.json>  vitest JSON reporter output
  test-summary.py playwright <log.txt>   Playwright's list reporter output
Prints Markdown. With `go`, the output of each failed test also goes to stderr,
so the job log shows it.
"""
import json
import os
import re
import subprocess
import sys

MAX_LISTED = 20
GO_MODULE = "github.com/nasus20202/atu-ekartoteka/"
PLAYWRIGHT_COUNT = re.compile(r"^\s+(\d+) (passed|failed|flaky|skipped|did not run)")
PLAYWRIGHT_TEST = re.compile(r"^\s+(\[[^\]]+\] › .+?)\s*$")


def listed(title, names):
    if not names:
        return ""
    lines = [f"- `{name}`" for name in names[:MAX_LISTED]]
    if len(names) > MAX_LISTED:
        lines.append(f"- and {len(names) - MAX_LISTED} more")
    return f"\n\n{title}:\n\n" + "\n".join(lines)


def counts(passed, failed, skipped):
    return f"Tests: **{passed} passed**, {failed} failed, {skipped} skipped"


def steps():
    run = os.environ["GITHUB_RUN_ID"]
    attempt = os.environ.get("GITHUB_RUN_ATTEMPT", "1")
    repo = os.environ["GITHUB_REPOSITORY"]
    runner = os.environ.get("RUNNER_NAME", "")
    out = subprocess.run(
        ["gh", "api", "--paginate", f"repos/{repo}/actions/runs/{run}/attempts/{attempt}/jobs", "--jq", ".jobs[]"],
        check=True, capture_output=True, text=True,
    ).stdout
    for line in out.splitlines():
        job = json.loads(line)
        if job.get("runner_name") == runner and job.get("status") != "completed":
            failed = [s["name"] for s in job.get("steps", []) if s.get("conclusion") == "failure"]
            return listed("Failed steps", failed).lstrip()
    return ""


def go(path):
    passed, failed, skipped, failures, output = 0, [], 0, [], {}
    with open(path, encoding="utf-8") as lines:
        for line in lines:
            try:
                event = json.loads(line)
            except ValueError:
                continue
            package = event.get("Package", "").removeprefix(GO_MODULE)
            key = f"{package} {event['Test']}" if event.get("Test") else package
            action = event.get("Action")
            if action == "output":
                output.setdefault(key, []).append(event.get("Output", ""))
            elif action == "pass" and event.get("Test"):
                passed += 1
            elif action == "skip" and event.get("Test"):
                skipped += 1
            elif action == "fail":
                failures.append(key)
    # A failed subtest also fails its parent; a package fails with its tests.
    tests = [f for f in failures if " " in f]
    names = [f for f in tests if not any(o != f and o.startswith(f + "/") for o in tests)]
    names += [f for f in failures if " " not in f and not any(t.startswith(f + " ") for t in tests)]
    for name in names:
        sys.stderr.write(f"--- {name}\n{''.join(output.get(name, []))}\n")
    return counts(passed, len([n for n in names if " " in n]), skipped) + listed("Failed", names)


def vitest(path):
    with open(path, encoding="utf-8") as file:
        result = json.load(file)
    names = []
    for suite in result.get("testResults", []):
        where = os.path.relpath(suite.get("name", ""), os.getcwd())
        failing = [a for a in suite.get("assertionResults", []) if a.get("status") == "failed"]
        names += [f"{where} › {a.get('fullName', a.get('title', ''))}" for a in failing]
        if suite.get("status") == "failed" and not failing:
            names.append(f"{where} (did not run)")
    summary = counts(result.get("numPassedTests", 0), result.get("numFailedTests", 0),
                     result.get("numPendingTests", 0) + result.get("numTodoTests", 0))
    return summary + listed("Failed", names)


def playwright(path):
    found, lists, current = {}, {"failed": [], "flaky": []}, None
    with open(path, encoding="utf-8", errors="replace") as lines:
        for line in lines:
            count = PLAYWRIGHT_COUNT.match(line)
            if count:
                found[count.group(2)] = int(count.group(1))
                current = count.group(2) if count.group(2) in lists else None
                continue
            test = PLAYWRIGHT_TEST.match(line)
            if current and test:
                lists[current].append(test.group(1))
            elif line.strip():
                current = None
    if not found:
        return "No result: the tests did not finish."
    summary = (f"Tests: **{found.get('passed', 0)} passed**, {found.get('failed', 0)} failed, "
               f"{found.get('flaky', 0)} flaky, {found.get('skipped', 0) + found.get('did not run', 0)} skipped")
    return summary + listed("Failed", lists["failed"]) + listed("Flaky (fail the run)", lists["flaky"])


if __name__ == "__main__":
    kind = sys.argv[1]
    try:
        text = steps() if kind == "steps" else {"go": go, "vitest": vitest, "playwright": playwright}[kind](sys.argv[2])
    except (OSError, ValueError, KeyError, subprocess.CalledProcessError) as error:
        text = f"Not summarised: {error.__class__.__name__}."
    print(text)
