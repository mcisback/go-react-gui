#!/usr/bin/env bash
# Usage: greg/checked.sh <commit>
# Waits for CI of a commit, and fails unless it has succeeded.
set -euo pipefail

while true; do
	runs=$(gh run list --workflow ci.yml --commit "$1" --json status,conclusion --jq '.[] | .status + " " + .conclusion')
	if grep -q "^completed success$" <<< "$runs"; then
		echo "CI has succeeded for $1."
		exit 0
	fi
	if [ -z "$runs" ] || ! grep -qv "^completed " <<< "$runs"; then
		echo "CI has not succeeded for $1: ${runs:-it did not run}" >&2
		exit 1
	fi
	sleep "${WAIT:-30}"
done
