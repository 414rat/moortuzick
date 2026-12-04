#!/bin/sh
set -eu

if [ "$#" -gt 1 ]; then
    printf '%s\n' 'Usage: sh scripts/push.sh [remote]' >&2
    exit 1
fi

repo_root=$(git rev-parse --show-toplevel)
cd "$repo_root"
. ./scripts/version-common.sh
remote=${1:-origin}
branch=$(git symbolic-ref --quiet --short HEAD) || {
    printf '%s\n' 'Switch to a branch before publishing a build.' >&2
    exit 1
}
git remote get-url "$remote" >/dev/null
if [ -n "$(git status --porcelain --untracked-files=normal)" ]; then
    printf '%s\n' 'Commit the project changes before publishing. No files were staged or changed.' >&2
    exit 1
fi

current=$(cat "$version_file")
build=$(version_build "$current") || {
    printf 'Invalid application version: %s\n' "$current" >&2
    exit 1
}

# Reuse a prepared version commit after a failed push instead of bumping twice.
prepared=false
subject=$(git log -1 --format=%s)
changed=$(git diff-tree --root --no-commit-id --name-only -r HEAD)
if [ "$subject" = "build: advance application build to $current" ] &&
    [ "$changed" = "$version_file" ]; then
    # A switch of remote is a new publication, not a retry of the old one.
    published_refs=$(git for-each-ref --contains HEAD --format='%(refname)' refs/remotes)
    if [ -z "$published_refs" ]; then
        prepared=true
    fi
fi

if [ "$prepared" = false ]; then
    next=$((build + 1))
    if [ "${#next}" -gt 9 ]; then
        printf '%s\n' 'Application build counter is exhausted.' >&2
        exit 1
    fi
    release=${current%+build.*}
    current="$release+build.$next"
    printf '%s\n' "$current" > "$version_file"
    git add -- "$version_file"
    git commit -m "build: advance application build to $current" --only -- "$version_file"
else
    printf 'Retrying the prepared application build %s\n' "$current"
fi

# An explicit branch target keeps this helper independent of push.default.
git push --set-upstream "$remote" "HEAD:refs/heads/$branch"
