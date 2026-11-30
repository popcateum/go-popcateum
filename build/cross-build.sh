#!/bin/sh
set -eu

cd "$(dirname "$0")/.."
export GOTOOLCHAIN="${GOTOOLCHAIN:-auto}"
export CGO_ENABLED=0

if [ "$#" -eq 0 ]; then
    set -- ./cmd/...
fi

ldflags="-s -w"
if commit=$(git rev-parse --verify HEAD 2>/dev/null); then
    commit_date=$(TZ=UTC git show -s --date=format-local:%Y%m%d --format=%cd HEAD)
    version_pkg=github.com/popcateum/go-popcateum/internal/version
    ldflags="$ldflags -X $version_pkg.gitCommit=$commit -X $version_pkg.gitDate=$commit_date"
fi

for target in windows-amd64 linux-amd64 linux-arm64 darwin-arm64 darwin-amd64; do
    out="build/bin/$target"
    mkdir -p "$out"
    printf 'Building %s in %s\n' "$target" "$out"
    GOOS="${target%-*}" GOARCH="${target#*-}" \
        go build -trimpath -ldflags "$ldflags" -tags urfave_cli_no_docs -o "$out/" "$@"
done
