<p align="center">
  <img src="static/img/logo.png" alt="DJL Stream" width="128">
</p>

# DJL Stream

DJL Stream is a live streaming platform you run yourself. People sign up on your site, get a channel under their username and stream on it with OBS or any other software. Visitors find what is live on the start page, watch without an account, and follow and chat with one.

- **Many channels at once**, each with its own stream key, player, chat, followers and statistics
- **A chat per channel** with moderators, bans, slow mode, blocked words and protection against spam
- **Bots kept out** by the server itself: a proof of work at sign-up, confirmed email addresses, limits
- **Levels and a daily streak** for watching, chatting and streaming
- **More than 90 languages**, including those written from right to left
- **Your own channel** with plugins, the Fediverse, recordings, embeds and a password for private shows
- **No tracking, no ads, no outside service**: one Go program, one SQLite database, and ffmpeg

The admin lives at `/admin` on the same server. The [guide](docs/guide.md) covers running the platform, going live, video settings, storage, HTTPS and everything else you can set up. Read [Before you open the site](docs/guide.md#before-you-open-the-site) before you let strangers in: the legal pages need your name, and a lawyer.

## Run it

You need [ffmpeg](https://ffmpeg.org/download.html) on your `PATH`, unless you use the container image, which includes it.

### Download

Get the archive for your system from the [releases page](https://github.com/Anthonysu798/djl-stream/releases/latest):

| System                            | File ends in      |
| --------------------------------- | ----------------- |
| Linux, most servers and PCs       | `linux-64bit.zip` |
| Linux on 64-bit ARM, Raspberry Pi | `linux-arm64.zip` |
| Linux on 32-bit ARM               | `linux-arm7.zip`  |
| Linux on 32-bit PCs               | `linux-32bit.zip` |
| macOS on Apple silicon            | `macOS-arm64.zip` |
| macOS on Intel                    | `macOS-64bit.zip` |

Unpack it into a directory of its own and start it there. Everything the server stores goes into `data` beside it.

```bash
unzip djl-stream-*.zip -d djl-stream
cd djl-stream
./djl-stream
```

The macOS files are not signed by Apple, so macOS refuses to open one that came through a browser. Allow it once with `xattr -d com.apple.quarantine djl-stream`.

### Container

```bash
docker run -d --name djl-stream -p 8080:8080 -p 1935:1935 -v djl-stream-data:/app/data ghcr.io/anthonysu798/djl-stream:latest
docker logs djl-stream         # shows the first admin password and stream key
```

To run an open site on a server of its own, with HTTPS, email and backups, follow [Deploy DJL Stream](docs/deploy.md).

### Build from source

You need [Go](https://go.dev/dl/) 1.26 or newer, a C compiler such as GCC or Clang, and [Node.js](https://nodejs.org/) 24 with npm.

```bash
git clone https://github.com/Anthonysu798/djl-stream
cd djl-stream
./build/web/bundleWeb.sh       # builds web/ and puts the result in static/web
go build -o djl-stream .
./djl-stream
```

The web interface is compiled into the binary. If you skip `bundleWeb.sh` you get whatever bundle is checked in under `static/web`, which can be older than the source. Don't commit the files it generates.

### First steps

1. The first start makes up an admin password and a stream key and prints them once. In a container, read them with `docker logs djl-stream`. To choose the password yourself, start with `-adminpassword "your password"`.
2. Open `http://localhost:8080` for the site and `http://localhost:8080/admin` for the admin, and sign in with that password.
3. In OBS or any other software that streams over RTMP, set the server to `rtmp://localhost:1935/live` and the stream key to the one that was printed. The admin shows it too. This is the site's own channel, at `/main`.
4. Everybody else signs up on the site and finds their stream key in the creator dashboard. **Platform** in the admin has the settings for that.

`./djl-stream -help` lists the options, including `-webserverport`, `-rtmpport` and `-database`.

Windows is not supported directly. [This guide](contrib/djl-stream-for-windows.md) covers running it under WSL2.

## Develop

Run the server and the web dev server side by side:

```bash
go run main.go -adminpassword abc123 -streamkey abc123   # terminal 1, http://localhost:8080
cd web && npm install          # terminal 2
npm run dev                    # http://localhost:3000
```

Work against `http://localhost:3000`. Port 8080 serves the bundle inside the binary, so your changes won't show up there. The web dev server and `./test/ocTestStream.sh` expect the password and the stream key used here.

| Task                         | Command                       |
| ---------------------------- | ----------------------------- |
| Run Go tests                 | `go test ./...`               |
| Lint and format Go           | `make lint`, `make fmt`       |
| Type check the web interface | `cd web && npm run typecheck` |
| Check your web changes       | `cd web && npm run check`     |
| Browse components            | `cd web && npm run storybook` |
| Send a test stream           | `./test/ocTestStream.sh`      |

[DESIGN.md](DESIGN.md) describes the design system and [PRODUCT.md](PRODUCT.md) the thinking behind it. [AGENTS.md](AGENTS.md) describes how the code is laid out and the conventions it follows. [CONTRIBUTING.md](CONTRIBUTING.md) covers sending a change.

## Security

See the [security policy](docs/SECURITY.md).

## License

MIT. See [LICENSE](LICENSE) for the copyright notices. Components and libraries from other projects are credited in [THIRD-PARTY-NOTICES.md](THIRD-PARTY-NOTICES.md) and [THIRD-PARTY-LICENSES.txt](THIRD-PARTY-LICENSES.txt).
