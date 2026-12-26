# DJL Stream as a multi-user platform

## Intent

People sign up on DJL Stream itself, get a channel, and stream on it. Visitors land on a home page full of live channels, the way they do on kick.com, instead of one person's page with an IndieAuth "Your domain" dialog. The request asks for: own sign-in and sign-up, multi-user streaming, a chat per channel, followers, bot prevention, levels, settings, a creator dashboard, every widely used language, legal and help pages, a new theme and a logo that is a still pixel mark.

## Goals

- Anyone can register, verify, sign in, recover a password and manage their sessions.
- Every account owns one channel with its own stream key. Many channels are live at once.
- Every channel has its own chat room, rules, moderators and bans.
- Follow channels; earn XP, levels and a daily streak.
- Bots are kept out without a third-party service.
- The whole viewer side is redesigned; the UI is translated and works right to left.

## Not in this version

Payments, subscriptions, gifted currency, direct messages, native apps, clips, federation per channel, several servers behind one site. The interface must not show controls for any of these.

## Approaches

1. **Many channels in one server (picked).** One RTMP listener finds the channel from the stream key, and each live channel gets its own `stream.Service`, transcoder and folder. The code already has the seams (`EngineConfig`, `StreamEngine`), it stays one binary with one database, and channels that are not live cost nothing.
2. **One server process per channel behind a gateway.** Little change to the streaming code, but shared accounts, follows and discovery need a second system, and every idle channel costs a process.
3. **A separate platform backend.** Cleanest slate, but throws away tested chat, transcoding, moderation and recordings, and gives the operator two things to run.

## The built-in channel

The server's own stream (the one configured in `/admin`, with its plugins, federation, recordings and private mode) stays exactly as it is and is shown on the platform as the channel `main`. Its id is the empty string: `messages.channel_id = ''`, playlist `/hls/stream.m3u8`, `/api/status`, `/ws` without a channel. Third-party clients of the public API see no change.

## Data

Migration `00011_platform.sql`. Tables: `accounts`, `account_sessions`, `account_codes`, `account_levels`, `account_xp_days`, `categories`, `channels`, `channel_follows`, `channel_moderators`, `channel_bans`, `broadcasts`, `channel_reports`, and `messages.channel_id`.

An account has one row in `users` (`accounts.user_id`), so chat, moderation and message rendering keep working on `models.User`. A username is unique without regard to case, 3 to 25 characters of `a-z A-Z 0-9 _`, and doubles as the channel's address. Reserved names live in `models/reservedHandles.go`; a test checks that every page and route is in it.

## Backend

| Package | Owns |
| --- | --- |
| `services/accounts` | Sign-up, sign-in, sessions, verification, password reset, profile |
| `services/botguard` | Proof-of-work challenges and throttles |
| `services/mailer` | SMTP |
| `services/channels` | Channel settings, categories, follows, directory, moderators, bans, reports |
| `services/broadcasts` | Live channels: one `stream.Service` per live channel, viewers, broadcast history |
| `services/levels` | XP, levels, streaks |
| `services/chat` | Rooms: every client, message and moderation action belongs to a channel |

They meet through the interfaces in `models/platform.go`. `main.go` is still the only place that constructs them.

### Sessions

Cookie `djl_stream_account`, over HTTPS `__Host-djl_stream_account`: HttpOnly, SameSite=Lax, Secure over HTTPS. (`djl_stream_session` belongs to the sign-in of plugins.) The database keeps only a SHA-256 of the token. 30 days, extended on use. A new token on every sign-in and after a password change, which also ends the other sessions. Requests that change something need a same-origin `Origin`, or the header `X-DJL-Stream-CSRF-Protection: 1` when there is none.

### Bot prevention

1. **Proof of work** on sign-up and password reset, and on sign-in after 3 wrong passwords for that address or account. A browser that was signed in to the account before (cookie `djl_stream_device`) needs none, so that strangers can't lock anybody out. The server signs a challenge, the browser searches for the number in a worker, and each solution works once. No outside service.
2. A honeypot field and a minimum time between challenge and submit.
3. Throttles per address (IPv6 by /64) and per account.
4. Disposable email domains are refused; email must be verified before chatting or streaming, when the server can send mail.
5. Only accounts can chat in a channel. Guests read. Each channel picks a protection level (off, low, medium, high) that limits message rate, repeats, links and capitals, plus slow mode, followers-only, minimum account age, minimum level and blocked words.
6. The viewer count counts a guest's address at most 4 times (IPv6 by /64, and 16 per /48), and a signed-in viewer once.

### Levels

XP: 10 per 5 minutes watched (at most 240 a day), 5 per minute in which you chat (at most 100 a day), 10 per new follow (at most 5 a day), 20 per 10 minutes streamed (at most 240 a day), daily reward 50 plus 10 per streak day up to 7. Level `n` starts at `50 * n * (n - 1)` XP; highest level 100. The level shows in chat. Days are UTC. All limits are checked on the server.

### Streaming

RTMP address `rtmp://<host>:<port>/live`, key `djl_<32 random characters>`. Every stream writes its video to a folder of its own, `data/channels/<channelID>.<random>/`, served at `/hls/channels/<channelID>/stream.m3u8`; pictures at `/media/...`. Keys never appear in paths or logs. A server setting limits how many channels can be live at once (default 10); the creator sees when that is why a stream was refused.

## Web

Static export stays. New pages: `/`, `/browse`, `/category/<slug>`, `/search`, `/following`, `/<username>`, `/signup`, `/signin`, `/verify`, `/forgot`, `/reset`, `/settings/*`, `/dashboard/*`, `/level`, `/help/*`, `/legal/*`. The Go server answers `/<username>` with the exported `channel` page and `/category/<slug>` with `category`.

**Shell.** Top bar 56px: logo, Browse, Following; search in the middle; Go live, language and account on the right. Rail 240px that folds to 56px: Following, Recommended. Below 1200px the rail is folded, below 768px it is gone and a bottom bar takes over.

**Look.** The existing world stays: warm near-black, one lamp on, ember only for live. New is one brand color, lamp yellow (`--ui-brand`), for the logo, levels, progress and the current choice. Viewers get a light theme too. Logical CSS properties only, so right-to-left languages mirror.

**Logo.** `DJL` in square pixels as still SVG. No animation.

**Languages.** English is bundled, the others load on demand. The choice is saved on the device and in the account. Machine-written translations; legal text is binding in English and says so.

References: Twitch, YouTube, Spotify, Luma, Railway, Airtable, Miro and Coinbase through Mobbin; component structure through 21st.dev. Structure and behaviour only.

## Done means

Go and web tests, linters, typecheck, knip and the production build pass. In a real browser against a real server: sign up, solve the challenge, verify, get a key, stream two channels at once with ffmpeg, watch, chat between two people, follow, moderate, level up, switch language including a right-to-left one, and sign out, on desktop and phone sizes.
