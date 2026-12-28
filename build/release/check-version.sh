#!/usr/bin/env bash

# Fails unless a release tag names the version in config/constants.go. A suffix
# such as -rc1 is allowed. For a release, deploy/.env.example has to name it too.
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

# People who follow docs/deploy.md run the version that this file names.
if [[ "$TAG" == "v$VERSION" ]] && ! grep -qx "DJL_STREAM_VERSION=$VERSION" deploy/.env.example; then
	echo "deploy/.env.example does not name version $VERSION." >&2
	exit 1
fi
