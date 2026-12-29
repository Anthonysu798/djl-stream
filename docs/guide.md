# DJL Stream guide

How to set up a DJL Stream server, open it to other people, go live and make it your own. Settings mentioned here are in the admin, at `/admin` on your server.

- [Quick start](#quick-start)
- [Running a platform](#running-a-platform)
- [Going live](#going-live)
- [Video](#video)
- [Recordings](#recordings)
- [Your channel](#your-channel)
- [Private stream](#private-stream)
- [Chat](#chat)
- [Custom emoji](#custom-emoji)
- [Notifications](#notifications)
- [Fediverse](#fediverse)
- [Viewers](#viewers)
- [Embedding a stream](#embedding-a-stream)
- [HTTPS](#https)
- [Storage](#storage)
- [Plugins](#plugins)
- [Integrations](#integrations)
- [Backups and upgrades](#backups-and-upgrades)
- [Troubleshooting](#troubleshooting)

## Quick start

1. Install and start the server as described in the [README](../README.md#run-it).
2. The first start makes up an admin password and a stream key and prints them once, so save them. In a container they are in the output of `docker logs djl-stream`.
3. Open `http://localhost:8080/admin` and sign in with that password. You can change it under **Configure, Server**, on the **General** tab, to one with at least 8 characters, and the stream key on the **Stream keys** tab.
4. Under **Configure, General**, set the server's name, logo and page content.
5. [Go live](#going-live) on the site's own channel, which is at `/main`.
6. If other people are to have channels, read [Running a platform](#running-a-platform).

The server listens on two ports:

| Port | Used for                                     | Change it with   |
| ---- | -------------------------------------------- | ---------------- |
| 8080 | The site, the admin and the video            | `-webserverport` |
| 1935 | Video coming in from your broadcast software | `-rtmpport`      |

The server remembers a port you set this way, so you only need the option once.

Two more options set the password and the key:

| Option           | What it does                                                                      |
| ---------------- | --------------------------------------------------------------------------------- |
| `-adminpassword` | Sets the admin password. The server remembers it.                                 |
| `-streamkey`     | Accepts only this stream key until the server stops, in place of the admin's list |

Older versions started every server with the password and the stream key `abc123`. An upgrade does not change them, but the server logs a warning at every start for as long as one of them is in use. Replace them before the server can be reached from the internet.

## Running a platform

Everybody who signs up on your site gets a channel at `/<username>`, with a stream key, a chat, followers and a dashboard of their own. The start page shows what is live. The rest of this guide is mostly about the channel of the site itself, `/main`, which is the one you set up in the admin.

The settings are under **Platform** in the admin:

| Page                  | What it is for                                                                                               |
| --------------------- | ------------------------------------------------------------------------------------------------------------ |
| **Accounts**          | Find people, suspend an account and restore it, or delete it                                                 |
| **Reports**           | What people reported about channels and messages in chats                                                    |
| **Categories**        | What a stream can be about                                                                                   |
| **Announcements**     | Tell everybody something, with a notice on the site or by email                                              |
| **Platform settings** | Who can sign up, how many channels can be live, the address creators stream to, email, and who runs the site |

If nobody else is to have a channel, turn off **Let people sign up**.

[Deploy DJL Stream](deploy.md) goes from an empty server to an open site step by step, with HTTPS, email and backups.

### Before you open the site

1. Set up [HTTPS](#https) and the server URL. Without it, passwords can be read on the way.
2. Say how visitors reach the server with [`DJL_STREAM_TRUSTED_PROXIES`](#visitors-addresses). Sign-ups, wrong passwords and viewers are limited and counted for each address. If all visitors seem to have the same one, they share limits that are meant for one person, such as five sign-ups an hour. As long as visitors could make up an address, all of them together have a limit too: 100 sign-ups an hour, 5000 guests in the chats, and after 200 wrong passwords in 15 minutes every sign-in from a new browser takes a moment longer. A script that makes up addresses also gets around the limits for one address, for example on how many viewers it counts as. Naming your proxy ends both.
3. Set up [email](#email).
4. Fill in who you are under **Platform settings** and have the [legal pages](#legal-pages) reviewed.
5. Decide [how many channels](#how-much-the-server-carries) can be live at once, and test it.
6. Sign up on the site yourself, to have an account beside the admin.

### Email

Enter an SMTP server under **Platform settings**, with the address your emails come from, and send yourself a test. Any provider for transactional email works, and so does the mailbox of your domain if the few emails are allowed there. Encryption is STARTTLS on port 587 for most, or TLS on port 465.

You can also give the server these settings when you start it, as `DJL_STREAM_SMTP_HOST`, `DJL_STREAM_SMTP_FROM` and so on, see [Settings from the environment](deploy.md#settings-from-the-environment).

The server sends codes: to confirm an email address, to change it, and to choose a new password. When somebody changes a confirmed address, the old one gets a note about it. You get one yourself when there is an urgent report or a new [copyright notice](#copyright-notices). When you forward a notice, or say why you don't, the owner of the channel and the sender get one. Beyond that it only sends what you write to everybody under **Announcements**.

Codes and notes about an account are in French if the account uses the site in French, and in English with any other language. The account gets its language at the sign-up, and another one when somebody chooses it while they are signed in. In the few cases where the server doesn't know it, for example when a program made the account, the email has both, French first. The emails about a copyright notice always have both, because the law of Quebec asks for French and nobody knows what the sender reads. The owner of the channel gets their own language first. The notice itself stays as it was sent. The test and the emails to you as the operator are in English.

With email, people have to confirm their address before they can chat, stream or follow somebody. Without it nobody has to, which makes it easier for bots, and nobody can get back into an account with a forgotten password. If you add email later, accounts that did not confirm yet are asked to.

Who signs up while a mail server is set has 30 days to confirm the address. Another address starts them again, and so does a later code that can't be sent, until there were 90 days with a code altogether. The time starts when the mail server takes the first email with a code, and the page that asks for the code says until when. As long as it refuses the emails or can't be reached, nobody is deleted for that. An address that the mail server always refuses keeps its account too, so look at the log for emails that can't be sent. When the time is over, the account is deleted and its username is free again. It stays if somebody streamed with it or moderates a channel, if it is suspended, or if there are reports, a record or a copyright notice. Accounts from before you installed a version that does this stay, and so do all others if the server can't send email in the meantime. Guests of the chat of `/main` are deleted 90 days after they were last there, unless you made them a moderator or blocked them. This happens once a day, the first time some minutes after the start, and the log says how many there were. Only the time in which the server is on counts. So nobody is deleted because it was off, you restored an older backup, or its clock was wrong. The server has to be on for 10 minutes at a time to clean up, and the log says when it could not for a week.

### How much the server carries

Every live channel is converted into every quality that you set under **Configure, Video**, and takes about as much processing power, disk and bandwidth as your own stream. **Channels live at once** is the limit. At first it is one for each processor core, and 10 at most. Your own channel is not counted. Whoever starts after that sees in the dashboard that the site is full.

Start lower than you think: put a few test streams on it, watch **Hardware** in the admin, and raise the limit while the processor stays under 70 %. One quality is enough for a small server. With [video passthrough](#video) nothing is converted at all, but viewers then depend on what each creator sends.

As a guide, this is what a test on four cores of an Apple M1 Max took, with the quality a new server has. The cores of a rented server are often slower.

| What                                                    | Processor cores |
| ------------------------------------------------------- | --------------- |
| A channel that sends 720p with 30 frames a second       | 0.5             |
| A channel that sends 1080p with 60 frames a second      | 0.8             |
| A channel of 1080p with 60 frames and video passthrough | 0.05            |
| 2000 people who watch and have the chat open            | 0.5             |

For many viewers, bandwidth counts most: a stream of 3000 kbit/s for 100 viewers takes 300 Mbit/s. [Storage](#storage) takes that off the server.

**Stream server address** is what creators see in their dashboard. Leave it empty unless video reaches the server under another name than the site, for example because the site is behind Cloudflare, which does not pass on port 1935.

Channels are not recorded. The recordings in the admin are those of your own channel.

### Bots and spam

There is nothing to set up. The browser of somebody who signs up solves a small puzzle, addresses from throwaway email services are refused, and the number of attempts is limited for each address and account. Only accounts can write in the chat of a channel, and every channel chooses its rules: protection against spam, slow mode, followers only, a minimum age or level of the account, and blocked words.

If you are flooded with sign-ups, turn sign-up off for a while. Everybody who has an account keeps it.

### Moderation

Channels look after their own chats: the owner and the moderators they choose can hide messages and ban people there. You are asked for what concerns the whole site.

- **Reports** are about a channel or about a single message in the chat of a channel, and come with a reason, the name of who sent it, and the stream that was on at that moment. A report about a message counts against the person who wrote it, not against the owner of the channel: **Open account** and **Suspend** are about the author, and **Open channel** leads to where it was written. It has a copy of the message, because messages are deleted after 2 hours, and says so if a moderator had already hidden it. If the author had deleted their account before the report, it says that instead of a name, and there is nobody to suspend. The owner and the moderators of the channel don't learn about it. Your own channel, `/main`, can be reported too. It has no account, so there is nothing to suspend, and single messages in its chat are for its own moderators. Reports about children in danger and about intimate images shared without consent are marked as urgent and come first. Within the urgent ones and within the others, those from people with a confirmed email address come first, and then the oldest: anybody can make many accounts without one. Nobody needs a confirmed address to report something, and one account can have 20 open reports, and 20 more for urgent reasons. If your contact under **Platform settings** is an email address and the site can send email, you also get an email about urgent ones, every 10 minutes at most, and every hour at most while all the new ones are from accounts without a confirmed address. It has no details, so open the admin to see them. Look at the channel or the message, decide, and mark the report as handled, with a note about what you did. Handled reports are deleted after one year. An open one stays when the person who sent it deletes their account, but without their name. Reports about somebody are deleted with their account, open ones after a [record](#records) was made. One about a message also stays when the channel is deleted where it was written. Nobody is told automatically, so answer where it matters.
- **End stream**, in the menu of an account, takes a channel off the air at once. The software of the creator can't bring the stream back by itself, but the creator can start a new one.
- **Clear profile** takes down the title, tags, bio, links and pictures of a channel, and the titles of its past streams. It can't be undone.
- **Suspending** an account signs the person out, ends the stream at once, hides the channel, and takes its pictures off the web. Write down the reason. **Restore** takes it back, and nothing is lost. A browser or a cache in front of your server can still have a picture for up to an hour.
- **Deleting** an account is something people do themselves, in the settings of the account. Under **Accounts** you can do it for somebody who can't sign in, for example because the account is suspended. Check first that the request comes from the owner, best with an email from the address of the account. It can't be undone: channel, followers, level and past streams are gone. The chat user of an account can't be deleted under **Users**, because the account could never chat again. People choose the name that the chat shows, and it can be the username of somebody else. Where it is not the username of the account, that is shown below it.

**History** lists what you did about accounts, reports, copyright notices, records, announcements and settings, for one year. Of settings it has only the names, never the values.

#### Copyright notices

Whoever owns the rights in a work can send you a notice with the form at `/legal/copyright-notice`, without an account. The copyright page links to it. The form asks for what the Canadian Copyright Act wants to see in a notice, is protected like the sign-up, and takes 5 notices an hour from one address and 60 from one large IPv6 network (/32), which can be all customers of a provider. After that it asks to write by email instead, or through the links on your own channel if you have set no contact. Nobody is turned away because others send many: after 100 notices in an hour you only get no more emails about them. The form stops when 2000 notices wait for you. As long as visitors could make up an address, see [Visitors' addresses](#visitors-addresses), all of those together have 60 an hour and half of the 2000. A suspended channel looks like one that does not exist, as it does on the site, but the notice is stored with the account. The sender gets a reference on the page, and no email yet.

You find the notices under **Copyright notices** in the admin, with the number of open ones next to it. If your contact under **Platform settings** is an email address and the site can send email, you get an email about new ones, once an hour at most. Open a notice, read it, and choose:

- **Forward** shows the email to the owner of the channel first, and then sends it. A [record](#records) of the account is made, and the sender hears that you forwarded the notice, but not to whom.
- **Can't forward** asks for a reason, which goes to the sender. Say what is missing, and never who the owner is. The rest of the email is in French and English, but your reason stays as you write it, so write it in both. For something that is not a notice at all, tick **Spam**, and nobody gets an email. To throw out several at once, select them in the list and choose **Spam** below it. The text of a notice goes at once then, and so does a record that was only there because of it, so read it first. The name, the email address and the reference of the sender stay for 30 days, in case it was a mistake. A notice about a court case can't be spam.
- **Court case** keeps the notice and the record for a year from the day the notice came. Choose it when the sender tells you about the case, which has to be within the 6 months.

Nothing is forwarded without you. A notice with an offer to settle, or a demand for payment or personal data, is not valid in Canada. The sender has to confirm that there is none, but look yourself.

- A notice that came by email or post goes into the same list with **Enter a notice**. Paste all of it, because the owner gets exactly that text.
- Without a mail server, or when an email fails, the page shows the text and the address. Send it yourself, then choose **I sent it myself**. When a mail server does not say whether it took an email, that email counts as sent, and the page asks you to check with whoever should have got it. If only a part of something worked, the page says what is left to do, and **History** has what was done.
- The notice belongs to whoever had the channel when it came. If that account is deleted before you forward it, a record is made, and the email goes to the address in it. Somebody who takes the username later has nothing to do with it. The page warns you when the account is newer than the time in the notice.
- A notice is deleted 6 months after it came, or a year if there is a court case, and at the earliest 30 days after you are done with it. One that you still have to do something about stays.

#### Records

A stream that is not recorded is gone when it ends, and chat messages are deleted after 2 hours. A record keeps what is known about an account at one moment: name, email address, the browsers that are signed in with their IP addresses, the channel, its streams with the address they came from, the reports about it and about messages it wrote, with their text, and the chat messages that are still there. A record about copyright leaves the chat messages and the reports about them out, because it only has to say who has the channel. It has no video and no pictures, and the address of a stream only for 90 days after its end. Only you can see it, under **Records**, and download it as a file.

| When                                                                       | Kept for                        |
| -------------------------------------------------------------------------- | ------------------------------- |
| You suspend an account                                                     | 30 days                         |
| Somebody deletes an account that is suspended or has open reports about it | 30 days                         |
| Somebody deletes an account that a new copyright notice is about           | 6 months after the notice came  |
| You forward a copyright notice                                             | 6 months after the notice came  |
| You choose **Keep a record** in the menu of an account                     | 30 days, for copyright 6 months |

After that it is deleted by itself. You can keep a record for longer, up to 2 years from now, or delete it. An ordinary deletion of an account leaves no record.

- After a report to the police, the law can tell you to keep what belongs to it. In Canada, whoever reports child sexual abuse material under the law for internet providers has to keep the related data for 21 days, and for one year once an amendment that has been passed is in force. Keep the record for longer then.
- A copyright notice can turn into a claim. In Canada the identity of the owner of the channel has to be kept for 6 months after a notice, and for 12 if the claimant goes to court. [**Copyright notices**](#copyright-notices) does both. If you make the record yourself, choose **Copyright**.
- Keep it only for as long as there is a reason, and hand it only to somebody who has a right to it.

A record is made before anything is lost, but it can only have what is still there. When a report is serious, open the menu of the account and keep a record at once, before you do anything else, and write down what you saw. Laws in many places say what to do with illegal content, and whom to tell. Find out before you need it, and never copy illegal pictures or videos of children yourself.

The log of the server names the channel and the address of every incoming stream.

#### Blocking

Somebody whom you suspended can sign up again. Under **Blocked** you can keep an email domain, an address or a range of addresses from signing up and from going live. Everybody can still watch, and a stream that is already on goes on until you end it.

- A domain includes everything within it: `example.com` also blocks `mail.example.com`. Block a domain that somebody owns or a throwaway service, not a large provider such as the one that half of your visitors use.
- A single IPv6 address stands for its /64, because a customer has all of that and changes the address within it at will.
- Many people can share an address: a school, a company, a mobile network. Block a range for as long as you need it, and note why.
- This only works when your server sees the real addresses of visitors. Behind a proxy, set [`DJL_STREAM_TRUSTED_PROXIES`](#visitors-addresses) first, and `DJL_STREAM_RTMP_PROXIES` for one that streams come through. Otherwise you block the proxy, and with it everybody. The addresses that you name there can't be blocked.

This is not the same as **Blocked addresses** under **Users**. Those come from bans in the chat, and only keep people from chatting.

### Telling everybody

Under **Announcements** you can reach everybody at once, for example at least 30 days before the terms change for the worse, which the terms promise, or after a breach.

- **Notice on the site**: one line on top of every page, with a link if you like, until a day you choose. Everybody sees it, with or without an account. Who closes it doesn't see it again in that browser until you write something else.
- **Email to everybody**: goes to every account with a confirmed email address. Suspended accounts get it too unless you turn that off, because the terms promise it to everybody with a confirmed address. Send yourself a test first, which has to be of the same text. Your name and contact from **Platform settings** are added below it, so fill them in before. It goes out as you write it. If you have people in Quebec, write it in French and in English.

The emails are sent one by one, at most 60 in an hour and 50 on a day unless you choose other numbers. The codes for new accounts and passwords go through the same email provider, so leave enough of its limit for them: the free plan of Resend allows 100 emails a day. The page says how long it takes before you confirm, for example 40 days for 2000 people. For a change of the terms you have to be done 30 days before it, so a large site needs a plan with a higher limit. When the limit of a day is reached, the sending waits until midnight UTC, and the page says so.

It goes on after a restart, you can stop it at any time, and nobody gets the same email twice. After five failures in a row it stops by itself and says why. If the server is cut off in the middle of an email, nobody knows whether it arrived. It is listed as such and not sent again. Who got an email is deleted 90 days after the sending ended, and only the numbers stay.

Don't advertise with it. The anti-spam laws of Canada and many other places allow that only with the consent of each person, and with a way to opt out, which these emails don't have.

### Data of the people

Everybody with an account can download a copy of its data, in the settings under **Security**, as a JSON file. It also has the reason of a ban from the chat of somebody else, but not who decided it. Privacy laws give people a right to that. If somebody who can't sign in asks for theirs, check first that the request comes from the address of the account.

The file leaves out what only you can see: [records](#records) of the account, your **History**, reports from others about the channel or the messages of the person, copyright notices about the channel, your notes on reports, and what your email provider answered. A request can be about that as well. Look under **Records** and **History** for the username and answer by hand, and ask a lawyer when the law or the safety of somebody else speaks against telling, for example who sent a report or that there is an investigation.

### Legal pages

The site comes with terms, a privacy policy, community guidelines, and pages about cookies and copyright, at `/legal`. They describe exactly what this software does: what it stores, for how long, and who sees it. They can't know who you are, where you are and which laws apply to you.

**Have a lawyer review them before you open the site.** Things to ask about: the age limit, which is 14, or higher where the law says so; the legal basis and the contact for data protection; an imprint; a registered agent for copyright notices, which US law asks for; and duties of online platforms, such as those of the Digital Services Act in the EU. For a site run from Canada there is a [checklist by law, with templates](legal/canada.md).

Then fill in your legal name, address, contact and the law that applies under **Platform settings**. The legal pages and the help show it at once. The contact is an email address or the address of a contact page that begins with `https://`. The privacy policy can have a contact of its own and the name or title of the person in charge of personal data, which the law of Quebec asks for. Without them, it shows the general contact and says that whoever leads you is in charge. Write a title in English and in French if you have visitors in both, because both versions show it as it is. As long as a field is empty, the pages speak of "the operator of this site" and send people to the links on the channel `/main`. So always fill in a contact if `/main` is a [private stream](#private-stream), because its links are then closed too.

The texts themselves are in `web/components/platform/info/legal/`, in English, with the French versions in `fr/`, and changing them takes a [build from source](../README.md#build-from-source). Visitors who use the site in French get the French text, everybody else the English one. The pages promise that the version that is better for the user counts if the two differ. So change both together, with their date. What to change if you:

- add plugins, custom scripts or an outside service: what they store and who gets data;
- use [external storage](#storage): name the provider, which sees the addresses of viewers;
- keep logs or backups for longer, for example in a proxy or a backup service: the time. The policy allows for encrypted copies away from the server for up to about 30 days, which is what the [backup container](deploy.md#9-set-up-backups) does, and for a copy from before an update that stays a few days.

### Search engines and links

Search engines get the start page, the help, the legal pages and the channels whose owners allow it, and a list of them at `/sitemap.xml`, with those of these channels that were live in the last 30 days. Settings, dashboards and the admin are left out. A link to a channel shows its name, title and picture elsewhere, and a live channel its current picture. For this to work, set the server URL under **Configure, General**. To keep the whole site out of search engines, turn off search indexing there.

Creators choose on the first page of their dashboard whether search engines may show their channel. It is off for new channels, because the site doesn't know who is under 18. Channels from before there was this choice are on until their owner turns it off. While it is off, the page of the channel says `noindex` to search engines, in the header `X-Robots-Tag` and in the page that bots get, its player, chat and live picture have the same header, and it isn't in the sitemap. Profile pictures and banners always have that header, for every channel. A program that makes the preview of a shared link gets the name, title and picture as before. On the site, everybody finds the channel either way. Your own channel at `/main` isn't part of this: it follows the setting for the whole site.

## Going live

This is about your own channel. Creators find their server address and stream key in their dashboard, and the [help](#running-a-platform) on the site explains the rest to them.

Any software that can stream to a custom RTMP server works. In OBS:

1. Open **Settings, Stream** and choose **Custom** as the service.
2. Set the server to `rtmp://your-server:1935/live`.
3. Set the stream key to one of the keys in the admin.
4. Start streaming. Your channel switches to the live video after a few seconds.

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

Only the admin can list, download and delete recordings. Viewers don't see them, and there are no replays. The channels of other people are never recorded.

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

## Your channel

The site's own channel is at `/main`. These settings are about it, apart from the name and the logo, which the whole site has.

**Configure, General** holds the name, logo, summary, tags, social links and the content below the video. The content is written in Markdown and may contain HTML.

The **Appearance** tab on the same page changes colors and the roundness of corners. For anything beyond that there are two fields:

- **Custom CSS**, on the **Appearance** tab, is loaded on your channel after the page's own styles. Prefer overriding the `--theme-*` variables, which stay stable, over the names of individual classes.
- **Custom JavaScript**, on the **Custom scripting** tab, runs on your channel for every visitor. Only paste code you trust.

## Private stream

A family, a class or a rehearsal can watch your channel with one shared password. Turn on **Private stream** under **Configure, General** and choose a password of at least 8 characters. Whoever opens `/main` then gets a page with your name and logo that asks for it. The right password opens your channel, and the browser is remembered for 30 days.

The rest of the site stays open: the start page, accounts, and the channels of other people, who did not ask for a password. Your stream is not listed there, and nothing on those pages tells that it exists or is live. If the whole site is to be closed, turn off sign-up as well, or put a sign-in in front of the server.

Whoever is watching when you turn it on is asked for the password within seconds. A new password, or turning the setting off and on again, signs everybody out, ends their chat and voids the guest link. The server keeps only a hash of the password and cannot show it to you again. You get in with your admin sign-in.

### Guest link

A guest link opens the stream without the password. The secret is the part after the `#`, which browsers never send in an address, so it does not end up in the logs of a server or a proxy, or with other websites. Everyone who gets the link can watch, also when it is passed on. **Replace** or **Remove** voids it, signs out the people who used it and ends the browser notifications they asked for. People who entered the password stay.

### Watching in VLC and other players

Open `https://your-server/hls/stream.m3u8`. The player asks for a name and a password: any name will do. Many players also take both as part of the address, `https://viewer:password@your-server/hls/stream.m3u8`, but may keep that address in their history. A television or speaker that a phone or browser hands the video to does not get the password, so casting may not work.

### On another website

An [embedded](#embedding-a-stream) player or chat asks for the password in its frame. It is remembered if your server uses [HTTPS](#https) and the visitor's browser allows it. Otherwise the frame offers to open the stream in a tab of its own.

### What is open without the password

Only this answers:

| What                                                                                                                      | Why                                                                                                      |
| ------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------- |
| The start page, the pages about accounts and channels, and the channels of other people with their video, chat and embeds | They are not about your stream                                                                           |
| The password page and `/api/access`                                                                                       | They tell your server's name, and whether you are live only if you turn on **Show whether you are live** |
| Your logo and icon                                                                                                        | The password page and previews of a link show them                                                       |
| The scripts, styles, fonts and images of the web app                                                                      | They are the same on every server                                                                        |
| `robots.txt`                                                                                                              | Search engines need it to find out what they may list                                                    |
| The key of your Fediverse account                                                                                         | Other servers check with it that the message about you leaving their lists comes from you                |
| The admin and its API                                                                                                     | They ask for the admin password                                                                          |
| `/api/integrations`                                                                                                       | It asks for an access token that you made                                                                |

Everything about your own stream is closed: `/main` and its embeds, video, thumbnails and previews, chat and its history, the stream's status and details, the pages of plugins and files in `data/public`. A server with a login plugin asks for the password first and then for the plugin's sign-in.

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
- **The start page and players.** `/` normally sends a player such as VLC to your stream. While it is private it doesn't, so use the address of the playlist.
- **Recording.** Anyone who may watch can record the stream or pass on the password.

## Chat

This is the chat of your own channel. Every other channel has its own, with rules that its owner sets in the dashboard.

Visitors get a name when they first open chat and can change it. Under **Configure, Chat settings** you can turn chat off, require people to sign in, limit it to established visitors, filter spam and slurs, block words and names, and suggest names.

Moderators are regular chat users you have given that role under **Users**. On your channel they can hide messages, time people out, and block them.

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

- **Browser notifications.** Visitors turn them on from your channel. This needs [HTTPS](#https) and a server URL in **Configure, General**. On an iPhone or iPad the visitor has to add your page to the home screen first.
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

## Embedding a stream

Put the player or the chat on another website with an iframe:

```html
<iframe
	src="https://your-server/embed/video"
	width="720"
	height="405"
	allowfullscreen
></iframe>
<iframe
	src="https://your-server/embed/chat/readwrite"
	width="360"
	height="600"
></iframe>
```

`/embed/chat/readonly` shows the messages without a way to write, which suits an overlay in your broadcast.

These are for your own channel. For another one, add its name to the player or the read-only chat, as in `/embed/video?channel=somebody`. Players such as VLC can also open the address of a channel while it is live.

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

Bans, viewer counts and the limits on sign-ups, sign-ins and searches go by a visitor's address. Behind a proxy, the server takes it from `X-Forwarded-For`, but only from a proxy it trusts, because a visitor can send that header too. What to set in `DJL_STREAM_TRUSTED_PROXIES` when you start the server depends on how visitors reach it:

| Visitors reach the server through                          | Value                                                             |
| ---------------------------------------------------------- | ----------------------------------------------------------------- |
| Caddy or nginx on the same machine or in another container | Its address, such as `127.0.0.1` or `172.18.0.5`                  |
| Cloudflare, with or without your own proxy behind it       | `cloudflare`                                                      |
| Another proxy with a public address                        | Its addresses or ranges, such as `203.0.113.10, 2001:db8:10::/48` |
| No proxy at all                                            | `none`                                                            |

For example:

```bash
DJL_STREAM_TRUSTED_PROXIES="cloudflare" ./djl-stream
```

Loopback and private addresses are trusted without being named, but name your proxy anyway. The server then knows that the forwarded addresses are real, and limits sign-ups and wrong passwords for each visitor alone. Until then it logs a warning.

Set `none` in particular when the server runs in Docker, another container system or Kubernetes with its port open to visitors. Their connections can then seem to come from a private address, and a visitor could make up any other. If you do have a proxy in another container, you can name its address, such as `172.18.0.5`. As soon as you name a private address, other private addresses are no longer trusted.

If a proxy is missing from the list, everyone behind it appears to have its address, and banning one of them bans them all. The server logs a warning when it gets a forwarded address from a proxy it doesn't trust, or when a request seems to have come through Cloudflare or a similar network that you have not named. Not every setup can be recognized, so check once while several people are watching: open `/api/admin/viewers` as the admin and see that the addresses differ.

Streams on port 1935 are not HTTP and have no such header. If they come through a proxy for TCP, for example nginx that takes RTMPS, name its address in `DJL_STREAM_RTMP_PROXIES` and turn on the PROXY protocol, version 1, there: `proxy_protocol on;` in nginx. The value is a list of addresses and ranges as above, without `cloudflare`. The server then refuses streams from that proxy that don't say whom they are from, and never believes anybody else who says so. The [setup with Docker Compose](deploy.md#streaming-over-tls) does this for you.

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

Everything about your server is in the `data` directory, including the accounts, their pictures and their channels. Stop the server and copy the directory to back it up. That includes your [recordings](#recordings), which can be large. Leave out `data/recordings` if you keep them elsewhere. The server also writes a copy of the database, without recordings, to `data/backup` every hour and keeps the most recent older copies beside it. For a moment this takes as much space again as the database. Each time the server starts, it closes the `data` directory to all other users of the machine, so a program that reads or writes files in there has to run as the same user or as root. If a copy fails, for example because the disk is full, the copies from before stay, and the log says so. To restore one, stop the server and run:

```bash
./djl-stream -restoreDatabase data/backup/djl-stream-db.bak
```

Run it as the user that runs the server. The backup is checked first, and if it is damaged or incomplete your database stays as it was. Otherwise the database you had is kept beside the restored one, with `before-restore` and the time in its name. Delete it once everything looks right.

The database is a little older than the pictures beside it. Whoever changed their picture or banner after the copy of the database was made has none after a restore, and has to upload it again.

A backup also brings back the passwords of its time, and whether your stream was [private](#private-stream). If you changed them since, change them again.

To upgrade, stop the server, replace the `djl-stream` program and start it again. The database is updated on its own.

**From 0.6.0 to 0.7.0.** Know that:

- The database changes, and going back to 0.6.0 takes the backup from before. Make one first.
- **The terms and the privacy policy are new**, and the minimum age is 14 instead of 13. If people already have accounts on your site, tell them: [Announcements](#telling-everybody) does that.
- A server that never saved its **Platform settings** now allows one live channel for each processor core, and 10 at most, instead of 10. Look at **Channels live at once**.
- An admin password that is shorter than 8 characters still works, and the admin asks you for a longer one.
- New are [records](#records), the history, blocked email domains and networks, and a copy of the data for everybody with an account.
- **New channels are not in search engines** until their owner turns that on in the dashboard. The channels that are there already stay visible. Tell their owners that they can turn it off.
- People can send you [copyright notices](#copyright-notices) with a form, and report single messages in a chat. Set a contact under **Platform settings**, and one for privacy if it is another. Answer notices soon, the law asks for it.
- Once a day the server deletes accounts that signed up with a mail server set and never confirmed their address, after 30 days, and guests of the chat of `/main` who were not there for 90 days. Accounts from before the upgrade stay.
- When it starts, the server closes the `data` directory to the other users of the machine. A backup program or web server that reads from it has to run as the same user or as root.
- For scripts that use the internal API of the admin: `GET /api/admin/platform/reports` answers with `{"total", "reports"}` in pages instead of a list. The public API is the same.
- [Deploy DJL Stream](deploy.md) describes a setup with Docker Compose, HTTPS and backups on other storage. You don't have to change a setup that works, but you can [move it there](deploy.md#move-an-existing-server-here).

**From 0.5.0 or earlier to 0.6.0.** The server becomes a platform. Before you open it again, know that:

- Your stream moves from `/` to `/main`. The start page now lists the channels that are live. Embeds, the public API and the address of the video stay as they are.
- Anybody can sign up, get a channel and stream. If you don't want that, turn off **Let people sign up** under **Platform settings** right after the start.
- A [private stream](#private-stream) closes only your own channel. The rest of the site is public.
- The database changes, and going back to an older version is not supported. Make a backup first.

The database is `data/djl-stream.db`. A server that was set up before the project had this name keeps using the database file it already has.

## Troubleshooting

The admin shows what is wrong right now at the top of every page, with what to do about it, and lists everything on **Stream health**: a broadcast that was refused, little space on the disk that holds the `data` directory, a [recording](#recordings) that stopped or has a gap, a busy processor or full memory while you are live, and many viewers with playback errors. Each one goes away when it is resolved. A refused broadcast is shown until one goes live, or for ten minutes.

A wrong stream key is only mentioned on **Stream health** and, while you are off air, on the home page. Programs that scan the internet try keys at every open port 1935, so an address you don't know is nothing to worry about.

**The server doesn't start.** Read the output, or `data/logs/djl-stream.log`. Usually another program is using port 8080 or 1935.

**The broadcast software can't connect.** Check the address (`rtmp://`, port 1935, ending in `/live`), the stream key, and that port 1935 is open in the firewall. The server also refuses a broadcast when ffmpeg is missing, the [storage](#storage) settings are incomplete, or there is no H.264 video in it. The admin says which. Install ffmpeg, or set its path under **Configure, Server**, and start the broadcast again. The server doesn't need a restart.

**The video buffers.** If every viewer is affected, the server is short on processing power or bandwidth: lower the hardware use, remove an output, or use [storage](#storage). If only some are, offer a lower quality.

**The page says offline while you are streaming.** If the admin says that your software is still sending, the stream was [ended on the server](#ending-the-stream). Otherwise look at **Logs** in the admin. An error from ffmpeg often means that the chosen codec isn't supported by the hardware.

**Viewers can't see the video over HTTPS.** The page and the video have to use the same protocol. Check the server URL and the address of your storage.

**A creator can't go live.** The dashboard tells them why: the site is full, the email address is not confirmed, the account is suspended, or the key is in use already. If it shows nothing, the key or the address in their software is wrong, or port 1935 can't be reached from the internet.

**Emails don't arrive.** Send a test under **Platform settings**. If that works, look in the spam folder, and set up SPF and DKIM for the domain you send from. Your email provider explains how.

**Everybody is told to wait when signing up or in.** The server probably sees all visitors with one address, see [Visitors' addresses](#visitors-addresses).

**You forgot the admin password, or missed the first one.** Start the server once with `-adminpassword "a new password"`. The stream key is in the admin under **Configure, Server**.

The **Help** page in the admin has a summary of your settings, without passwords or keys, that you can copy when you ask someone for help.
