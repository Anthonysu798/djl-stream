# Canada: checklist for the operator

**This is not legal advice.** It was written on 2026-12-28 from official sources by a language model that helps with this repository. No lawyer has reviewed it. It helps you to prepare a talk with one and to have the steps at hand when something happens.

- It assumes a small site run from Canada: free, without payments, ads or trackers, open to everybody from 14 years on. If that changes, read it again.
- **[Lawyer]** marks an answer that depends on facts about you, or that courts have not settled.
- **Product** says what the software does today, with the file. **You** is what is left for a person.
- Laws change. Check the table of [bills on their way](#bills-on-their-way) every few months.

## Before you open

- [ ] Fill in name, address, contact and law under **Platform settings**. The contact needs a mailbox that somebody reads every day. So does the contact for privacy, if you give another one
- [ ] Decide who is in charge of privacy, copyright notices and serious reports, and who stands in for them. Enter the name or title of the person in charge of privacy under **Platform settings** too
- [ ] Ask the Canadian Centre for Child Protection how a provider reports ([steps](#child-sexual-abuse-material)). The system gives each provider its own number, so do it before you need it
- [ ] Write the [privacy impact assessment](#privacy-impact-assessment-outline) and keep it
- [ ] Start the [records](#templates) for breaches and privacy requests, even if they are empty. Copyright notices have a list in the admin
- [ ] List your companies (hosting, email, backups, network in front of the server) with their countries, and keep the contract about personal data with each
- [ ] Decide with a lawyer whether Quebec law reaches the site, and have the French legal pages read by a professional **[Lawyer]**
- [ ] Ask SOCAN and Re:Sound in writing which tariff they think applies to you **[Lawyer]**
- [ ] Have a lawyer read the legal pages and this list **[Lawyer]**

## Privacy

### PIPEDA (federal)

**Applies?** To organizations that handle personal information in the course of commercial activity. A free hobby site may be outside, but "commercial" is about the character of the activity and not about profit. Data that crosses a border of a province or of Canada in such an activity is covered wherever you are. Plan as if it applied. **[Lawyer]**

| Duty                                                                      | Product                                                                                                                                                                                                                                                        | You                                                                                                                                                             |
| ------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Somebody is accountable                                                   | The privacy policy names the operator, and the person in charge that you enter under **Platform settings**. Without one it says that whoever leads the operator is in charge (`web/components/platform/info/legal/privacy.tsx`)                                | If you give the task to somebody else, do it in writing and enter their name or title                                                                           |
| Meaningful consent, asked for at the time                                 | Sign-up asks for the terms, the guidelines and the age (`SignUpForm.tsx`). The privacy policy is linked beside the checkbox                                                                                                                                    | When you use data for something new, ask again                                                                                                                  |
| Children: consent of a parent under 13                                    | Nobody under 14 may have an account. The age is a statement in a checkbox and is not checked                                                                                                                                                                   | Delete accounts of younger children when you learn of them                                                                                                      |
| Only what is needed, only as long as needed                               | No ads, no analytics, chat deleted after about 2 hours (`services/chat/pruner.go`), sessions after 30 days (`services/accounts/sessions.go`), [records](../guide.md#records) after 30 days unless you keep them longer, the addresses of streams after 90 days | Keep a record for longer only with a reason. Set a limit for logs and backups outside of the server, and change the table in the privacy policy if yours differ |
| Access and correction: answer in 30 days, in writing, with the reasons    | People change most data themselves, and download a copy in their settings                                                                                                                                                                                      | Follow the [procedure](#privacy-request)                                                                                                                        |
| Safeguards                                                                | Hashed passwords, sessions and codes, limits on guessing, encryption with HTTPS                                                                                                                                                                                | Encrypt disks and backups, few people with access, updates                                                                                                      |
| Data abroad: stay responsible, use contracts, tell people                 | The policy says that data can be in another country                                                                                                                                                                                                            | Contracts with your companies                                                                                                                                   |
| Breach: report, tell people, keep a record of **every** one for 24 months | Nothing is recorded by itself. **Announcements** can write to everybody                                                                                                                                                                                        | Follow the [steps](#incident)                                                                                                                                   |

Knowingly not reporting or not recording a breach is an offence with a fine of up to $100,000.

Sources: [PIPEDA](https://laws-lois.justice.gc.ca/eng/acts/P-8.6/) (sections 2, 4, 6.1, 7, 8, 10.1 to 10.3, 28), [Breach of Security Safeguards Regulations](https://laws-lois.justice.gc.ca/eng/regulations/SOR-2018-64/), [PIPEDA in brief](https://www.priv.gc.ca/en/privacy-topics/privacy-laws-in-canada/the-personal-information-protection-and-electronic-documents-act-pipeda/pipeda_brief/), [guidance on breaches](https://www.priv.gc.ca/en/privacy-topics/privacy-breaches/respond-to-a-privacy-breach-at-your-business/gd_pb_201810/)

### Children's Privacy Code (federal, guidance)

**Applies?** The Privacy Commissioner published it in October 2026. It is guidance on PIPEDA and not a law, but it says how the Commissioner reads the law. It covers services that children are likely to use, also when they are not meant for them. A streaming site for people from 14 on is one.

- It expects a parent's consent under 13, words that young people understand, the highest privacy by default, and public profiles that are **off** by default for children and not in search engines.
- **Product:** the site does not know who is under 18, so a new channel starts out of search engines for everybody: `noindex` on its page, its player, its chat and its live picture, and not in the sitemap (`webserver/handlers/pageMetadata.go`). Profile pictures and banners always have `noindex` (`services/media/service.go`). The owner can allow it in the dashboard. Channels from before there was this choice stayed in search engines, so tell their owners about it.
- On the site itself every channel is still public and in the lists, whatever the age, and a shared link still has a preview. That part does not match the Code. **[Lawyer]**
- **You:** write down how you decided about this in the privacy impact assessment.

Source: [final report and Code](https://www.priv.gc.ca/en/privacy-topics/privacy-for-businesses/protection-of-children-for-businesses/childrens-privacy-code/children-code-final-report-2026/)

### Provinces

Quebec, Alberta and British Columbia have privacy acts of their own for the private sector. Inside those provinces they take the place of PIPEDA. If you are based in one, its act is your first one to read. **[Lawyer]**

### Quebec, Law 25

**Applies?** If you carry on an enterprise in Quebec. Whether it reaches a small site elsewhere that people in Quebec use is not clear, and a site that is not commercial can still be an enterprise. **[Lawyer]** Fines go up to $25 million or 4 % of turnover for companies, and penalties up to $50,000 for a person.

| Duty                                                                                                          | Product                                                                                                                                                                                              | You                                                                                                                                  |
| ------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------ |
| Publish the title and contact of the person in charge (s. 3.1)                                                | **Platform settings** has a field for the name or title and one for the contact. The policy shows both, in English and French. Without them it says "whoever leads it" and shows the general contact | Enter the title, such as "Privacy officer / Responsable de la protection des renseignements personnels", and an address that is read |
| Policies on keeping, destroying, roles and complaints, with a summary online (s. 3.2)                         | The privacy policy covers what is kept and how to complain                                                                                                                                           | Write one page for yourself: who does what                                                                                           |
| Privacy impact assessment for a new system (s. 3.3) and before data leaves Quebec (s. 17)                     | None                                                                                                                                                                                                 | Use the [outline](#privacy-impact-assessment-outline), with a written contract for each transfer                                     |
| Incidents: act, tell the Commission and people if serious injury is possible, keep a register (s. 3.5 to 3.8) | None                                                                                                                                                                                                 | Use the [record](#incident). The regulation asks for five years. Tick both columns, federal and Quebec                               |
| Under 14: consent of a parent or tutor (s. 4.1, 14)                                                           | Nobody under 14 may have an account, wherever they live. The age is a statement in a checkbox                                                                                                        | Delete accounts of younger children when you learn of them                                                                           |
| Say why, how, who gets it, and that it can leave Quebec, when collecting (s. 8)                               | In the policy, which is linked at sign-up                                                                                                                                                            |                                                                                                                                      |
| Highest confidentiality by default (s. 9.1)                                                                   | Search engines may not show a new channel until its owner allows it. Everything else has no privacy setting: on the site, channels are public by their nature **[Lawyer]**                           |                                                                                                                                      |
| A copy in a common, structured format (s. 27, since September 2024)                                           | **Download your data** in the settings gives a JSON file                                                                                                                                             | By hand for what the file leaves out and for people who can't sign in, see the [procedure](#privacy-request)                         |
| Stop showing or de-index something that does serious injury (s. 28.1)                                         | You can clear a profile or suspend the account. The owner of a channel can keep it out of search engines in the dashboard. Search engines take it out later                                          | Decide and answer in writing                                                                                                         |

Sources: [the act of 2021, chapter 25](https://www.publicationsduquebec.gouv.qc.ca/fileadmin/Fichiers_client/lois_et_reglements/LoisAnnuelles/en/2021/2021C25A.PDF), [act P-39.1](https://www.legisquebec.gouv.qc.ca/en/document/cs/P-39.1), [what changed, by the Commission](https://www.cai.gouv.qc.ca/protection-renseignements-personnels/sujets-et-domaines-dinteret/principaux-changements-loi-25), [regulation on incidents](https://www.legisquebec.gouv.qc.ca/en/document/cr/A-2.1,%20r.%203.1)

## Email and software: CASL

**Applies?** To messages that encourage a commercial activity. A code that somebody asked for, on a site that sells nothing, is most likely not one. Messages about an account need no consent even when they are commercial (s. 6(6)).

- **Product:** sends codes and a note about a new address (`services/accounts/email.go`, `password.go`), copyright notices to the owner of a channel and an answer to their sender (`services/copyright/letters.go`), and what you write to everybody under [**Announcements**](../guide.md#telling-everybody), with your name and contact below it. These emails have no way to unsubscribe. So use them only for what concerns the site or the accounts, such as new terms or a breach, and never for advertising.
- **You:** the day you send news or offers, you need consent first, and in each message your name, mailing address, another way to reach you, and a way to unsubscribe that works for 60 days and takes effect within 10 business days. Don't add a slogan or an offer to the emails with codes. Penalties go up to $1 million for a person and $10 million for a company.
- **Installing programs (s. 8):** cookies, HTML and JavaScript count as agreed to when somebody's conduct shows it. The site installs nothing else.

Sources: [CASL](https://laws-lois.justice.gc.ca/eng/acts/E-1.6/) (sections 1, 6, 8, 10, 11, 20), [CRTC regulations](https://laws-lois.justice.gc.ca/eng/regulations/SOR-2012-36/)

## Copyright

### Notice and notice (Copyright Act, s. 41.25 and 41.26)

**Applies?** Yes, to whoever provides storage or the connection for what others put online, commercial or not.

When a notice comes that is complete:

1. Send it to the owner of the channel by email, as soon as you can ([text](#copyright-notice)).
2. Tell the sender that you did, or why you could not.
3. Keep what shows whose channel it was for **six months** from the day you got it. If the sender goes to court and tells you within that time, for **one year** from that day.
4. Take no fee.

The price of not doing this is $5,000 to $10,000 for a notice. A notice is complete with: name and address of the sender, the work, their right in it, the address of the channel, what was done, and the date and time. A notice with an offer to settle, or a demand for money or personal information, is not valid.

You do not have to take anything down because of a notice. A host loses its protection for stored content when it **knows of a court decision** that the content infringes (s. 31.1(5)). Taking down on your own judgment is allowed by the [terms](../../web/components/platform/info/legal/terms.tsx).

- **Product** (`services/copyright`): the copyright page says all this (`web/components/platform/info/legal/copyright.tsx`) and leads to a form at `/legal/copyright-notice`, which asks for what the act asks for. [**Copyright notices**](../guide.md#copyright-notices) in the admin has every notice, the new ones first.
  - **Forward** sends the notice to the owner of the channel, makes a record of kind **Copyright**, without chat messages, until 6 months after the notice came, stores the time, and tells the sender. The sender never learns who the owner is.
  - **Can't forward** sends your reason to the sender.
  - **Court case** keeps the notice and the record for a year from the day the notice came.
  - When somebody deletes an account that a new notice is about, a record is made first, and the notice can still be forwarded.
  - Nothing is forwarded without you, and nobody checks the content for you. The site can't know whether an offer to settle is hidden in a text.
- **You:** read new notices on the day they come. If your contact is an email address, the site writes to you about them. Look whether the notice is complete and has no offer or demand, then forward it or say why not. Enter notices that come by email or post with **Enter a notice**, so that they get the same steps, and delete the email from your mailbox when the time is over.
- The site deletes a notice 6 months after it came, and at the earliest 30 days after you are done with it. The text of one that you throw out as spam is gone at once, and you owe an answer to a complete notice, so read it first. That is what the act needs for the owner of the channel. For your own defense, a claim that you did not forward a notice can come later than that. Ask whether you should keep a proof for longer, and change the privacy policy if you do. **[Lawyer]**
- The emails to the owner of the channel and to the sender are in French and English, with the language of the owner first. Your reason for not forwarding goes out as you write it, so write it in both. The notice stays as it was sent, and the form puts English labels in front of its parts, also when somebody fills it in on the French site. Ask whether that is enough. **[Lawyer]**
- A service that is mainly there to make infringement possible is itself liable (s. 27(2.3)). Act on repeated cases. **[Lawyer]**

Source: [Copyright Act](https://laws-lois.justice.gc.ca/eng/acts/C-42/)

### Music, above all DJ sets

**Applies?** Yes, and this is the largest open question for this site. **[Lawyer]**

- SOCAN collects for composers and publishers, Re:Sound for performers and labels. Tariffs are set by the Copyright Board.
- SOCAN has a tariff for **services** with content from users (22.D.2). So the site itself may have to pay, and not only the DJ. The version proposed for 2027 to 2029 has 3 % of relevant revenue and a yearly fee of $129.95 for services that are not commercial. It is a proposal, and large platforms object to it.
- Re:Sound has a proposed tariff for streaming (8) with a minimum of $1,000 a year for each channel. Whether live DJ sets on a site like this come under it could not be confirmed.
- These societies do not cover everything: putting music together with video, and copies of recordings, can need permission from publishers and labels.
- **Product:** the terms and the copyright page put the duty on the streamer. That does not free the site from its own.
- **You:** describe the site to both in writing, and keep the answer.

Sources: [Copyright Board, SOCAN](https://www.cb-cda.gc.ca/en/cases-tariffs/proposed-tariffs/socan), [Copyright Board, Re:Sound tariff 8](https://cb-cda.gc.ca/en/cases-tariffs/ongoing-cases/pending/resound-tariff-8-non-interactive-and-semi-interactive-streaming-2019-2020-2021-2022-2024-2025-2027), [Entandem, for both](https://www.entandemlicensing.com/)

## Illegal content

### Child sexual abuse material

**Applies?** Yes, to everybody who provides hosting or another internet service to the public.

1. **Don't copy, forward or look further.** Possession is a crime. Note the address of the channel, date and time.
2. **Keep a record at once,** from the menu of the account under **Accounts**. It has the person's email address, the browsers with their IP addresses, the streams with the addresses they came from, the reports and the chat messages that are still there. Chat is gone after two hours, so don't wait.
3. **Suspend** the account. That ends the stream and makes another record by itself. Don't delete the account.
4. **Report the address** to the Canadian Centre for Child Protection as soon as you can, if somebody told you where such material is (s. 2).
5. **Tell the police** as soon as you can, if you have reason to believe that your site was used for such an offence (s. 3). In writing: which offence, a description of the material and its format, how, when and at what time you found it, what other evidence you have, and whom to contact.
6. **Keep** everything related for **21 days** from the day you told them, then destroy what you would not have kept anyway, unless a court order says otherwise (s. 4). The regulations ask for a copy in a safe place that is offline. So download the record under **Records**, and put it with a copy of `data/logs` on an encrypted disk that is not connected to a network. The record on the server deletes itself after 30 days. Keep it there for longer if 21 days after your report are later than that.
7. **Tell nobody** about the report when that could harm an investigation (s. 5), not even the person.

You do not have to search for such material (s. 6). Fines go up to $1,000 for a person and $10,000 for others the first time.

**Changes soon:** chapter 19 of 2026 makes the 21 days **one year** and names one body for the police reports. Keep the record for a year from then on. That part was not in force when this was written. It starts on a day that the government sets.

Sources: [the act](https://laws-lois.justice.gc.ca/eng/acts/I-20.7/), [the regulations](https://laws-lois.justice.gc.ca/eng/regulations/SOR-2011-292/), [Cybertip.ca](https://www.cybertip.ca/en/), [what chapter 19 changed](https://www.justice.gc.ca/eng/csj-sjc/pl/c16/index.html)

### Hate, intimate images, terrorism (Criminal Code)

**Applies?** The crimes are those of the person who does it. You come into it when you know and take part, and when a judge orders you to act.

- Hate propaganda (s. 319), since July 2026 also the promotion of hatred with Nazi symbols, a noose or symbols of listed terrorist groups.
- Intimate images without consent (s. 162.1), since July 2026 also images made with software that look real, and the threat to publish them.
- Counselling terrorism (s. 83.221).
- A judge can order you to hand over a copy, take the material off and say who posted it (s. 83.223, 320.1). Police can also bring production and preservation orders.
- Civil law on intimate images differs by province. In British Columbia a tribunal can order a site to remove one, with penalties of up to $5,000 a day. Quebec has a law of its own.
- **Product:** the guidelines forbid all of it, there are reports with reasons, the urgent ones first (`services/channels/reports.go`), and a suspension takes everything off at once and keeps a [record](../guide.md#records). **History** shows for a year what you did and why. You can block networks and email domains. Channels are not recorded.
- **You:** look at reports every day. When police ask, get it in writing, check that it is a court order, and call a lawyer. Hand over the record that it asks for and no more. Give voluntarily only in an emergency. **[Lawyer]**

Sources: [Criminal Code](https://laws-lois.justice.gc.ca/eng/acts/C-46/), [Intimate Images Protection Act, BC](https://free.bcpublications.ca/civix/document/id/complete/statreg/23011)

### Defamation

**Applies?** Yes. Canada has no law that frees hosts in general. Courts have held people who run a forum or a group liable for what others wrote there, mainly when they knew and did nothing. In Quebec, a host can be liable when it learns of an illicit use and does not act promptly.

- **You:** answer every complaint quickly, and write down what you decided and why. Don't edit what people write. **[Lawyer]** for every letter from a lawyer.

Source: [Quebec act on information technology, C-1.1](https://www.legisquebec.gouv.qc.ca/en/document/cs/c-1.1), section 22

### Lawful access (chapter 34 of 2026)

**Applies?** Partly, later. It became law on 16 December 2026. New orders for information about subscribers start 180 days after that, in June 2027. The part about technical duties covers "electronic service providers", which is wide enough for this site, but most duties are for classes of "core providers" that regulations will name. None were named, and that part has no start date. A minister can also give an order to other providers. **[Lawyer]** if you get one.

Source: [the act as passed](https://www.parl.ca/DocumentViewer/en/45-1/bill/C-22/royal-assent)

## Broadcasting and the CRTC

**Applies?** Hardly. The Broadcasting Act does not apply to programs that users upload to a social media service (s. 4.1). It can apply to what you stream **yourself** on the site's own channel (s. 4.1(2)). Registration with the CRTC is for services with $10 million or more a year in broadcasting revenue in Canada, and payments start at $25 million.

- **You:** nothing now. Read it again if the site earns money, or if you stream like a station. **[Lawyer]** if in doubt whether a live site is a "social media service".

Sources: [Broadcasting Act](https://laws-lois.justice.gc.ca/eng/acts/B-9.01/), [CRTC 2023-329](https://crtc.gc.ca/eng/archive/2023/2023-329.htm), [CRTC on registration](https://crtc.gc.ca/eng/industr/modern/registr.htm)

## Terms: consumer protection

**Applies?** In Quebec a court has treated the terms of a free online service as a consumer contract (Demers v. Yahoo, 2017 QCCS 4154). In Ontario the act is about suppliers in business and contracts with payment, so a free site may be outside. **[Lawyer]**

| Not allowed or without effect                          | What the terms do (`web/components/platform/info/legal/terms.tsx`)                                      |
| ------------------------------------------------------ | ------------------------------------------------------------------------------------------------------- |
| Forced arbitration, no class actions (Ontario, Quebec) | They say that nothing makes people go to arbitration or keeps them from a class action                  |
| No liability for one's own acts (Quebec)               | The limits do not apply to consumers in Quebec, and a sentence before them says so, as the act asks for |
| Another law than that of Quebec or Canada (Quebec)     | Quebec law applies to consumers there, and a sentence says so first                                     |
| Changes without 30 days' notice in writing (Quebec)    | They promise 30 days, the old and the new text, and a way out                                           |

- **You:** when you change the terms in a way that is worse for people, **everybody has to have the email at least 30 days before**. Write it under [**Announcements**](../guide.md#telling-everybody), with the old and the new text and the day, and tick **Suspended accounts too**. Put a notice on the site as well: it is all that people without a confirmed address get. Without a mail server a notice is all you can do, and Quebec asks for one in writing that is sent to each person. **[Lawyer]**
- **Start in time.** By default the site sends 50 emails a day, because a free email plan allows few and the codes need some of them. That is 4 days for 200 people and 40 days for 2,000, and the 30 days begin when the last one is sent. A large site needs an email plan with a higher limit, or has to begin earlier.
- Keep the text, the days and the numbers of the sending. The list of who got it is deleted after 90 days.
- Ontario has passed a new Consumer Protection Act (2023). It was not in force when this was written.

Sources: [Ontario act of 2002](https://www.ontario.ca/laws/statute/02c30) (sections 7 and 8), [Ontario act of 2023](https://www.ontario.ca/laws/statute/23c23), [Quebec act](https://www.legisquebec.gouv.qc.ca/en/document/cs/P-40.1) (sections 10, 11.1, 11.2, 19, 19.1), [its change of 2009](https://www.publicationsduquebec.gouv.qc.ca/fileadmin/Fichiers_client/lois_et_reglements/LoisAnnuelles/en/2009/2009C51A.PDF)

## French in Quebec

**Applies?** If you have an establishment in Quebec, most likely yes. If not, it is debated. **[Lawyer]**

- Terms that people can only accept as they are count as a contract of adhesion. In Quebec a French version has to be given **before** anybody can choose another language. Online it is enough when the site is in French and its contract can be read in French there.
- Commercial websites have to be available in French.
- **Product:** the site and all legal pages are in French (`web/components/platform/info/legal/fr/`), and French is there before anybody signs up. Other languages show the English legal pages.
- **Product:** codes and notes about an account are in French for everybody whose account is in French, and in both languages when the server doesn't know the language (`services/accounts/texts.go`). The emails about copyright notices are always in both (`services/copyright/texts.go`). The emails to you as the operator are in English.
- **You:** what you send to everybody under **Announcements** goes out as you write it. Write it in French and in English.
- **[Lawyer]** Both versions say that the one that is better for the user counts if they differ ("c'est celle qui vous est la plus favorable qui s'applique"). Have a lawyer confirm that sentence, in the terms under "Law and disputes" and in the note above each page in every language except English.
- **You:** the French texts, also those of the emails, were written by a language model. Have a professional translator or a Quebec lawyer read them. When you change a text, change it in both languages. A test compares sections and dates, but not the meaning.
- The law that you enter under **Platform settings** is in English. The French pages translate it when it is like "the laws of Ontario, Canada", and quote it otherwise.

Sources: [duties of businesses](https://www.quebec.ca/culture/langue-francaise/exercer-droits-langue-francaise/obligations), [Charter of the French language, C-11](https://www.legisquebec.gouv.qc.ca/en/document/cs/C-11) (sections 52 and 55)

## Accessibility

**Applies?** The rule of Ontario for websites (WCAG 2.0 AA) is for organizations with 50 or more employees there. The duties to plan and report of the Accessible Canada Act don't apply below 10 employees, and only to businesses under federal law. Human rights law applies to everybody. **[Lawyer]**

- **Product:** the pages use headings, labels, landmarks and a link past the navigation. There are no captions for live streams. The pages were checked against WCAG with a tool and a keyboard, see [what was found](../accessibility.md), but not by an auditor or by people who use a screen reader.
- **You:** answer when somebody can't use something, and help them.

Sources: [O. Reg. 191/11](https://www.ontario.ca/laws/regulation/110191) (section 14), [Accessible Canada Regulations](https://laws-lois.justice.gc.ca/eng/regulations/SOR-2021-241/) (section 3)

## Business and tax (pointers only)

- A name other than your own legal name has to be registered. In Ontario that lasts five years: [register a business](https://www.ontario.ca/page/business/start/register-your-business-online). Other provinces have their own registers.
- GST/HST: a small supplier is below $30,000 in four quarters in a row. A free site has no sales. Once you sell something, [read this first](https://www.canada.ca/en/revenue-agency/services/tax/businesses/topics/gst-hst-businesses/when-register-charge).
- A company can limit what you risk yourself. Ask about that, and about insurance for media and cyber risks. **[Lawyer]**

## Bills on their way

As of 2026-12-28. None of these is law.

| Bill                                                                                  | What it would do                                                                                                                                                                                                                                           | Stage                                     |
| ------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------- |
| [C-34](https://www.parl.ca/legisinfo/en/bill/45-1/c-34), Safe Social Media Act        | Live streaming is named as social media. Services above a number of users that a regulation sets, and smaller ones that are named, would have to keep people under 16 from having accounts, act on some content within 24 hours, and publish a safety plan | Committee, House of Commons               |
| [C-36](https://www.parl.ca/legisinfo/en/bill/45-1/c-36), privacy                      | Would replace the privacy part of PIPEDA, with high penalties                                                                                                                                                                                              | Second reading, House of Commons          |
| [S-209](https://www.parl.ca/legisinfo/en/bill/45-1/s-209), age checks for pornography | Would ask commercial sites with pornography for age checks. The guidelines forbid pornography here                                                                                                                                                         | Passed the Senate, committee in the House |

## Templates

Keep these outside of the server, where only the people who need them can read them. Don't put more personal data in them than you need.

### Incident

Lost, stolen, seen or changed by somebody who should not: a hacked server, a lost backup, an email to the wrong person, an admin password in the wrong hands.

1. **Stop it.** Take the server off the network or change the passwords and keys (admin, server, email, storage). Keep the logs and a copy.
2. **Find out** what data, whose, since when, and whether somebody could read it.
3. **Judge the risk:** how sensitive is it, how likely is misuse? Email addresses with password hashes, and anything about children, weigh a lot. Write down why you decided what.
4. **If there is a real risk of significant harm,** as soon as you can: [report to the Privacy Commissioner](https://www.priv.gc.ca/en/report-a-concern/report-a-privacy-breach-at-your-organization/report-a-privacy-breach-at-your-business/), to the [Commission in Quebec](https://www.cai.gouv.qc.ca) for people there, and to the commissioner of Alberta where that act applies.
5. **Tell the people,** directly: what happened, when, which data, what you did, what they can do, and whom to ask. If it concerns everybody, use [**Announcements**](../guide.md#telling-everybody), for suspended accounts too, and raise the number of emails a day as far as your email plan allows. For a few, write yourself. People without a confirmed address only see the notice on the site.
6. **Tell others** who can reduce the harm, for example the police or your hosting company.
7. **Fill in the record,** also for a small one. Keep it at least 24 months, and 5 years for Quebec.

```text
Breach record no. ____

Found on (date, time, by whom):
Happened on, or from and until:
What happened, and the cause if known:
Which personal data:
How many people, how many of them in Quebec:
Real risk of significant harm?  yes / no     Reasons:
Reported to the Privacy Commissioner on:            Not reported because:
Reported to the Commission in Quebec on:            Not reported because:
People told on, and how:                            Not told because:
What was done to reduce the harm:
What was changed so that it does not happen again:
Written by, on:
```

### Privacy request

1. **Note the day** it came. You have **30 days**. You can take up to 30 more in some cases, but have to say so, and why, within the first 30.
2. **Check who asks:** an email from the address of the account is enough in most cases. Don't ask for a copy of an identity card. For a child, check that a parent asks.
3. **Send them to the settings first:** **Download your data** under **Security** gives most of it at once. By hand you add what the file leaves out, if they ask for it: [records](../guide.md#records) about them, the reports about their channel, and what **History** says about their account.
4. **For somebody who can't sign in,** choose **Keep a record** in the menu of the account and download it. What it doesn't have, such as follows, bans, level and points, is in a copy of the database: `channel_follows`, `channel_moderators`, `channel_bans`, `account_levels`, `account_xp_days`. Delete the record afterwards if there is no other reason for it.
5. **Take out what is about others** before you send it: who reported or banned the person, and the messages of other people. Never send passwords, tokens or keys. If there is a report to the police, ask a lawyer first.
6. **Answer in writing,** in plain words. Say who got the data and how long it is kept.
7. **To correct or delete:** do it, and say when it is gone from the backups. Don't delete what you have to keep for a copyright notice, an authority or a court. Somebody without an account can ask as well: look for their name under **Copyright notices**.
8. **If you say no,** give the reason and say that the person can complain to the Privacy Commissioner, or the authority of the province.

```text
Privacy request no. ____

Came on:                        Answer due on (30 days):
From (username), checked how:
Asks for:  copy / correction / deletion / stop showing / other
Answered on, by whom:
Refused or later, and why:
```

### Copyright notice

The site sends these texts itself, and shows them for you to send when it has no mail server (`services/copyright/texts.go`). Each email has the text in both languages, one below the other. The name and contact of the operator, the notice and the reason come once, at the end. In English, to the owner of the channel:

```text
Subject: Somebody says that your stream on [site] used their work

Hello [username],

we got the copyright notice below on [date]. It is about your channel [address]

Canadian law makes us pass it on to you. It is a claim by the sender. We did not
decide whether it is right, and we did not tell the sender who you are.

If you used the work without permission, please stop. If you think that the claim
is wrong, you don't have to answer the sender. You can tell us why, and you can ask
a lawyer. More about this: [address of the copyright page]

We have to keep a record of whose channel this is for six months from the day we got
the notice, or for a year if the sender goes to court.

Our reference: [reference]

[name and contact of the operator]

The notice, with a line in front of everything that the sender wrote:

| [the whole notice, unchanged]
```

To the sender:

```text
Subject: Your copyright notice [reference] to [site]

Hello,

on [date] we got your notice [reference] about the channel [address]

We forwarded it to the owner of the channel on [date].

We keep a record of whose channel it was for six months from the day we got your
notice. If you go to court about it, tell us within that time, and we keep the
record for a year from that day. We only say who it is when a court orders it or
the law asks for it.

[or: We could not forward it to the owner of the channel. The reason is at the end
of this email, as we wrote it.]

[The reason: ...]

[name and contact of the operator]
```

In French, to the owner of the channel:

```text
Objet : Quelqu’un affirme que son œuvre a été utilisée dans votre diffusion sur [site]

Bonjour [nom d’utilisateur],

Le [date], nous avons reçu l’avis de prétendue violation du droit d’auteur reproduit
ci-dessous. Il concerne votre chaîne [adresse]

La loi canadienne nous oblige à vous le transmettre. Il s’agit d’une allégation de
l’expéditeur. Nous n’avons pas déterminé si elle est fondée, et nous n’avons pas dit
à l’expéditeur qui vous êtes.

Si vous avez utilisé l’œuvre sans permission, veuillez cesser de le faire. Si vous
croyez que l’allégation n’est pas fondée, vous n’êtes pas obligé de répondre à
l’expéditeur. Vous pouvez nous dire pourquoi, et vous pouvez consulter un avocat. Pour
en savoir plus : [adresse de la page sur le droit d’auteur]

Nous devons conserver un registre indiquant à qui appartient cette chaîne, pendant six
mois à compter du jour où nous avons reçu l’avis, ou pendant un an si l’expéditeur
s’adresse au tribunal.

Notre référence : [référence]

[nom et contact de l’exploitant]

L’avis, avec un trait vertical devant chaque ligne écrite par l’expéditeur :

| [l’avis en entier, sans changement]
```

To the sender:

```text
Objet : Votre avis sur le droit d’auteur [référence] envoyé à [site]

Bonjour,

Le [date], nous avons reçu votre avis [référence] concernant la chaîne [adresse]

Nous l’avons transmis au propriétaire de la chaîne le [date].

Nous conservons un registre indiquant à qui appartenait la chaîne, pendant six mois à
compter du jour où nous avons reçu votre avis. Si vous vous adressez au tribunal à ce
sujet, dites-le-nous dans ce délai, et nous conserverons le registre pendant un an à
compter de ce même jour. Nous ne révélons l’identité du propriétaire que si un tribunal
l’ordonne ou si la loi l’exige.

[ou : Nous n’avons pas pu le transmettre au propriétaire de la chaîne. La raison se
trouve à la fin de ce courriel, telle que nous l’avons écrite.]

[La raison : ...]

[nom et contact de l’exploitant]
```

Good reasons are for example:

- "It does not say which right you have in the work. Section 41.25 of the Copyright Act asks for that. Please send it again with this." / « L’avis n’indique pas quel droit vous avez sur l’œuvre. L’article 41.25 de la Loi sur le droit d’auteur l’exige. Veuillez le renvoyer avec cette précision. »
- "It has an offer to settle. Section 41.25(3) of the Copyright Act does not allow that in a notice." / « L’avis contient une offre de règlement. Le paragraphe 41.25(3) de la Loi sur le droit d’auteur n’en permet pas dans un avis. »
- "There is no such channel, and we have no data about one." / « Cette chaîne n’existe pas, et nous n’avons aucun renseignement à son sujet. »

### Privacy impact assessment, outline

One or two pages are enough for a small site. Do it before you open, and again when you change a company or add something that uses data.

1. **What and why.** The site, who runs it, who is in charge of privacy, what each kind of data is for. Take the lists of the privacy policy.
2. **Where it goes.** Each company with its country, what it gets, the contract, and how it protects the data. For data that leaves Quebec: how sensitive it is, what for, the protection, and the law there.
3. **Do we need it?** For each kind of data: what happens without it?
4. **Risks.** Stolen database, admin account in the wrong hands, stalking of a streamer, children who show too much in public, a report that exposes who sent it, a record in the wrong hands, data kept in old backups.
5. **What we do about them.** For each risk: what is in place, what is missing, who does it by when.
6. **Children.** Why 14, how we learn about younger ones, what is public by default, the Children's Privacy Code.
7. **Rights.** How somebody gets a copy, a correction, a deletion.
8. **Decision.** Open, open with conditions, or wait. Name, date, next review.
