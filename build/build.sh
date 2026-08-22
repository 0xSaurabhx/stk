#!/bin/bash
set -e

# STK CLI - Cross-compilation script
# Builds for all supported platforms and compresses with UPX

# Configuration
VERSION="${VERSION:-$(git describe --tags --always --dirty 2>/dev/null || echo 'dev')}"
COMMIT="${COMMIT:-$(git rev-parse --short HEAD 2>/dev/null || echo 'none')}"
DATE="${DATE:-$(date -u +%Y-%m-%dT%H:%M:%SZ)}"
BUILD_DIR="build/bin"
LDFLAGS="-s -w -X main.version=${VERSION} -X main.commit=${COMMIT} -X main.date=${DATE}"

# Supported platforms
PLATFORMS=(
    "linux/amd64"
    "darwin/amd64"
    "darwin/arm64"
    "windows/amd64"
)

# Colors
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

log_info() {
    echo -e "${GREEN}✓${NC} $1"
}

log_warn() {
    echo -e "${YELLOW}⚠${NC} $1"
}

log_error() {
    echo -e "${RED}✗${NC} $1"
}

# Check for required tools
check_deps() {
    echo "Checking build dependencies..."
    
    if ! command -v go &> /dev/null; then
        log_error "Go is not installed"
        exit 1
    fi
    
    if ! command -v upx &> /dev/null; then
        log_warn "UPX not found - binaries will not be compressed"
        log_warn "Install: sudo apt install upx-ucl (Linux) or brew install upx (macOS)"
        HAS_UPX=false
    else
        HAS_UPX=true
    fi
    
    log_info "Build dependencies OK"
}

# Build for a specific platform
build_platform() {
    local platform=$1
    local goos=${platform%/*}
    local goarch=${platform#*/}
    local output="${BUILD_DIR}/stk-${goos}-${goarch}"
    
    if [ "$goos" = "windows" ]; then
        output="${output}.exe"
    fi
    
    echo "Building for ${goos}/${goarch}..."
    
    GOOS=$goos GOARCH=$goarch go build \
        -ldflags="$LDFLAGS" \
        -o "$output" \
        .
    
    log_info "Built: $(basename $output)"
}

# Compress binary with UPX
compress_binary() {
    local binary=$1
    
    if [ "$HAS_UPX" = true ] && [ -f "$binary" ]; then
        echo "Compressing $(basename $binary)..."
        upx --best --lzma "$binary" 2>/dev/null || {
            log_warn "UPX compression failed for $(basename $binary)"
            return 0
        }
        log_info "Compressed: $(basename $binary)"
    fi
}

# Main build process
main() {
    echo "=========================================="
    echo "  STK CLI Build Script"
    echo "  Version: $VERSION"
    echo "  Commit:  $COMMIT"
    echo "=========================================="
    echo ""
    
    # Check dependencies
    check_deps
    
    # Create build directory
    mkdir -p "$BUILD_DIR"
    
    # Build for all platforms
    echo ""
    echo "Building for ${#PLATFORMS[@]} platforms..."
    echo ""
    
    for platform in "${PLATFORMS[@]}"; do
        build_platform "$platform"
    done
    
    # Compress binaries
    echo ""
    echo "Compressing binaries..."
    echo ""
    
    for platform in "${PLATFORMS[@]}"; do
        goos=${platform%/*}
        goarch=${platform#*/}
        binary="${BUILD_DIR}/stk-${goos}-${goarch}"
        
        if [ "$goos" = "windows" ]; then
            binary="${binary}.exe"
        fi
        
        compress_binary "$binary"
    done
    
    # Summary
    echo ""
    echo "=========================================="
    echo "  Build Complete!"
    echo "=========================================="
    echo ""
    echo "Binaries in ${BUILD_DIR}:"
    ls -lh "$BUILD_DIR"/ | grep -v "^total"
    echo ""
    echo "Binary sizes:"
    du -sh "$BUILD_DIR"/*
}

# Run main function
main "$@"
