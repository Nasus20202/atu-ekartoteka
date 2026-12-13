#!/usr/bin/env bash
# Creates or updates the one pull request comment that starts with a marker,
# so every push refreshes a report instead of adding a new comment.
# Usage: sticky-comment.sh <marker> <body-file>; needs GH_TOKEN and PR_NUMBER.
set -euo pipefail

marker="<!-- $1 -->"
body="${marker}"$'\n'"$(cat "$2")"
comments="repos/${GITHUB_REPOSITORY}/issues/${PR_NUMBER}/comments"

id=$(gh api --paginate "$comments" \
  --jq ".[] | select(.body | startswith(\"${marker}\")) | .id" | tail -n 1)

if [ -n "$id" ]; then
  gh api -X PATCH "repos/${GITHUB_REPOSITORY}/issues/comments/${id}" -f body="$body" > /dev/null
else
  gh api "$comments" -f body="$body" > /dev/null
fi
