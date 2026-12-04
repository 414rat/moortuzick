#!/bin/sh
set -eu

cd "$(git rev-parse --show-toplevel)"
existing=$(git config --get core.hooksPath || :)
if [ -n "$existing" ] && [ "$existing" != .githooks ]; then
    printf 'Existing core.hooksPath is %s; integrate the version check there first.\n' "$existing" >&2
    exit 1
fi
if [ -z "$existing" ] && [ -f "$(git rev-parse --git-path hooks/pre-push)" ]; then
    printf '%s\n' 'An existing pre-push hook was found; integrate it before installing.' >&2
    exit 1
fi
chmod +x .githooks/pre-push
git config --local core.hooksPath .githooks
printf '%s\n' 'Application version check enabled. Publish with: sh scripts/push.sh [remote]'
