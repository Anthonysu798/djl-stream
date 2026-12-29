# Deploy DJL Stream

From an empty server to an open site with HTTPS, email and backups. You need a server, a domain, and an account for sending email. The files are in [`deploy/`](../deploy), and Docker Compose starts everything with one command.

The commands are for a terminal that is connected with SSH. You can paste a whole block and press Enter. The console that some providers show in the browser often runs only the first line of a block, so paste the lines there one at a time.

- [What runs](#what-runs)
- [1. Get a server](#1-get-a-server)
- [2. Point the domain at it](#2-point-the-domain-at-it)
- [3. Open the ports](#3-open-the-ports)
- [4. Install Docker](#4-install-docker)
- [5. Set up email with Resend](#5-set-up-email-with-resend)
- [6. Fill in the settings and start](#6-fill-in-the-settings-and-start)
- [7. Sign in and close the site for now](#7-sign-in-and-close-the-site-for-now)
- [8. Test everything](#8-test-everything)
- [9. Set up backups](#9-set-up-backups)
- [10. Open the site](#10-open-the-site)
- [Look after the site](#look-after-the-site)
- [Settings from the environment](#settings-from-the-environment)
- [Streaming over TLS](#streaming-over-tls)

## What runs

| Container | What it does                                                               | Ports   |
| --------- | -------------------------------------------------------------------------- | ------- |
| `server`  | DJL Stream: the site, the admin, the video                                 | 1935    |
| `proxy`   | [Caddy](https://caddyserver.com/), which gets and renews the certificate   | 80, 443 |
| `backup`  | Optional. [restic](https://restic.net/), encrypted copies on other storage | none    |
| `rtmps`   | Optional. nginx, which takes [streams over TLS](#streaming-over-tls)       | 1936    |

With `rtmps` there is also `rtmps-certificate`, which gives it the certificate.

There is no database container. DJL Stream keeps everything in a SQLite file in its volume and supports no other database. One server is the design, and a load test with 2000 people watching and chatting on one was fine with it.

## 1. Get a server

Take one with **Ubuntu 24.04 LTS** or newer, 64 bit, from any provider.

- **Processor**: plan one core for each channel that is live at the same time, and one for everything else. [How much the server carries](guide.md#how-much-the-server-carries) has measurements. Cores that you share with other customers can be much slower.
- **Memory**: 4 GB for a few channels, 8 GB for more.
- **Disk**: 40 GB. Live video is deleted again after a short while. Only [recordings](guide.md#recordings) of your own channel need more.
- **Bandwidth**: this runs out first. Each viewer takes as much as the quality they watch: 100 viewers at 3000 kbit/s are 300 Mbit/s, or 135 GB an hour. Check what the provider includes and what more costs. With many viewers, put the video on [storage](guide.md#storage).

Sign in with an SSH key, not a password, and install the updates:

```bash
sudo apt update && sudo apt upgrade
```

If it says that a restart is needed, run `sudo reboot` and sign in again.

## 2. Point the domain at it

At the provider of your domain, make an `A` record for the name of the site, such as `live.example.com`, with the IPv4 address of the server. If the server has an IPv6 address that works, make an `AAAA` record with it too. If it doesn't, leave out the `AAAA` record, or the certificate can fail.

If your DNS is at Cloudflare, set the record to **DNS only**. Its proxy doesn't pass on port 1935, and with it in between every visitor would seem to have an address of Cloudflare.

Check that it arrived, which can take a while:

```bash
dig +short live.example.com
dig +short AAAA live.example.com
```

The first has to answer with the IPv4 address of the server. The second one only answers if you made an `AAAA` record.

## 3. Open the ports

| Port         | For                                                             |
| ------------ | --------------------------------------------------------------- |
| 22 TCP       | You, over SSH. Allow only your own address if it stays the same |
| 80 TCP       | The certificate, and sending visitors on to HTTPS               |
| 443 TCP, UDP | The site. UDP is for HTTP/3                                     |
| 1935 TCP     | Video from creators                                             |
| 1936 TCP     | Only with [streaming over TLS](#streaming-over-tls)             |

Do this in the firewall of your provider if there is one. A firewall on the server itself, such as `ufw`, doesn't apply to the ports that Docker publishes: they are open whatever it says. It is still good for everything else:

```bash
sudo ufw allow OpenSSH
sudo ufw enable
```

Answer `y` when it says that the command may disrupt SSH connections. The first line keeps yours open.

Port 8080 of the server is not published, so nobody gets past the proxy.

## 4. Install Docker

Follow [Docker's instructions for Ubuntu](https://docs.docker.com/engine/install/ubuntu/), with its `apt` repository. The packages that Ubuntu has itself are older. At the time of writing that is:

```bash
sudo apt install -y ca-certificates curl git
sudo install -m 0755 -d /etc/apt/keyrings
sudo curl -fsSL https://download.docker.com/linux/ubuntu/gpg -o /etc/apt/keyrings/docker.asc
sudo chmod a+r /etc/apt/keyrings/docker.asc

sudo tee /etc/apt/sources.list.d/docker.sources <<EOT
Types: deb
URIs: https://download.docker.com/linux/ubuntu
Suites: $(. /etc/os-release && echo "${UBUNTU_CODENAME:-$VERSION_CODENAME}")
Components: stable
Architectures: $(dpkg --print-architecture)
Signed-By: /etc/apt/keyrings/docker.asc
EOT

sudo apt update
sudo apt install -y docker-ce docker-ce-cli containerd.io docker-buildx-plugin docker-compose-plugin
sudo docker run --rm hello-world
```

The last command has to print "Hello from Docker!".

## 5. Set up email with Resend

The server sends codes to confirm an address and to choose a new password, and what you write to everybody. Any provider with SMTP works. This is for [Resend](https://resend.com/).

1. Make an account. The free plan has a limit for each day, 100 emails when this was written, and every sign-up takes at least one. Compare the [limits](https://resend.com/docs/knowledge-base/account-quotas-and-limits) with what you expect.
2. Under **Domains**, add a subdomain that is only for email, such as `mail.example.com`, and choose a region.
3. Copy the DNS records it shows to the provider of your domain, exactly as they are:
   - **SPF** says which servers may send for the domain. It is a `TXT` and an `MX` record at `send.mail`, or a `CNAME` for newer domains.
   - **DKIM** signs the emails. It is a record at `resend._domainkey.mail`.
4. Add **DMARC** yourself, which says what to do with emails that fail both: a `TXT` record at `_dmarc.mail` with `v=DMARC1; p=none; rua=mailto:you@example.com`. After some weeks without problems in the reports, change `none` to `quarantine`.
5. Wait until Resend shows the domain as verified. Usually that takes minutes, at most 72 hours. [This page](https://resend.com/docs/knowledge-base/what-if-my-domain-is-not-verifying) helps if it doesn't.
6. Leave click and open tracking off for the domain. The site promises its visitors no tracking.
7. Under **API Keys**, make a key that can only send, and only for this domain. It is shown once.

An [email to everybody](guide.md#telling-everybody) with an account counts towards the same limits. By default it uses at most 50 emails a day, which leaves half of the free plan for the codes. For a large site you need a paid plan before you have to send one.

Resend then handles the email addresses of your users for you. The [privacy policy](guide.md#legal-pages) says that a company does this, and that people can ask you which one.

## 6. Fill in the settings and start

This needs version 0.7.0 or newer. Older ones have no `deploy` directory.

```bash
sudo git clone https://github.com/Anthonysu798/djl-stream /opt/djl-stream
cd /opt/djl-stream
sudo git tag --sort=-version:refname | head
```

Check out the newest version without a suffix such as `-rc1`. The advice about a "detached HEAD" that git prints is fine.

```bash
sudo git checkout v0.7.0
cd deploy
sudo cp .env.example .env
sudo chmod 600 .env
sudo nano .env
```

The files in `deploy` belong to the version you check out, and `.env.example` names that version. **From here on, all commands with `docker compose` are for the folder `/opt/djl-stream/deploy`.** After you signed in again, go there first with `cd /opt/djl-stream/deploy`.

In the editor, set `DOMAIN`, take out the `#` in front of the email settings, and fill them in. Ctrl+O and Enter save, and Ctrl+X closes the editor.

```ini
DOMAIN=live.example.com
DJL_STREAM_SMTP_HOST=smtp.resend.com
DJL_STREAM_SMTP_PORT=587
DJL_STREAM_SMTP_SECURITY=starttls
DJL_STREAM_SMTP_USERNAME=resend
DJL_STREAM_SMTP_PASSWORD=re_your_api_key
DJL_STREAM_SMTP_FROM='My site <hello@mail.example.com>'
```

Some providers of servers block port 587. Resend also listens on 2587.

Start everything:

```bash
sudo docker compose up -d --wait
sudo docker compose ps
```

`server` and `proxy` have to be `healthy`. Then read the first admin password and save it right away. It is shown once, and it is gone from the log as soon as you change something in `.env` and start again. If you missed it, [set a new one](#if-something-is-wrong).

```bash
sudo docker compose logs server
```

Look for lines with `level=error` there too. They name a setting that is wrong.

The proxy is `healthy` even when it has no certificate yet. It takes up to a minute, and then this has to answer with `200`:

```bash
curl -sS -o /dev/null -w '%{http_code}\n' https://live.example.com
```

If it shows an error instead, see [There is no certificate](#if-something-is-wrong).

## 7. Sign in and close the site for now

Do this right after the start, because a new site lets anybody sign up.

1. Open `https://live.example.com/admin` and sign in as `admin` with that password. If the browser says that the connection is not secure, see [There is no certificate](#if-something-is-wrong).
2. Under **Platform settings**, turn off **Let people sign up** until you are ready.
3. Change the password under **Configure, Server**. The first one is still in the log of the container.
4. Check the server URL under **Configure, General**. It should be the address of your site.

## 8. Test everything

1. **Email**: send yourself a test under **Platform settings**. It should arrive in the inbox and not in the spam folder.
2. **Visitors' addresses**: open the site with a phone on mobile data and with your computer, watch the test stream below on both, and open `/api/admin/viewers` as the admin. The addresses have to differ, and must not begin with `172.30.99`.
3. **An account**: let people sign up for a moment, sign up yourself, and enter the code from the email.
4. **A stream**: copy the key from your dashboard to OBS, with `rtmp://live.example.com/live` as the server, and watch it on another device.
5. **The limit**: start as many streams as you want to allow and watch **Hardware** in the admin. Set **Channels live at once** to what the processor carries below 70 %.

## 9. Set up backups

The server writes a complete copy of its database to `data/backup` every hour and keeps 24 of them. They are on the same disk, so they don't help when the server is gone. The container `backup` sends the latest one and the pictures, emoji and plugins to S3-compatible storage. restic encrypts everything before it leaves the server. Live video, logs and [recordings](guide.md#recordings) are not included.

1. Make a private bucket at another company than the one of your server, and a key that can only read and write this bucket. Leave versioning and object lock off, or have old versions deleted after a day. Otherwise backups are there for longer than you say.
2. Fill in `.env`:

   ```ini
   COMPOSE_PROFILES=backup
   RESTIC_REPOSITORY=s3:https://s3.example.com/my-bucket
   AWS_ACCESS_KEY_ID=your-key
   AWS_SECRET_ACCESS_KEY=your-secret
   AWS_DEFAULT_REGION=us-east-1
   RESTIC_PASSWORD=the-output-of-the-command-below
   ```

   ```bash
   openssl rand -hex 32
   ```

3. **Keep a copy of `.env` in your password manager.** Without `RESTIC_PASSWORD` nobody can read the backups.
4. Start it, wait a moment, and read its log. It opens the storage at once, so a wrong key or address is named there. If "Opening the storage." stays the last line, nothing answers at the address in `RESTIC_REPOSITORY`.

   ```bash
   sudo docker compose up -d
   sleep 10
   sudo docker compose logs backup
   ```

5. The first copy of the database exists an hour after the server started. Until then the log says that the backup failed and that it tries again. After that it says "The backup is complete.", and this lists it:

   ```bash
   sudo docker compose run --rm backup snapshots
   ```

A backup is made every 6 hours and deleted after 30 days. `BACKUP_EVERY` and `BACKUP_KEEP` change that. A deleted account stays in the backups for as long. The [privacy policy](guide.md#legal-pages) says up to about 30 days, so don't keep them for longer without changing it.

If a backup fails, only the log says so. To be told, make a check at a service that expects a regular call, such as [Healthchecks.io](https://healthchecks.io/), and put its address in `BACKUP_PING_URL`.

### Restore on a new server

Try this once before you need it, on another server that you delete afterwards. For the test, leave out the DNS record and the certificate: it is enough to see that the commands work.

1. Go through steps 1 to 4 and 6 of this page, with the `.env` you kept, but don't start anything. If the passwords are in [files](#settings-from-the-environment), you need `compose.override.yaml` and the files in `secrets` too, with the same owner and mode. **While the old server is still running, take `backup` out of `COMPOSE_PROFILES`.** Two servers would mix their backups. Take out `rtmps` as well until the domain points at the new server, because there is no certificate before that.
2. Create the empty volume, fill it, and restore the database from the copy in it:

   ```bash
   sudo docker compose create server &&
     sudo docker compose run --rm restore &&
     sudo docker compose run --rm server -restoreDatabase data/backup/djl-stream-db.bak &&
     sudo docker compose up -d --wait
   ```

   It stops where something fails, so that no empty site starts. In a test without the domain, this has to answer with `versionNumber`:

   ```bash
   sudo docker compose exec server wget -qO- http://127.0.0.1:8080/api/status
   ```

3. Point the domain at the new server, and put back into `COMPOSE_PROFILES` what you took out.

`docker compose run --rm restore restore <snapshot>` takes an older one from the list of `backup snapshots`. A restore only goes into an empty volume, so it never overwrites a site.

To go back to one of the hourly copies on the same server, look at which ones there are. The latest is `djl-stream-db.bak`, and the others have the time in UTC in their names:

```bash
sudo docker compose exec server ls -l data/backup
```

Then stop the server and restore the one you want:

```bash
sudo docker compose stop server
sudo docker compose run --rm server -restoreDatabase data/backup/djl-stream-db.bak &&
  sudo docker compose up -d --wait
```

The passwords of accounts and of the admin are then those of the time of the backup.

The database from before is kept beside the restored one. When everything looks right, delete it, because it also has the data of accounts that are deleted later:

```bash
sudo docker compose exec server sh -c 'rm data/*.before-restore-*'
```

## 10. Open the site

1. Fill in who you are under **Platform settings**, and have a lawyer review the [legal pages](guide.md#legal-pages).
2. Go through [Before you open the site](guide.md#before-you-open-the-site).
3. Set up [monitoring](#monitoring).
4. Turn on **Let people sign up**.

## Look after the site

### Monitoring

- **From outside**: have a service for uptime checks open `https://live.example.com/api/status` every few minutes and look for `versionNumber` in the answer. Several have a free plan. Read whether it may be used for a site that earns money. That also notices a certificate that ran out.
- **Port 1935**: add a check for the TCP port if the service has them.
- **On the server**: the admin shows a full disk, a busy processor and problems with streams on every page and under **Stream health**. `sudo docker compose ps` shows whether the containers are healthy. Docker starts one again when it ends, but not when it is only unhealthy.

Each container keeps at most 30 MB of logs.

### Limits of the containers

`compose.yaml` limits each container, so that a fault or an attack in one doesn't take the others down.

| Setting         | Default | What it is                                                                                                      |
| --------------- | ------- | --------------------------------------------------------------------------------------------------------------- |
| `SERVER_MEMORY` | none    | Memory of the site and of all streams                                                                           |
| `SERVER_PIDS`   | 32768   | Processes and threads there. A live channel with three qualities has about 12 for each processor of the machine |
| `PROXY_MEMORY`  | `1g`    | Memory of Caddy                                                                                                 |
| `BACKUP_MEMORY` | `1g`    | Memory of a backup or a restore. A site with very many files can need more                                      |
| `BACKUP_CACHE`  | `512m`  | What restic keeps of its lists meanwhile. It counts towards `BACKUP_MEMORY`                                     |

Set `SERVER_MEMORY` to the memory of the machine less 1 GB, or less 2 GB from 8 GB on: `3g` with 4 GB, `6g` with 8 GB. A limit that is too low ends streams, which is why there is none by default. Without one, the kernel still ends something in `server` first when the memory runs out, and SSH and the proxy stay. When the server is busy, the proxy gets the processor before the streams, and backups come last.

The default of `SERVER_PIDS` is enough for 48 channels on 48 processors. On a larger machine, set it to 12 times the processors times the channels, and some more. A stream that finds no room breaks off.

On a machine with 2 GB, set `PROXY_MEMORY` and `BACKUP_MEMORY` to `512m`, and `BACKUP_CACHE` to `128m`.

### Upgrade

Read the notes of the [release](https://github.com/Anthonysu798/djl-stream/releases) first. An upgrade ends the streams that are live, and takes a minute.

Get the files of the new version, and set `DJL_STREAM_VERSION` in `.env` to it:

```bash
cd /opt/djl-stream/deploy
sudo git fetch --tags
sudo git checkout v0.8.0            # the version you want
sudo nano .env
```

Download it while the site still runs:

```bash
sudo docker compose pull
```

Then stop the server, copy the database, and start the new version:

```bash
sudo docker compose stop server
sudo docker compose run --rm --entrypoint sh server -c 'mkdir -p data/backup && mkdir data/backup/before-upgrade && cp -p data/*.db* data/backup/before-upgrade/' &&
  sudo docker compose up -d --wait
```

The new version only starts when the copy worked. If it says that `before-upgrade` exists, that is the copy from an earlier upgrade. Delete it as below, and run the block again.

A new version can bring a newer Caddy, restic or nginx. When everything works, delete the copy from before the upgrade, because it also has the data of accounts that are deleted later. The second line deletes the images of the old version, which take about half a gigabyte each time:

```bash
sudo docker compose run --rm --entrypoint rm server -r data/backup/before-upgrade
sudo docker image prune -a
```

Install the updates of Ubuntu as well, with the command of [step 1](#1-get-a-server), about once a month and whenever there is a serious one. A new version of Docker restarts the site, and so does `sudo reboot`. It comes back on its own.

### Roll back

An older version can't be trusted with a database that a newer one has changed, so it gets back the one from before the upgrade. What happened on the site since then is lost.

Get the files of the old version, and set `DJL_STREAM_VERSION` in `.env` to it:

```bash
cd /opt/djl-stream/deploy
sudo git checkout v0.7.0            # the old version
sudo nano .env
```

Then put back the database:

```bash
sudo docker compose stop server
sudo docker compose run --rm --entrypoint sh server -c 'ls data/backup/before-upgrade/*.db && rm -f data/*.db data/*.db-wal data/*.db-shm && cp -p data/backup/before-upgrade/* data/' &&
  sudo docker compose up -d --wait
```

### Move an existing server here

If DJL Stream already runs in Docker, as the container `djl-stream` with the volume `djl-stream-data` from the [README](../README.md#run-it), go through steps 1 to 6 but don't start anything. Then this stops it, copies everything and starts it here:

```bash
cd /opt/djl-stream/deploy
sudo docker stop djl-stream
sudo docker compose run --rm -v djl-stream-data:/old:ro --entrypoint cp server -a /old/. data/ &&
  sudo docker compose up -d --wait
```

The passwords stay the same. What the admin has saved counts more than `.env`, so check the server URL and the mail server there. Tell your creators two things before you do this:

- If the old server could not send email and this one can, whoever never confirmed their address is asked to before they can stream or chat again, also in OBS.
- If the old server had no HTTPS, everybody has to sign in again.

The old volume is not changed. To go back, run `sudo docker compose down` and `sudo docker start djl-stream`. When everything works, delete the old server:

```bash
sudo docker rm djl-stream
sudo docker volume rm djl-stream-data
```

### If something is wrong

**There is no certificate.** The browser says that the connection is not secure or can't be made. This shows the answers of Let's Encrypt, with the address at which it looked for your server:

```bash
sudo docker compose logs proxy | grep -oE 'certificate obtained successfully|"detail":"[^"]*"'
```

Check that

- `DOMAIN` in `.env` is only the name, without `https://`, and written correctly.
- `dig +short live.example.com` and `dig +short AAAA live.example.com` answer with the addresses of this server, and of no other. A wrong `AAAA` record is enough to fail.
- ports 80 and 443 are open in the firewall of your provider.

Then run `sudo docker compose up -d --wait` if you changed `.env`, or `sudo docker compose restart proxy` if not. Caddy also tries again on its own, with longer and longer breaks. Don't try more than a few times an hour: Let's Encrypt stops answering for an hour after [five failures](https://letsencrypt.org/docs/rate-limits/).

**The network can't be created.** Docker says "Address already in use" or "Pool overlaps". Another network uses the same addresses: set `NETWORK_V4` in `.env` to another beginning, such as `172.29.99`. If Docker says that IPv6 is not available, it is turned off in the kernel of the server. Turn it on, even if the server has no IPv6 address.

**You forgot the admin password.** Run this, wait until it says that the web server is listening, press Ctrl+C, and start the site again:

```bash
sudo docker compose stop server
sudo docker compose run --rm server -adminpassword 'a new password'
sudo docker compose up -d
```

The password is now in the history of your terminal, so change it once more in the admin.

**No email arrives.** Send yourself a test under **Platform settings**. It says what the mail server answered: 535 is a wrong password or API key, and "i/o timeout" mostly a blocked port. If it asks for an SMTP server first, a setting in `.env` is wrong, and `sudo docker compose logs server` names it. Then see [Troubleshooting](guide.md#troubleshooting).

**The disk is full.** The site still opens, but nobody can sign in or stream, and after a restart the server doesn't start until there is space. `df -h /` shows how much is left. This shows what Docker uses, and deletes the images that no container needs:

```bash
sudo docker system df
sudo docker image prune -a
```

If that is not enough, get a larger disk or delete [recordings](guide.md#recordings). Never delete volumes: one of them is your site. The server starts again on its own when there is space.

## Settings from the environment

These work with or without Docker. The server reads them when it starts.

| Variable                        | What it is                                                                                                                                   |
| ------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------- |
| `DJL_STREAM_SERVER_URL`         | The address of the site, such as `https://live.example.com`. `compose.yaml` makes it from `DOMAIN`                                           |
| `DJL_STREAM_TRUSTED_PROXIES`    | The [proxies](guide.md#visitors-addresses) in front of the site, whose word counts for the addresses of visitors. `compose.yaml` names Caddy |
| `DJL_STREAM_RTMP_PROXIES`       | The same for streams: these have to send the PROXY protocol. `compose.yaml` names `rtmps`                                                    |
| `DJL_STREAM_SMTP_HOST`          | The mail server. The other mail settings only count with it                                                                                  |
| `DJL_STREAM_SMTP_PORT`          | 587 if you leave it out, or 465 with `tls`                                                                                                   |
| `DJL_STREAM_SMTP_SECURITY`      | `starttls`, `tls` or `none`. If you leave it out, `tls` on port 465 and otherwise `starttls`                                                 |
| `DJL_STREAM_SMTP_USERNAME`      | Together with a password, or neither                                                                                                         |
| `DJL_STREAM_SMTP_PASSWORD`      | The password or API key                                                                                                                      |
| `DJL_STREAM_SMTP_PASSWORD_FILE` | A file that has the password, instead of the variable                                                                                        |
| `DJL_STREAM_SMTP_FROM`          | The sender, such as `My site <hello@mail.example.com>`                                                                                       |

- The two about proxies always count. The others count as long as the admin has not saved something else. The admin shows what is in use, but never the password.
- If you change the mail server in the admin, all mail settings there count, and those of the environment no longer do. Empty the server and the sender in the admin to go back. It is the same with the server URL.
- Saving other settings in the admin doesn't copy these to the database. A new password in the environment is used after a restart.
- If a mail setting is invalid, none of them is used, and the log says which one it is. The values are never in the log. **Without email, new accounts don't have to confirm their address**, so look at the log after you changed something.

Whoever can use Docker on the server can also see the variables of a container. To keep the password out of them, write it to a file that only the user of the server can read:

```bash
sudo mkdir -p secrets
sudo nano secrets/smtp_password
sudo chown 101 secrets/smtp_password
sudo chmod 400 secrets/smtp_password
```

The password and the keys of the [backup](#9-set-up-backups) can be in files too, see below.

Take `DJL_STREAM_SMTP_PASSWORD` out of `.env`, set `DJL_STREAM_SMTP_PASSWORD_FILE=/run/secrets/smtp_password` instead, and save this as `compose.override.yaml` beside `compose.yaml`:

```yaml
services:
  server:
    secrets: [smtp_password]
secrets:
  smtp_password:
    file: ./secrets/smtp_password
```

For the backup, make `secrets/restic_password` and `secrets/aws_secret_access_key` in the same way. In `.env`, set `RESTIC_PASSWORD_FILE=/run/secrets/restic_password` and `AWS_SECRET_ACCESS_KEY_FILE=/run/secrets/aws_secret_access_key` instead of the variables without `_FILE`. `AWS_ACCESS_KEY_ID_FILE` works too. Both containers that use them need them in `compose.override.yaml`:

```yaml
services:
  backup:
    secrets: [restic_password, aws_secret_access_key]
  restore:
    secrets: [restic_password, aws_secret_access_key]
secrets:
  restic_password:
    file: ./secrets/restic_password
  aws_secret_access_key:
    file: ./secrets/aws_secret_access_key
```

Then keep a copy of these files and of `compose.override.yaml` in your password manager as well, not only of `.env`.

## Streaming over TLS

RTMP on port 1935 is not encrypted. Somebody on the way between a creator and the server, for example in the same open Wi-Fi, can read the stream key and stream on the channel with it, until the creator makes a new one in the dashboard. Passwords and everything else on the site go over HTTPS and are not affected.

The container `rtmps` takes streams over TLS on port 1936, with the certificate of the site:

1. Set `COMPOSE_PROFILES=rtmps` in `.env`, or `backup,rtmps` for both. The certificate has to come from Let's Encrypt, as it does unless you change the Caddyfile. With another issuer, set `CERTIFICATE_ISSUER` to the name of its folder, which `sudo docker compose exec proxy ls /data/caddy/certificates` shows.
2. Open port 1936, and run `sudo docker compose up -d`.
3. Set **Stream server address** under **Platform settings** to `rtmps://live.example.com:1936/live`, so that the dashboards show it.

OBS and ffmpeg can stream to it. Port 1935 stays open for software and devices that can't. The container passes the address of the creator on, so the log, [records and blocked addresses](guide.md#moderation) are right for these streams too. One address can have five streams at once there. With IPv6, that is one /64, and a /48 can have 20.

nginx doesn't run as root and only sees this one certificate. The container `rtmps-certificate` copies it from Caddy, and again within about a minute after a renewal.
