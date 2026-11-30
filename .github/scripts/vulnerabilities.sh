#!/bin/sh
# Prints "release" if the last release reaches a known vulnerability that this commit fixes, and "ok" if it reaches none.
# Fails if this commit reaches one too.
set -eu

die() {
    echo "vulnerabilities: $*" >&2
    exit 1
}

tag=$(git tag -l | grep -Ex 'v[0-9]+\.[0-9]+\.[0-9]+' | sort -V | tail -n 1)
[ -n "$tag" ] || die "no release to check"

work=$(mktemp -d)
trap 'git worktree remove --force "$work/last" 2>/dev/null || true; rm -rf "$work"' EXIT
git worktree add --quiet --detach "$work/last" "$tag"
GOBIN="$work" go install golang.org/x/vuln/cmd/govulncheck@latest

affected() {
    code=0
    echo "== $2" >&2
    (cd "$1" && GOTOOLCHAIN=$(sed -n 's/^toolchain //p' go.mod) "$work/govulncheck" ./...) >&2 || code=$?
    [ "$code" -eq 0 ] || [ "$code" -eq 3 ] || die "govulncheck failed on $2"
    [ "$code" -eq 3 ]
}

if ! affected "$work/last" "$tag"; then
    echo ok
    exit 0
fi
if affected . main; then
    die "main reaches a vulnerability of $tag too"
fi
echo release
