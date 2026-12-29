# Build and publish a DJL Stream release

A release is a set of standalone archives attached to a GitHub release, plus a container image. GitHub Actions builds both when a version tag is pushed.

The archives and the binary inside them are named `djl-stream`. The licence files travel with both.

## Publish a release

1. Set `StaticVersionNumber` in [`config/constants.go`](../config/constants.go) the version in `openapi.yaml` and `DJL_STREAM_VERSION` in [`deploy/.env.example`](../deploy/.env.example) to the new version, and merge that to `develop`.
2. Wait until the checks on that commit of `develop` have passed. The release workflow does not run them again, except for the Go tests on macOS. **Go Tests on macOS** often fails only because GitHub has no Mac, and then a job in it says that nothing was tested. That is no reason to wait.
3. Tag the commit and push the tag:

   ```bash
   git tag v0.5.0
   git push origin v0.5.0
   ```

The tag has to be a [semantic version](https://semver.org/) with a leading `v`, and match `StaticVersionNumber`, apart from a suffix. Otherwise nothing is published. This starts two workflows:

- **Release** builds the web interface and the archives for every platform, and creates the GitHub release with generated notes and a `SHA256SUMS` file. Edit the notes on GitHub afterwards. When GitHub has no Mac for it, the job for macOS is cancelled after 15 to 30 minutes and nothing is published. Choose **Re-run failed jobs** then, as often as it takes.
- **Container image** publishes `ghcr.io/anthonysu798/djl-stream:0.5.0` and moves `:latest` to it.

A tag with a suffix, such as `v0.5.0-rc1`, becomes a pre-release and leaves `:latest` alone.

The admin's update notice reads the latest release of this repository and compares its tag with the running version. Drafts and pre-releases are ignored.

## Container images

Every push to `develop` publishes `ghcr.io/anthonysu798/djl-stream:develop`. To run an image, keeping its data in a volume:

```bash
docker run -d --name djl-stream -p 8080:8080 -p 1935:1935 -v djl-stream-data:/app/data ghcr.io/anthonysu798/djl-stream:latest
```

The server runs as user 101 in the container. If you mount a directory instead of a volume, that user has to be able to write to it.

## Build by hand

The web interface is compiled into the binary from `static/web`, so build it first:

```bash
./build/web/bundleWeb.sh
```

Then build the archives. They are written to `dist`:

```bash
./build/release/build.sh 0.5.0
```

Linux archives are cross-compiled with Docker. The macOS archives can only be built on a Mac with Go and the Xcode command line tools. To build only some platforms, name them:

```bash
./build/release/build.sh 0.5.0 linux-64bit linux-arm64
```

The names are `linux-64bit`, `linux-32bit`, `linux-arm64`, `linux-arm7`, `macOS-64bit` and `macOS-arm64`.

To build a container image for your own registry:

```bash
docker build --build-arg VERSION=0.5.0 -t registry.example.com/you/djl-stream:0.5.0 .
```
