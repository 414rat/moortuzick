#!/bin/sh
# Integration checks for Git publication only. Does not build or run the game.
set -eu

source_root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
mkdir -p "$source_root/.cache"
test_root=$(mktemp -d "$source_root/.cache/versioning-test.XXXXXX")
work="$test_root/work"
remote="$test_root/remote.git"
git init -q --initial-branch=main --bare "$remote"
git init -q --initial-branch=main "$work"
cd "$work"
git config user.name 'Versioning test'
git config user.email 'version-test@example.invalid'
git config commit.gpgsign false
mkdir -p scripts .githooks internal/version
cp "$source_root/.gitattributes" .
cp "$source_root/scripts/push.sh" "$source_root/scripts/version-common.sh" "$source_root/scripts/install-hooks.sh" scripts/
cp "$source_root/.githooks/pre-push" .githooks/
printf '%s\n' '0.1.0+build.1' > internal/version/VERSION
git add .
git update-index --chmod=+x .githooks/pre-push
git commit -qm 'Initial fixture'
git remote add origin "$remote"
sh scripts/install-hooks.sh > "$test_root/install.log"

assert_version() {
    actual=$(git --git-dir="$remote" show refs/heads/main:internal/version/VERSION)
    if [ "$actual" != "$1" ]; then
        printf 'Expected remote version %s, got %s\n' "$1" "$actual" >&2
        exit 1
    fi
}

sh scripts/push.sh > "$test_root/push-1.log" 2>&1
assert_version '0.1.0+build.2'
sh scripts/push.sh > "$test_root/push-2.log" 2>&1
assert_version '0.1.0+build.3'

# A failed publication leaves one prepared build, reused on retry.
git remote set-url --push origin "$test_root/missing.git"
if sh scripts/push.sh > "$test_root/failed-push.log" 2>&1; then
    printf '%s\n' 'Expected a failed publication to a missing remote.' >&2
    exit 1
fi
prepared=$(git rev-parse HEAD)
git remote set-url --push origin "$remote"
sh scripts/push.sh > "$test_root/retry.log" 2>&1
assert_version '0.1.0+build.4'
test "$(git rev-parse HEAD)" = "$prepared"

# Inspect the outgoing commit, not a potentially changed working-copy version.
printf '%s\n' 'fixture change' > feature.txt
git add feature.txt
git commit -qm 'Change without a build bump'
if git push origin HEAD:refs/heads/main > "$test_root/rejected-push.log" 2>&1; then
    printf '%s\n' 'Expected the hook to reject a branch update without a build bump.' >&2
    exit 1
fi
grep -q 'Application build must increase' "$test_root/rejected-push.log"
assert_version '0.1.0+build.4'
sh scripts/push.sh > "$test_root/push-3.log" 2>&1
assert_version '0.1.0+build.5'

# Switching remote must prepare a new build even when that remote is empty.
git init -q --initial-branch=main --bare "$test_root/backup.git"
git remote add backup "$test_root/backup.git"
sh scripts/push.sh backup > "$test_root/backup-push.log" 2>&1
test "$(git --git-dir="$test_root/backup.git" show refs/heads/main:internal/version/VERSION)" = '0.1.0+build.6'
sh scripts/push.sh > "$test_root/return-to-origin.log" 2>&1
assert_version '0.1.0+build.7'

# Publishing must never stage or commit unrelated, unfinished work.
printf '%s\n' 'unfinished work' > uncommitted.txt
before=$(git rev-parse HEAD)
if sh scripts/push.sh > "$test_root/dirty-worktree.log" 2>&1; then
    printf '%s\n' 'Expected publishing to reject unfinished work.' >&2
    exit 1
fi
test "$(git rev-parse HEAD)" = "$before"
test "$(cat uncommitted.txt)" = 'unfinished work'
test "$(cat internal/version/VERSION)" = '0.1.0+build.7'

# A fresh Windows-style clone keeps shell files usable with CRLF conversion on.
git clone -q --config core.autocrlf=true "$remote" "$test_root/clone"
cd "$test_root/clone"
git config user.name 'Versioning test'
git config user.email 'version-test@example.invalid'
git config commit.gpgsign false
sh scripts/install-hooks.sh > "$test_root/clone-install.log"
sh scripts/push.sh > "$test_root/clone-push.log" 2>&1
assert_version '0.1.0+build.8'
printf '%s\n' 'Versioning checks passed: increment, published metadata, retry, hook rejection, remote switch, unfinished work, fresh clone.'
printf 'Local fixtures and logs: %s\n' "$test_root"
