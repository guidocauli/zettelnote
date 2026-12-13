#!/usr/bin/env bash
# build.sh — compila zettelnote per Linux, Windows e macOS.
# Guido Cauli <guido.cauli@gmail.com>
set -euo pipefail

APP="zettelnote"
VERSION="${1:-0.4.0}"
OUTDIR="dist/v${VERSION}"
LDFLAGS="-s -w -X main.version=${VERSION}"

# Target: GOOS/GOARCH
TARGETS=(
    "linux/amd64"
    "linux/arm64"
    "windows/amd64"
    "darwin/arm64"
    "darwin/amd64"
)

mkdir -p "$OUTDIR"

echo "=== Build ${APP} ${VERSION} ==="
echo "Output: ${OUTDIR}/"
echo

for target in "${TARGETS[@]}"; do
    GOOS="${target%%/*}"
    GOARCH="${target##*/}"

    suffix="${GOOS}-${GOARCH}"
    outfile="${APP}-${suffix}"
    if [ "$GOOS" = "windows" ]; then
        outfile="${outfile}.exe"
    fi

    printf "  %-20s → %s ... " "$target" "$outfile"

    CGO_ENABLED=0 GOOS="$GOOS" GOARCH="$GOARCH" \
        go build -ldflags "$LDFLAGS" -o "${OUTDIR}/${outfile}" .

    size=$(du -h "${OUTDIR}/${outfile}" | cut -f1)
    echo "OK (${size})"
done

echo
echo "=== Fatto. Binari in ${OUTDIR}/ ==="
ls -lh "$OUTDIR"/