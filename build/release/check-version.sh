#!/usr/bin/env bash

# Fails unless a release tag names the version in config/constants.go. A suffix
# such as -rc1 is allowed.
#
#   build/release/check-version.sh v0.5.0-rc1

set -o errexit
set -o nounset
set -o pipefail

cd "$(dirname "${BASH_SOURCE[0]}")/../.."

TAG="$1"
VERSION="$(sed -n 's/.*StaticVersionNumber = "\([^"]*\)".*/\1/p' config/constants.go)"

if [[ "$TAG" != "v$VERSION" && "$TAG" != "v$VERSION-"* ]]; then
	echo "The tag is $TAG, but config/constants.go says $VERSION." >&2
	exit 1
fi
