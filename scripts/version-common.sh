#!/bin/sh

version_file=internal/version/VERSION

# Accept a fixed release and a non-negative, monotonically increasing build.
version_build() {
    value=$1
    release=${value%+build.*}
    number=${value##*+build.}
    if [ "$release" = "$value" ] ||
        ! printf '%s\n' "$release" | grep -Eq '^[0-9]+\.[0-9]+\.[0-9]+$'; then
        return 1
    fi
    case "$number" in
        ''|*[!0-9]*) return 1 ;;
        0) ;;
        0*) return 1 ;;
    esac
    # Keep shell arithmetic portable, including Git for Windows.
    if [ "${#number}" -gt 9 ]; then
        return 1
    fi
    printf '%s\n' "$number"
}

zero_oid() {
    case "$1" in
        *[!0]*) return 1 ;;
        *) return 0 ;;
    esac
}
