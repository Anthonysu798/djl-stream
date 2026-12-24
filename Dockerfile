# Builds the container image, and the Linux binaries attached to a release
# (`--target binary`, see build/release/build.sh).
#
# The web interface is embedded from static/web, so run build/web/bundleWeb.sh
# before building this.

FROM --platform=$BUILDPLATFORM tonistiigi/xx:1.10.0 AS xx

# Cross-compiles from the build machine's own platform, so only the runtime
# stage at the end needs emulation.
FROM --platform=$BUILDPLATFORM golang:1.26-alpine AS build
COPY --from=xx / /
RUN apk add --no-cache clang lld file

WORKDIR /build
COPY go.mod go.sum ./
RUN go mod download

ARG TARGETPLATFORM
RUN xx-apk add --no-cache gcc musl-dev

COPY . .

# Without a version the binary reports the one in config/constants.go.
ARG VERSION=""
ARG GIT_COMMIT=""
ARG NAME=docker
RUN --mount=type=cache,target=/root/.cache/go-build \
	pkg=github.com/Anthonysu798/djl-stream/config && \
	CGO_ENABLED=1 xx-go build \
		-tags sqlite_omit_load_extension \
		-ldflags "-linkmode external -extldflags -static -s -w -X $pkg.GitCommit=$GIT_COMMIT -X $pkg.BuildPlatform=$NAME ${VERSION:+-X $pkg.VersionNumber=$VERSION}" \
		-o /out/djl-stream . && \
	xx-verify --static /out/djl-stream

FROM scratch AS binary
COPY --from=build /out/djl-stream /djl-stream

FROM alpine:3.24.0
RUN apk add --no-cache ffmpeg ca-certificates && \
	addgroup -g 101 -S djl-stream && \
	adduser -u 101 -S djl-stream -G djl-stream && \
	mkdir -p /app/data && \
	chown -R djl-stream:djl-stream /app

WORKDIR /app
COPY --from=build /out/djl-stream /app/djl-stream
COPY LICENSE THIRD-PARTY-LICENSES.txt THIRD-PARTY-NOTICES.md /usr/share/licenses/djl-stream/
USER djl-stream
VOLUME /app/data
ENTRYPOINT ["/app/djl-stream"]
EXPOSE 8080 1935
