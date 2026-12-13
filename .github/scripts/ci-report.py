#!/usr/bin/env python3
"""Writes one job's section of the single "CI results" comment of a pull request.

Usage: ci-report.py <section> <title> <outcome> <body-file>
Needs GH_TOKEN, GITHUB_REPOSITORY, PR_NUMBER (and GITHUB_SERVER_URL, GITHUB_RUN_ID
for the run link). Jobs run in parallel, so after writing the section is read back
and written again until it survives; every job writes to the oldest report comment.
"""
import json
import os
import random
import re
import subprocess
import sys
import time

MARKER = "<!-- ci-report -->"
HEADER = "## CI results"
# Sections keep this order whichever job finishes first.
ORDER = [
    "go-coverage",
    "web-coverage",
    "e2e-chromium",
    "e2e-firefox",
    "e2e-webkit",
    "performance",
]
ICONS = {"success": "✅", "failure": "❌", "cancelled": "⚪", "skipped": "⚪"}
ATTEMPTS = 6


def gh(*args, body=None):
    command = ["gh", "api", *args]
    if body is not None:
        command += ["-f", f"body={body}"]
    out = subprocess.run(command, check=True, capture_output=True, text=True).stdout
    return json.loads(out) if out.strip() else None


def report_comments(repo, pr):
    pages = subprocess.run(
        ["gh", "api", "--paginate", "--slurp", f"repos/{repo}/issues/{pr}/comments"],
        check=True, capture_output=True, text=True,
    ).stdout
    comments = [c for page in json.loads(pages) for c in page]
    return sorted(
        (c for c in comments if c["body"].startswith(MARKER)), key=lambda c: c["id"]
    )


def sections_of(body):
    found = re.findall(r"<!-- section:([\w-]+) -->\n(.*?)\n<!-- /section:\1 -->", body, re.S)
    return dict(found)


def render(sections):
    names = sorted(sections, key=lambda n: (ORDER.index(n) if n in ORDER else len(ORDER), n))
    parts = [f"<!-- section:{n} -->\n{sections[n]}\n<!-- /section:{n} -->" for n in names]
    return "\n\n".join([MARKER, HEADER, *parts])


def main():
    section, title, outcome, body_file = sys.argv[1:5]
    repo, pr = os.environ["GITHUB_REPOSITORY"], os.environ["PR_NUMBER"]
    run = f"{os.environ.get('GITHUB_SERVER_URL', 'https://github.com')}/{repo}/actions/runs/{os.environ.get('GITHUB_RUN_ID', '')}"
    with open(body_file, encoding="utf-8") as f:
        details = f.read().strip()
    icon = ICONS.get(outcome, "⚪")
    content = f"### {icon} {title}\n\n{details}\n\n[Run]({run})".replace("\n\n\n", "\n\n")

    for _ in range(ATTEMPTS):
        existing = report_comments(repo, pr)
        if existing:
            target = existing[0]
            sections = sections_of(target["body"])
            sections[section] = content
            gh("-X", "PATCH", f"repos/{repo}/issues/comments/{target['id']}", body=render(sections))
        else:
            gh(f"repos/{repo}/issues/{pr}/comments", body=render({section: content}))
        time.sleep(random.uniform(2, 6))
        existing = report_comments(repo, pr)
        # A comment created by a job that raced this one is merged into the oldest.
        for extra in existing[1:]:
            merged = sections_of(existing[0]["body"])
            for name, text in sections_of(extra["body"]).items():
                merged.setdefault(name, text)
            gh("-X", "PATCH", f"repos/{repo}/issues/comments/{existing[0]['id']}", body=render(merged))
            gh("-X", "DELETE", f"repos/{repo}/issues/comments/{extra['id']}")
        if existing and sections_of(report_comments(repo, pr)[0]["body"]).get(section) == content:
            return
    sys.exit(f"ci-report: section {section} did not survive {ATTEMPTS} attempts")


if __name__ == "__main__":
    main()
