#!/bin/bash
set -e

# STK CLI - Cross-compilation script
VERSION="${VERSION:-$(git describe --tags --always --dirty 2>/dev/null || echo 'dev')}"
COMMIT="${COMMIT:-$(git rev-parse --short HEAD 2>/dev/null || echo 'none')}"
DATE="${DATE:-$(date -u +%Y-%m-%dT%H:%M:%SZ)}"
BUILD_DIR="build/bin"
LDFLAGS="-s -w -X main.version=${VERSION} -X main.commit=${COMMIT} -X main.date=${DATE}"

PLATFORMS=(
    "linux/amd64"
    "darwin/amd64"
    "darwin/arm64"
    "windows/amd64"
)

GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m'

log_info() { echo -e "${GREEN}✓${NC} $1"; }
log_warn() { echo -e "${YELLOW}⚠${NC} $1"; }

# Check for UPX
HAS_UPX=false
if command -v upx &> /dev/null; then
    HAS_UPX=true
else
    log_warn "UPX not found — binaries will not be compressed"
    log_warn "Install: sudo apt install upx-ucl (Linux) or brew install upx (macOS)"
fi

# Create build directory
mkdir -p "$BUILD_DIR"

echo "Building stk ${VERSION} for ${#PLATFORMS[@]} platforms..."
echo ""

for platform in "${PLATFORMS[@]}"; do
    goos=${platform%/*}
    goarch=${platform#*/}
    output="${BUILD_DIR}/stk-${goos}-${goarch}"

    if [ "$goos" = "windows" ]; then
        output="${output}.exe"
    fi

    echo "Building ${goos}/${goarch}..."
    GOOS=$goos GOARCH=$goarch go build -ldflags="$LDFLAGS" -o "$output" .
    log_info "Built: $(basename $output)"

    # Compress with UPX
    if [ "$HAS_UPX" = true ]; then
        upx_args="--best --lzma"
        # macOS needs --force-macos flag
        if [ "$goos" = "darwin" ]; then
            upx_args="$upx_args --force-macos"
        fi
        upx $upx_args "$output" 2>&1 | grep -E "File size|Packed"
    fi
done

echo ""
echo "=== Build Complete ==="
echo ""
du -sh "$BUILD_DIR"/stk-*
echo ""
echo "All binaries under 3MB:"
for f in "$BUILD_DIR"/stk-*; do
    size=$(stat --format="%s" "$f" 2>/dev/null || stat -f "%z" "$f" 2>/dev/null)
    size_kb=$((size / 1024))
    if [ "$size_kb" -lt 3072 ]; then
        log_info "$(basename $f): ${size_kb}KB"
    else
        log_warn "$(basename $f): ${size_kb}KB (over 3MB!)"
    fi
done
