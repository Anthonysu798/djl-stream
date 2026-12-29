# Progress

What is done, what is open, and who has to do it. Last updated on 2026-12-29.

The goal is a public site that anybody in Canada can sign up to. A box is only ticked when the thing was checked, not when it was written.

- **Owner** is a task that needs you: an account, a payment, a key, a signature or a decision.
- **Lawyer** needs a legal professional. Nothing in this repository is legal advice.
- **Code** can be done in this repository.

## Must be done before opening

### Owner: things to set up

[docs/deploy.md](docs/deploy.md) goes through all of this, step by step.

- [ ] Rent a server with Ubuntu 24.04: one processor core for each live channel, and enough bandwidth (1 Gbit/s is about 800 viewers at the default quality)
- [ ] Get a domain and point it at the server. Open ports 22, 80, 443 and 1935
- [ ] Open a [Resend](https://resend.com) account, verify the domain (SPF, DKIM, DMARC) and make a key that can only send. The free plan had a limit of 100 emails a day, which also limits sign-ups
- [ ] Get a private bucket for backups at another company than the server's, and keep the backup password outside of the server
- [ ] Start the site, turn off sign-up at once, and change the admin password
- [ ] Send a test email, stream from OBS, and restore a backup once on a second server
- [ ] Start as many streams as you want to allow and set **Channels live at once**
- [ ] Set up an uptime check
- [ ] Turn sign-up on when everything above and below is done

### Owner: legal and people

[docs/legal/canada.md](docs/legal/canada.md) has the details, the sources and templates.

- [ ] Fill in name, address, contact and law under **Platform settings**, with a mailbox that somebody reads every day
- [ ] Decide who is in charge of privacy, copyright notices and serious reports, and who stands in for them
- [ ] Ask SOCAN and Re:Sound in writing which tariff applies to the site. This is the largest open risk, because the site itself may have to pay and not only the DJs
- [ ] Ask the Canadian Centre for Child Protection how a provider reports, before it is needed
- [ ] Write the privacy impact assessment, and start the records for breaches, notices and requests
- [ ] Keep the contracts about personal data with the companies for hosting, email and backups
- [ ] Register the business name if there is one, and ask an accountant about GST/HST

### Lawyer

- [ ] Review the terms, privacy policy, cookie page, copyright page and guidelines, in English and French
- [ ] Answer: is the site commercial under PIPEDA, does the law of Quebec reach it, is it a social media service under the Broadcasting Act

### Code

- [x] Publish version 0.7.0. The guide needs it, because 0.6.0 has neither the `deploy` directory nor the settings for email. Published on 2026-12-29. The checksums of all downloads match, the image and the downloads for 64-bit ARM (Linux and macOS) start, and the image upgraded an empty 0.6.0 server

## Should follow soon

- [ ] Native speakers check the translations. A language model wrote them. Start with Oromo, Tigrinya, Central Kurdish, Uyghur, Kinyarwanda, Maori, Igbo, Yoruba and Pashto
- [ ] A lawyer from Quebec reads the French legal pages. The French texts of the site use the same words now
- [x] Say in the dialog for deleting an account that backups can keep some data for a while, in all languages. The help and the privacy policy already do
- [x] Translate the operator pages
- [x] A form and a list for copyright notices
- [x] Emails about an account in French for accounts in French, and those about copyright notices in French and English
- [ ] A French reader checks the texts of the emails, in `services/accounts/texts.go` and `services/copyright/texts.go`
- [x] A choice for each channel whether search engines may show it, off for new channels
- [x] A setting for the privacy contact, apart from the general one
- [x] Reports for the site's own channel and for single messages
- [ ] Report single messages in the chat of the site's own channel. Until then only the channel as a whole can be reported there
- [ ] Send the email about an urgent report also when the server restarts within the 10 minutes that it can wait. The report itself is always in the admin
- [ ] Store stream keys and tokens only as a hash, so that a backup doesn't hold them. See [below](#hashing-stream-keys-and-tokens) what that changes
- [ ] Keep replaced pictures for a day, so that a restore has the ones its database knows. The privacy policy has to say so then
- [ ] Translate the technical pages of the admin (video, storage, plugins, federation). They are in English in most languages
- [ ] Limit how large the video of a creator can be. See [below](#a-limit-for-incoming-video)
- [x] Delete guests of the chat and unconfirmed accounts that nobody uses
- [ ] Own admin accounts for each person, if more than one runs the site
- [x] Check with a keyboard and an automatic tool, page by page, see [docs/accessibility.md](docs/accessibility.md)
- [ ] Have somebody who uses a screen reader try the site
- [ ] Captions for live streams
- [ ] Owner: decide about the two open code scanning alerts, 5 (password hashing) and 23 (email, before it was 22). Both were checked and are false alarms

### Hashing stream keys and tokens

They are in the database as they are, so whoever gets the file or a copy of it can stream on every channel and write in every chat. Until this is done, the database and its backups are only readable for the server, and the copies on other storage are encrypted.

- **Stream keys of channels.** The server already finds the channel by a hash, so software that streams would notice nothing, and nobody needs a new key. But the dashboard could show a key only once, when it is made. Whoever loses it makes a new one and has to put that into every program and device they stream with. The dashboard and the help have to say so, in all languages.
- **Stream keys of the site's own channel.** The admin lists them and saves the whole list at once. It would need to add and remove single keys instead, which changes the admin API.
- **Tokens of integrations.** They go on working. The admin lists them and deletes them by the token itself, so it would show a name and the last characters, and delete by an id. That changes the admin API. A token that was not written down can't be looked up again.
- **Tokens of the chat.** Visitors notice nothing: the browser keeps its token, and the server compares the hash. The tokens are also in the sessions of accounts, which have to change in the same migration.
- **Going back** to an older version needs the database from before, because a hash can't be turned into a key again. Old backups still hold the keys until they are deleted, about 30 days later.

### A limit for incoming video

The operator chooses the qualities that viewers get, but not what creators send. One 4K stream with 60 pictures a second takes several cores only to read it, and all channels share them. It is more than a small change:

- The size is in the description that comes before the first picture, and software can send a new one at any time. What it says about itself in the metadata can be made up. The number of pictures a second has to be counted.
- It needs a setting for the operator, a reason for the refusal in the dashboard, and both in all languages.

Until then, **Channels live at once** is the limit. Set it low enough that the server also copes with a large stream, and look at **Hardware** in the admin.

## Watch

Bills that can change what the site has to do. The table in [docs/legal/canada.md](docs/legal/canada.md) has their state.

- **C-34**, online harms: names live streaming and would keep people under 16 from having accounts
- **C-36**, privacy: would replace PIPEDA
- **C-22**, lawful access: passed, and its duties for providers have no date yet

## Known limits

- One server. The database is SQLite, and there is no way to spread the site over several servers.
- Channels are not recorded. Only the site's own channel is.
- On 32-bit systems, a plugin can miss chat messages in a sudden burst.
- The emoji picker is in English outside of its 21 languages.

## Done

- [x] Accounts, channels, chat rooms, follows, levels, protection against bots, creator dashboard, operator pages (0.6.0)
- [x] Help and legal pages, 104 languages, right-to-left included (0.6.0)
- [x] Five security attackers against a running server, with the holes fixed (0.6.0)
- [x] End-to-end test in Chrome: 72 checks pass on the 0.6.0 image and on the build with the load test fixes
- [x] Upgrade from 0.5.0 with its data
- [x] Load test: 4 live channels with 2,000 people without an error, 5,000 people in one chat, a crash while live
- [x] Compose setup with HTTPS, email from the environment, encrypted backups and a guide from an empty server to an open site. Tried on a Mac with a mail catcher and local storage, not yet with Let's Encrypt, Resend or a real server
- [x] Legal pages for Canada and Quebec, in English and French, and a minimum age of 14. No lawyer has read them yet
- [x] Records that keep evidence, blocked email domains and networks, a history of what the operator did, urgent reports first with an email
- [x] End a single stream, clear a profile, and no more broken accounts after **Delete user**
- [x] Backups of one moment, a copy of one's own data, emails and a notice to everybody, longer admin passwords
- [x] An independent review of every change since 0.6.0, by a language model that did not write it
- [x] Audit of the code: 340 operations have the right guard, and no way in was found (2026-12-28)
- [x] Audit against Canadian law, from official sources where they could be read (2026-12-28)
- [x] No known vulnerability in the dependencies that the server uses, checked every day from now on
- [x] The actions of others in CI are pinned to a commit
