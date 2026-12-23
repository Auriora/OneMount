#!/bin/bash
# Simple script to build OneMount Debian package in Docker

set -e

case "${1:-}" in
    "") SOURCE_ONLY=0 ;;
    --source-only) SOURCE_ONLY=1 ;;
    *) echo "Usage: $0 [--source-only]" >&2; exit 2 ;;
esac

# Colors
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

print_info() {
    echo -e "${BLUE}[INFO]${NC} $1"
}

print_success() {
    echo -e "${GREEN}[SUCCESS]${NC} $1"
}

print_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

# Read the upstream version and Debian revision from the packaged changelog
DEB_VERSION=$(awk 'NR == 1 {print substr($2, 2, length($2)-2)}' packaging/ubuntu/changelog)
VERSION=${DEB_VERSION%-*}
RELEASE=${DEB_VERSION##*-}
[[ "$VERSION" != "$DEB_VERSION" ]] || { echo "Missing Debian revision" >&2; exit 1; }

print_info "Building OneMount v${VERSION}-${RELEASE} Debian package"

# Ensure build directories exist
mkdir -p build/packages/deb build/temp

# Clean previous builds
print_info "Cleaning previous builds..."
rm -f build/packages/deb/*.deb build/packages/deb/*.dsc build/packages/deb/*.changes build/packages/deb/*.tar.*
rm -rf build/temp/*

# Build the Docker image if needed
print_info "Ensuring Docker image is available..."
BUILDER_IMAGE=${ONEMOUNT_DEB_BUILDER:-onemount-deb-builder:latest}
if ! docker image inspect "$BUILDER_IMAGE" >/dev/null 2>&1; then
    print_info "Building Docker image..."
    docker build -t "$BUILDER_IMAGE" -f docker/images/deb-builder/Dockerfile .
fi

# Run the build in Docker
print_info "Starting Docker build..."
docker run --rm \
    -v "$(pwd):/build:rw" \
    -w /build \
    -u "$(id -u):$(id -g)" \
    -e SOURCE_ONLY="$SOURCE_ONLY" \
    -e HOME=/tmp \
    -e GOPATH=/tmp/go \
    -e GOCACHE=/tmp/go-cache \
    -e GOMODCACHE=/tmp/go/pkg/mod \
    --entrypoint /bin/bash \
    "$BUILDER_IMAGE" \
    -c '
set -e

VERSION="'"${VERSION}"'"
RELEASE="'"${RELEASE}"'"

echo "[INFO] Creating source tarball..."
mkdir -p build/temp/onemount-${VERSION}

# Copy source files
git ls-files > build/temp/filelist.txt
git rev-parse HEAD > build/temp/.commit
rsync -a --files-from=build/temp/filelist.txt . build/temp/onemount-${VERSION}/
cp build/temp/.commit build/temp/onemount-${VERSION}/

# Use Ubuntu packaging (compatible with Debian)
mv build/temp/onemount-${VERSION}/packaging/ubuntu build/temp/onemount-${VERSION}/debian

# Create vendor directory
echo "[INFO] Creating Go vendor directory..."
go mod vendor -o "build/temp/onemount-${VERSION}/vendor"

# Create source tarball
echo "[INFO] Creating source tarball..."
export SOURCE_DATE_EPOCH=$(git log -1 --format=%ct)
# Normalize checkout permissions and timestamps for both upstream and Debian archives.
tree="build/temp/onemount-${VERSION}"
chmod -R u=rwX,go=rX "$tree"
find "$tree" -exec touch -h -d "@$SOURCE_DATE_EPOCH" {} +
tar --sort=name --mtime="@$SOURCE_DATE_EPOCH" --owner=0 --group=0 --numeric-owner \
    -czf "build/temp/onemount_${VERSION}.orig.tar.gz" -C build/temp "onemount-${VERSION}"
build_package() {
    python3 -c "import subprocess,sys; subprocess.run(sys.argv[2:],cwd=sys.argv[1],check=True)" \
        "build/temp/onemount-${VERSION}" dpkg-buildpackage "$@" -d -us -uc
}

# Build source package
echo "[INFO] Building source package..."
build_package -S -sa

# Move source package files
mv build/temp/onemount_${VERSION}*.dsc build/packages/deb/ 2>/dev/null || true
mv build/temp/onemount_${VERSION}*_source.* build/packages/deb/ 2>/dev/null || true

if [[ "$SOURCE_ONLY" == 1 ]]; then
    mv build/temp/onemount_${VERSION}*.tar.* build/packages/deb/
    exit 0
fi

# Build binary package
echo "[INFO] Building binary package..."
build_package -b

# Move binary package files
mv build/temp/onemount_${VERSION}*.deb build/packages/deb/ 2>/dev/null || true
mv build/temp/onemount*_${VERSION}*.deb build/packages/deb/ 2>/dev/null || true
mv build/temp/onemount_${VERSION}*_amd64.* build/packages/deb/ 2>/dev/null || true
mv build/temp/onemount_${VERSION}*.tar.* build/packages/deb/ 2>/dev/null || true

# Clean up
echo "[INFO] Cleaning up build artifacts..."
rm -rf build/temp/*

echo "[SUCCESS] Build completed!"
ls -lh build/packages/deb/
'

print_success "Debian package built successfully!"
print_info "Package location: build/packages/deb/"
ls -lh build/packages/deb/*.dsc
if [[ "$SOURCE_ONLY" == 0 ]]; then ls -lh build/packages/deb/*.deb; fi
