#!/usr/bin/env bash

# Builds release archives into dist/.
#
#   build/release/build.sh 0.5.0                           # every platform this machine can build
#   build/release/build.sh 0.5.0 linux-64bit linux-arm64   # only these
#
# Linux binaries are cross-compiled with Docker (see the Dockerfile). macOS
# binaries need a Mac with Go and the Xcode command line tools.
#
# The web interface is embedded from static/web, so run build/web/bundleWeb.sh
# first.

set -o errexit
set -o nounset
set -o pipefail

if [ $# -lt 1 ]; then
	echo "Usage: $0 VERSION [PLATFORM...]" >&2
	exit 1
fi

VERSION="${1#v}"
shift

cd "$(dirname "${BASH_SOURCE[0]}")/../.."
COMMIT="$(git rev-parse HEAD)"

if [ $# -eq 0 ]; then
	set -- linux-64bit linux-32bit linux-arm64 linux-arm7
	if [ "$(uname -s)" = "Darwin" ]; then
		set -- "$@" macOS-64bit macOS-arm64
	fi
fi

# build_linux NAME DOCKER_PLATFORM OUTPUT_DIRECTORY
build_linux() {
	docker buildx build . \
		--platform "$2" \
		--target binary \
		--build-arg "VERSION=$VERSION" \
		--build-arg "GIT_COMMIT=$COMMIT" \
		--build-arg "NAME=$1" \
		--output "type=local,dest=$3"
}

# build_macos NAME GOARCH CLANG_ARCH OUTPUT_DIRECTORY
build_macos() {
	local pkg="github.com/Anthonysu798/djl-stream/config"
	# macOS does not support fully static executables.
	CGO_ENABLED=1 GOOS=darwin GOARCH="$2" CC="clang -arch $3" CXX="clang++ -arch $3" go build \
		-tags sqlite_omit_load_extension \
		-ldflags "-s -w -X $pkg.GitCommit=$COMMIT -X $pkg.VersionNumber=$VERSION -X $pkg.BuildPlatform=$1" \
		-o "$4/djl-stream" .
}

mkdir -p dist
STAGING="$(mktemp -d)"
trap 'rm -rf "$STAGING"' EXIT

for name in "$@"; do
	echo "Building $name..."
	out="$STAGING/$name"
	mkdir -p "$out"
	case "$name" in
		linux-64bit) build_linux "$name" linux/amd64 "$out" ;;
		linux-32bit) build_linux "$name" linux/386 "$out" ;;
		linux-arm64) build_linux "$name" linux/arm64 "$out" ;;
		linux-arm7) build_linux "$name" linux/arm/v7 "$out" ;;
		macOS-64bit) build_macos "$name" amd64 x86_64 "$out" ;;
		macOS-arm64) build_macos "$name" arm64 arm64 "$out" ;;
		*)
			echo "Unknown platform: $name" >&2
			exit 1
			;;
	esac
	archive="$PWD/dist/djl-stream-$VERSION-$name.zip"
	rm -f "$archive"
	cp LICENSE THIRD-PARTY-LICENSES.txt THIRD-PARTY-NOTICES.md "$out"
	(cd "$out" && zip -q -9 "$archive" -- *)
	echo "Wrote $archive"
done
