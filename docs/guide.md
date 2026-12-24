# DJL Stream guide

How to set up a DJL Stream server, go live and make it your own. Settings mentioned here are in the admin, at `/admin` on your server.

- [Quick start](#quick-start)
- [Going live](#going-live)
- [Video](#video)
- [Recordings](#recordings)
- [Your page](#your-page)
- [Private stream](#private-stream)
- [Chat](#chat)
- [Custom emoji](#custom-emoji)
- [Notifications](#notifications)
- [Fediverse](#fediverse)
- [Viewers](#viewers)
- [Embedding your stream](#embedding-your-stream)
- [HTTPS](#https)
- [Storage](#storage)
- [Plugins](#plugins)
- [Integrations](#integrations)
- [Backups and upgrades](#backups-and-upgrades)
- [Troubleshooting](#troubleshooting)

## Quick start

1. Install and start the server as described in the [README](../README.md#run-it).
2. The first start makes up an admin password and a stream key and prints them once, so save them. In a container they are in the output of `docker logs djl-stream`.
3. Open `http://localhost:8080/admin` and sign in with that password. You can change it under **Configure, Server**, on the **General** tab, and the stream key on the **Stream keys** tab.
4. Under **Configure, General**, set the server's name, logo and page content.
5. [Go live](#going-live).

The server listens on two ports:

| Port | Used for                                     | Change it with   |
| ---- | -------------------------------------------- | ---------------- |
| 8080 | The public page, the admin and the video     | `-webserverport` |
| 1935 | Video coming in from your broadcast software | `-rtmpport`      |

The server remembers a port you set this way, so you only need the option once.

Two more options set the password and the key:

| Option           | What it does                                                                      |
| ---------------- | --------------------------------------------------------------------------------- |
| `-adminpassword` | Sets the admin password. The server remembers it.                                 |
| `-streamkey`     | Accepts only this stream key until the server stops, in place of the admin's list |

Older versions started every server with the password and the stream key `abc123`. An upgrade does not change them, but the server logs a warning at every start for as long as one of them is in use. Replace them before the server can be reached from the internet.

## Going live

Any software that can stream to a custom RTMP server works. In OBS:

1. Open **Settings, Stream** and choose **Custom** as the service.
2. Set the server to `rtmp://your-server:1935/live`.
3. Set the stream key to one of the keys in the admin.
4. Start streaming. The public page switches to the live video after a few seconds.

Use H.264 video and AAC audio, constant bitrate, and a keyframe interval of 2 seconds. A broadcast without audio works too: viewers get a silent track. Give each person or device that broadcasts its own stream key, so you can remove one without changing the others.

### Ending the stream

Stop streaming in your software, and viewers see the end at once.

**End stream** on the admin's home page and in its top bar does the same when you can't get to that software. The software isn't told, because it would take a closed connection for a fault and connect again by itself. It goes on sending, but the server throws that away: nobody sees it and it is not recorded. Stop it there as well when you can.

To go live again, stop and start the stream in your software, or choose **Go live again** in the admin. If the software crashed or lost its network in the meantime, its stream key also works again once nothing has used it for two minutes. Restarting the server lifts the block as well, so stop the software before you do that.

Ending the stream does not lock anyone out. If somebody else is streaming with one of your keys, remove the key under **Configure, Server** first, then end the stream.

Other software can end the stream with a `POST` to `/api/integrations/stream/end` and an [access token](#integrations) that has admin access.

### When the connection drops

If the connection to your software is lost, the stream waits 20 seconds for it to return. Viewers see the rest of the video they already have, then a note that it is reconnecting, and go on watching when you are back. Chat, webhooks and followers hear nothing of it, and the time on air and the viewer count go on.

The software has to reconnect by itself, which OBS does unless you turned that off, and use the same stream key. Broadcasting with another key starts a new stream. Changes to the video settings also wait for the next stream.

Change the time under **Configure, Video**, from 0 to 60 seconds. With 0 the stream ends as soon as the connection drops. A connection that is lost again within ten seconds doesn't start the time again, so one that keeps coming and going ends the stream. A change also applies while the stream is waiting.

## Video

Every quality you offer is encoded separately while you are live, so each one costs processing power.

- **Start with one output** in the middle, such as 720p at 2500 kbps, and add more once you know the server can keep up.
- **Hardware use** trades processing for picture quality. Lower it if the server is struggling.
- **Frame rate**: 30 frames per second is enough for most content. 60 roughly doubles the work.
- **Video passthrough** sends your broadcast on untouched. It costs almost nothing, but viewers get whatever your software sends, and some of them may not be able to play it. Keep your broadcast to H.264 and a bitrate that viewers can receive.
- **Latency** sets how far viewers are behind you. A higher level survives poor connections; a lower one suits conversation.
- **Codecs**: x264 runs on any processor. Hardware codecs (NVENC, VA-API, QuickSync, VideoToolbox, V4L2, OMX) are listed when your ffmpeg supports them, and need the matching hardware and drivers. Test a private stream after switching.

## Recordings

The server can keep your streams as video files. Turn on **Record streams** under **Recordings** in the admin. It is off until you do, and also works for a stream that is already live: the recording then starts right away.

A recording is the video as your software sends it, in full quality and whatever outputs you offer to viewers. Nothing is encoded again, so it takes almost no processing, but it takes space: a stream with 6000 kbps needs about 2.7 GB an hour. The files are ordinary MP4s that players and editors open.

Only the admin can list, download and delete recordings. Viewers don't see them, and there are no replays on your page.

### When something goes wrong

- **A lost connection** doesn't split a recording. The time without video is left out. If you come back with another resolution or other sound settings, the recording goes on in a second file, marked as a part of the same stream.
- **If the clock of your software jumps** during a stream, the recording also goes on in a new file, so that picture and sound stay together. A few seconds between the two can be missing. If that happens more than ten times within an hour, the server stops recording, says so in the admin, and starts again once an hour has passed without it.
- **Less than a second** is not kept as a recording.
- **If the server stops without warning**, the recording is repaired at the next start and at most a few seconds at its end are missing. A power cut can cost about half a minute. A file that can't be repaired is listed as unfinished.
- **A stream of more than ten hours or so** goes on in a second file.
- **If the disk fills up**, recording stops while some space is left: 5 % of the disk, but at least 500 MB and at most 2 GB. The stream goes on, the admin says so, and recording starts again in a new file once you have made room.
- **If the disk is too slow**, a piece of the recording is missing, and the admin says that too. The stream doesn't wait for the disk.

### Making room

With **Space for recordings** the server makes room when a recording starts: if the earlier ones together take more than that many gigabytes, it deletes the oldest until the rest fits. Three things to know:

- What is being recorded comes on top, so leave room for a long show as well.
- The last stream before it always stays. If that one is larger than the limit by itself, nothing is deleted, because it would not help.
- The oldest is the one that was made first, even if the server's clock was wrong at the time. Files that you put into the directory yourself are neither counted nor deleted.

With 0, which is the default, the server never deletes anything.

### Where the files are

The files are in `data/recordings`, named after the date and time on the server's clock. You can copy or delete them there as well, but leave the one that is being written alone. To keep them on another disk, stop the server, move the directory there and put a symbolic link with its name in its place. In Docker, mount a volume at `/app/data/recordings`.

## Your page

**Configure, General** holds the name, logo, summary, tags, social links and the content below the video. The content is written in Markdown and may contain HTML.

The **Appearance** tab on the same page changes colors and the roundness of corners. For anything beyond that there are two fields:

- **Custom CSS**, on the **Appearance** tab, is loaded after the page's own styles. Prefer overriding the `--theme-*` variables, which stay stable, over the names of individual classes.
- **Custom JavaScript**, on the **Custom scripting** tab, runs on the public page for every visitor. Only paste code you trust.

## Private stream

A family, a class or a rehearsal can watch with one shared password. Turn on **Private stream** under **Configure, General** and choose a password of at least 8 characters. Visitors then get a page with your name and logo that asks for it. The right password opens everything, and the browser is remembered for 30 days.

Whoever is watching when you turn it on is asked for the password within seconds. A new password, or turning the setting off and on again, signs everybody out, ends their chat and voids the guest link. The server keeps only a hash of the password and cannot show it to you again. You get in with your admin sign-in.

### Guest link

A guest link opens the stream without the password. The secret is the part after the `#`, which browsers never send in an address, so it does not end up in the logs of a server or a proxy, or with other websites. Everyone who gets the link can watch, also when it is passed on. **Replace** or **Remove** voids it, signs out the people who used it and ends the browser notifications they asked for. People who entered the password stay.

### Watching in VLC and other players

Open `https://your-server/hls/stream.m3u8`. The player asks for a name and a password: any name will do. Many players also take both as part of the address, `https://viewer:password@your-server/hls/stream.m3u8`, but may keep that address in their history. A television or speaker that a phone or browser hands the video to does not get the password, so casting may not work.

### On another website

An [embedded](#embedding-your-stream) player or chat asks for the password in its frame. It is remembered if your server uses [HTTPS](#https) and the visitor's browser allows it. Otherwise the frame offers to open the stream in a tab of its own.

### What is open without the password

Only this answers:

| What                                                 | Why                                                                                                      |
| ---------------------------------------------------- | -------------------------------------------------------------------------------------------------------- |
| The password page and `/api/access`                  | They tell your server's name, and whether you are live only if you turn on **Show whether you are live** |
| Your logo and icon                                   | The password page and previews of a link show them                                                       |
| The scripts, styles, fonts and images of the web app | They are the same on every server                                                                        |
| `robots.txt`                                         | Search engines need it to find out that they may not list anything                                       |
| The key of your Fediverse account                    | Other servers check with it that the message about you leaving their lists comes from you                |
| The admin and its API                                | They ask for the admin password                                                                          |
| `/api/integrations`                                  | It asks for an access token that you made                                                                |

Everything else is closed: the page and its embeds, video, thumbnails and previews, chat and its history, the stream's status and details, custom emoji, the pages of plugins and files in `data/public`. A server with a login plugin asks for the password first and then for the plugin's sign-in.

### Messages your server sends

This is what happens to the messages that your server sends by itself:

- **Fediverse and directory.** They are paused. There are no posts, pictures or status updates, and other servers can neither find nor follow yours. Followers are kept. Visitors cannot sign in to chat with a Fediverse account meanwhile, and you cannot sign in to other websites with your server's address. What was posted before stays where it is.
- **Browser notifications** reach only people who turned them on since the password was last set. The others may not have it.
- **Discord and webhooks** still get their messages, because you chose who receives them. The one to Discord has the title of your stream. Turn it off under **Configure, Notifications** if that channel should not know.

### Things to know

- **Storage.** With [external storage](#storage), the video is not protected. It comes from your provider, where anyone who knows its address can watch. The admin warns you when both are on. A separate address for video or chat under **Configure, Server** does not get the visitor's sign-in, so those may not work.
- **HTTPS.** Without it, others on the way can read the password and the video. Use plain HTTP only on a network you trust.
- **Caches.** Private answers are marked so that a content delivery network does not keep them. If you use one, clear its cache when you make a public stream private.
- **Wrong passwords.** After 50 of them within ten minutes, an address has to wait. Right ones don't count. If your server can't tell visitors apart, 300 wrong passwords from all of them together have the same effect, and somebody's guesses can keep new visitors out for a while. Browsers that are signed in are not affected, and neither are players that keep cookies, as most do. That limit applies on your own network, behind a proxy that hides the visitors, and when the server is reached from a loopback or private address that you have not named. If you have a proxy there, [name its address](#visitors-addresses), such as `127.0.0.1` for one on the same machine. Then only the limit for each address counts.
- **Recording.** Anyone who may watch can record the stream or pass on the password.

## Chat

Visitors get a name when they first open chat and can change it. Under **Configure, Chat settings** you can turn chat off, require people to sign in, limit it to established visitors, filter spam and slurs, block words and names, and suggest names.

Moderators are regular chat users you have given that role under **Users**. On the public page they can hide messages, time people out, and block them.

### Timeouts

A timeout keeps someone from writing for 1, 10 or 60 minutes. They can still read the chat, see how long it takes, and write again by themselves when it is over. Set one from the menu beside a message, from someone's details, or under **Users** in the admin. The same places end it early or replace it with another length.

A timeout belongs to the person's chat name: it holds in every tab, after a reconnect and after you restart the server, and they can't change their name until it is over. Someone who clears their browser's data gets a new name and can write again, so use a ban for people who keep coming back.

Moderators can time out visitors. Only you can time out a moderator, and bots can't be timed out.

### Blocked words

Under **Configure, Chat settings, Blocked words** you list what visitors can't write. A message with one of the words isn't sent, and its sender is told so without naming the word. The list doesn't apply to you, your moderators, plugins and integrations. Nobody but you can see it.

- **Whole words** count, in upper or lower case. `ass` doesn't block "class".
- **`*`** stands for any letters or none: `stream*` also covers "streaming", and `*stream*` also covers "livestreams". An entry can be several words.
- **Disguises** are recognized as long as they can't be another word: "sh1t", "$hit", "s.h.i.t", "s - h - i - t", "shiiiit" and letters from other alphabets that look the same. Accented letters are different letters, so list both spellings if you need them.
- **Japanese, Chinese, Thai** and other languages without spaces have no whole words to go by, so an entry counts wherever it appears. Choose longer entries if a short one is part of harmless words. In Korean, add `*` to include endings.

The list holds up to 500 entries of up to 50 characters. A name with one of the words is refused too, and its owner is told so. Names that people already have stay. **Forbidden usernames** on the same page is stricter: it also refuses names that only contain a word, and it holds for moderators as well.

## Custom emoji

Upload single PNG, JPEG or GIF images in **Emojis**. To add a whole set, copy the files into `data/emoji` on the server, one folder per set. SVG files work this way too. The folder's name becomes the name of the set.

## Notifications

People can be told when you go live in three ways, all set up under **Configure, Notifications**:

- **Browser notifications.** Visitors turn them on from your page. This needs [HTTPS](#https) and a server URL in **Configure, General**. On an iPhone or iPad the visitor has to add your page to the home screen first.
- **Discord.** Create a webhook in the settings of a Discord channel and paste its address.
- **Fediverse.** Followers get a post. See [Fediverse](#fediverse).

To stop browser notifications, a visitor opens the site's permissions in their browser and turns them off.

## Fediverse

The Fediverse is a network of independent servers that can follow each other, with Mastodon as the best known. When you turn it on, people can follow your stream from their existing account and hear when you go live.

Turn it on under **Configure, Social features**. You need [HTTPS](#https) on the standard port 443 and a server URL. Choose the username and the URL carefully: other servers remember them, and followers are lost if either changes. In private mode you approve each follower.

Visitors can then sign in to chat with a code that your server sends to their Fediverse account. An account usually gets at most one code every ten minutes, and fewer when nobody uses them.

[FEDERATION.md](../FEDERATION.md) describes the protocol for developers.

## Viewers

**Viewers** in the admin shows how many people are watching now and over time, and what is known about each one. To see countries, download the free GeoLite2 City database from [MaxMind](https://dev.maxmind.com/geoip/geolite2-free-geolocation-data), save it as `data/GeoLite2-City.mmdb` and restart the server.

Players such as VLC can open `https://your-server/hls/stream.m3u8` directly. For a [private stream](#private-stream) they need the password.

## Embedding your stream

Put the player or the chat on another website with an iframe:

```html
<iframe src="https://your-server/embed/video" width="720" height="405" allowfullscreen></iframe>
<iframe src="https://your-server/embed/chat/readwrite" width="360" height="600"></iframe>
```

`/embed/chat/readonly` shows the messages without a way to write, which suits an overlay in your broadcast.

## HTTPS

DJL Stream serves plain HTTP. Put a web server that handles certificates in front of it. With [Caddy](https://caddyserver.com/) this is the whole configuration:

```
stream.example.com {
	reverse_proxy localhost:8080
}
```

With another proxy, make sure that WebSocket connections to `/ws` are passed on, the original `Host` header is kept, and `X-Forwarded-For` is set so that viewers don't all share one address. nginx needs these lines:

```
proxy_set_header Host $host;
proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
proxy_set_header X-Forwarded-Proto $scheme;
```

Port 1935 is not HTTP and has to be reachable directly.

Then set the server URL in **Configure, General** to the `https://` address.

### Visitors' addresses

Bans, the viewer list and the limits on sign-ins go by a visitor's address. Behind a proxy, the server takes it from `X-Forwarded-For`, but only from a proxy it trusts, because a visitor can send that header too. What to set in `DJL_STREAM_TRUSTED_PROXIES` when you start the server depends on how visitors reach it:

| Visitors reach the server through                          | Value                                                             |
| ---------------------------------------------------------- | ----------------------------------------------------------------- |
| Caddy or nginx on the same machine or in another container | Nothing, or its address, see below                                |
| Cloudflare, with or without your own proxy behind it       | `cloudflare`                                                      |
| Another proxy with a public address                        | Its addresses or ranges, such as `203.0.113.10, 2001:db8:10::/48` |
| No proxy at all                                            | `none`                                                            |

For example:

```bash
DJL_STREAM_TRUSTED_PROXIES="cloudflare" ./djl-stream
```

Loopback and private addresses are trusted without being named. For a [private stream](#private-stream), name the proxy there as well, such as `127.0.0.1` or `172.18.0.5`. The server then knows that the forwarded addresses are real and limits wrong passwords for each visitor alone.

Set `none` in particular when the server runs in Docker, another container system or Kubernetes with its port open to visitors. Their connections can then seem to come from a private address, and a visitor could make up any other. If you do have a proxy in another container, you can name its address, such as `172.18.0.5`. As soon as you name a private address, other private addresses are no longer trusted.

If a proxy is missing from the list, everyone behind it appears to have its address, and banning one of them bans them all. The server logs a warning when it gets a forwarded address from a proxy it doesn't trust, or when a request seems to have come through Cloudflare or a similar network that you have not named. Not every setup can be recognized, so check once while several people are watching: open `/api/admin/viewers` as the admin and see that the addresses differ.

## Storage

Live video is served by the server itself. With many viewers, bandwidth usually runs out first. You can then keep the video on S3-compatible storage, set up on the **Storage** tab under **Configure, Server**.

Create a bucket whose files can be read publicly, allow your page's address in its CORS rules, and enter the endpoint, region, bucket and keys. A wrong setting can stop playback, so test it before a show. This is for live playback only: [recordings](#recordings) stay on the server's own disk. It also doesn't go with a [private stream](#private-stream): the files in the bucket are open to everyone who knows their address.

## Plugins

Plugins add features such as chat bots, overlays and login pages. Install them from **Plugins** in the admin, or upload a `.ocpkg` file. Each plugin lists the permissions it needs, and nothing runs until you approve them.

The pages that a plugin adds belong to your server. When you open one while signed in to the admin, it can do what you can do, so only install plugins you trust. Files that a plugin uploads, and anything else in `data/public`, open as a separate website and can't.

Plugins can only reach public addresses on the internet. If one needs a device or a service on your own network, name it when you start the server, separated by commas:

```bash
DJL_STREAM_PLUGIN_PRIVATE_HOSTS="homeassistant.local, 192.168.1.20" ./djl-stream
```

If the server has to use a proxy to get to the internet, set `HTTP_PROXY` and `HTTPS_PROXY`, and plugins go through it. The server still looks up the address of each host first and keeps plugins away from private ones. If it can't look up public names by itself, name the hosts that your plugins need in the same option.

The catalog and the plugin format come from the wider ecosystem of compatible servers. Set `DJL_STREAM_PLUGIN_REGISTRY` to use a different catalog.

## Integrations

- **External actions** add buttons to your page that open a link or a page inside a window.
- **Webhooks** send a request to your address when something happens, such as a chat message or the start of a stream. The `djl-stream-signature` header lets you check that a request came from your server. Answer with a status from 200 to 299: anything else, or no answer within 30 seconds, is logged as a failure. Each address gets its events one at a time and in order. If one stops answering, up to 1000 of its requests wait and further ones are dropped, which is also logged. Your other addresses aren't affected.
- **Access tokens** let other software use the API under `/api/integrations`, for example to send chat messages. A token has only the permissions you choose.

[openapi.yaml](../openapi.yaml) describes the API.

## Backups and upgrades

Everything about your server is in the `data` directory. Stop the server and copy the directory to back it up. That includes your [recordings](#recordings), which can be large. Leave out `data/recordings` if you keep them elsewhere. The server also writes a copy of the database, without recordings, to `data/backup` every hour and keeps the most recent older copies beside it. To restore one, stop the server and run:

```bash
./djl-stream -restoreDatabase data/backup/djl-stream-db.bak
```

Run it as the user that runs the server. The backup is checked first, and if it is damaged or incomplete your database stays as it was. Otherwise the database you had is kept beside the restored one, with `before-restore` and the time in its name. Delete it once everything looks right.

A backup also brings back the passwords of its time, and whether your stream was [private](#private-stream). If you changed them since, change them again.

To upgrade, stop the server, replace the `djl-stream` program and start it again. The database is updated on its own.

The database is `data/djl-stream.db`. A server that was set up before the project had this name keeps using the database file it already has.

## Troubleshooting

The admin shows what is wrong right now at the top of every page, with what to do about it, and lists everything on **Stream health**: a broadcast that was refused, little space on the disk that holds the `data` directory, a [recording](#recordings) that stopped or has a gap, a busy processor or full memory while you are live, and many viewers with playback errors. Each one goes away when it is resolved. A refused broadcast is shown until one goes live, or for ten minutes.

A wrong stream key is only mentioned on **Stream health** and, while you are off air, on the home page. Programs that scan the internet try keys at every open port 1935, so an address you don't know is nothing to worry about.

**The server doesn't start.** Read the output, or `data/logs/djl-stream.log`. Usually another program is using port 8080 or 1935.

**The broadcast software can't connect.** Check the address (`rtmp://`, port 1935, ending in `/live`), the stream key, and that port 1935 is open in the firewall. The server also refuses a broadcast when ffmpeg is missing, the [storage](#storage) settings are incomplete, or there is no H.264 video in it. The admin says which. Install ffmpeg, or set its path under **Configure, Server**, and start the broadcast again. The server doesn't need a restart.

**The video buffers.** If every viewer is affected, the server is short on processing power or bandwidth: lower the hardware use, remove an output, or use [storage](#storage). If only some are, offer a lower quality.

**The page says offline while you are streaming.** If the admin says that your software is still sending, the stream was [ended on the server](#ending-the-stream). Otherwise look at **Logs** in the admin. An error from ffmpeg often means that the chosen codec isn't supported by the hardware.

**Viewers can't see the video over HTTPS.** The page and the video have to use the same protocol. Check the server URL and the address of your storage.

**You forgot the admin password, or missed the first one.** Start the server once with `-adminpassword "a new password"`. The stream key is in the admin under **Configure, Server**.

The **Help** page in the admin has a summary of your settings, without passwords or keys, that you can copy when you ask someone for help.
