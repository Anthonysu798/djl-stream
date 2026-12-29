import Link from 'next/link';
import { LegalTable } from './LegalTable';
import { LegalDocument } from './types';

export const privacy: LegalDocument = {
  slug: 'privacy',
  effective: '2026-12-29',
  description: 'Which data this site keeps about you, why, for how long, and who can see it.',
  intro: ({ site, operator }) => (
    <>
      <p>
        This page says which personal data {site} handles. Responsible for it is {operator} (“we”,
        “us”).
      </p>
      <p>
        In short: the site has no advertising, no analytics service and no trackers of other
        companies. It keeps what it needs to run your account and to keep bots away. We don’t sell
        data.
      </p>
    </>
  ),
  sections: [
    {
      id: 'visitors',
      title: 'When you visit the site',
      body: () => (
        <>
          <p>
            Your browser sends your IP address and the name of the browser with every request. The
            server needs them to answer. It uses them like this:
          </p>
          <ul>
            <li>
              <strong>Counting viewers.</strong> While you watch a channel, the server remembers
              your address and browser in its memory, so that one connection can’t pretend to be
              many viewers. It forgets them about a minute after you leave. If you are signed in, it
              counts your account instead.
            </li>
            <li>
              <strong>Limits.</strong> The number of sign-ups, wrong passwords, searches and similar
              actions is limited for each address. These counts are only in memory too. They matter
              for a day at most, and are forgotten when room is needed or the server starts again.
            </li>
            <li>
              <strong>The site’s own channel.</strong> While you watch or chat there, we can see
              your address, your browser, the time you came and, if we installed a database for it,
              the country and region that the address belongs to. That database is on our server.
              Your address is not sent anywhere for it. If we block an address there, it stays on a
              list until we lift the block.
            </li>
            <li>
              <strong>Blocked networks and email services.</strong> We can keep networks and email
              domains that were used to break the rules on a list, with a note. The server compares
              your IP address and the domain of your email address with it when you sign up, change
              your email address or go live. You can watch from there all the same.
            </li>
            <li>
              <strong>Finding faults.</strong> The player on the site’s own channel tells the server
              how well the video plays: speed, delay and errors. The server uses it to show us
              averages.
            </li>
            <li>
              <strong>Log.</strong> The server keeps a log of faults, of streams that start and end,
              and of wrong passwords for the administration or for a private stream. It has the
              address that a stream came from next to the name of the channel, and the address of a
              wrong password. It can have that of a visitor when the network in front of the server
              is not set up right. While we look for a fault, we can have it note every request.
            </li>
          </ul>
        </>
      ),
    },
    {
      id: 'account',
      title: 'When you have an account',
      body: () => (
        <>
          <p>We store:</p>
          <ul>
            <li>
              your username, when you signed up, your email address and whether you confirmed it, or
              until when you have to. If you change it, also the new address until you confirm that
              one;
            </li>
            <li>
              a one-way hash of your password. We can’t read the password itself, and nobody can
              work it out from there with reasonable effort if it is a good one;
            </li>
            <li>
              your picture, banner, description and links, if you add them. Pictures are saved again
              without hidden data, such as where a photo was taken;
            </li>
            <li>the language and the look you chose;</li>
            <li>
              for every browser that is signed in: its name, the IP address it was last used from,
              and when it signed in and was last used. You see this list in your settings;
            </li>
            <li>
              which channels you follow, which you moderate, and where you are banned, why and by
              whom;
            </li>
            <li>
              your experience points, your streak, what you earned on which day, and which channels
              already gave you points for following them. Days older than a week are deleted when
              you next claim a daily reward;
            </li>
            <li>
              reports that you send, with your name and whether your email address was confirmed
              then, and reports about your channel or about messages that you wrote;
            </li>
            <li>
              which emails to everybody were meant for you, whether and when they were sent, and
              what the mail server answered;
            </li>
            <li>when and why we suspended your account, if we did.</li>
          </ul>
          <p>
            We send you emails only about your account and about the site: codes to confirm your
            address or to choose a new password, a note when your password has changed, a note to
            your old address when somebody changes it, and now and then something that everybody has
            to know, such as a change of the terms or an incident with data. We send no advertising.
            The codes and notes are in French if that is the language of your account, and in
            English if it is another one. If we don’t know the language, they are in both.
          </p>
        </>
      ),
    },
    {
      id: 'chat',
      title: 'When you chat',
      body: () => (
        <p>
          Messages are public. They are stored with your account and the time, and deleted after
          about two hours. To find spam, the server compares new messages with those of the last
          minute. When somebody reports a message, we keep a copy of it with the report: the text,
          who wrote it, when, and in which channel. If you chat on the site’s own channel without an
          account, the server stores the names and the color that you get or choose there, when you
          first came, and to about a day how long ago you were last there.
        </p>
      ),
    },
    {
      id: 'streaming',
      title: 'When you stream',
      body: () => (
        <>
          <p>
            Your video is converted and passed on to your viewers. Only the last part of a live
            stream is on the server, and it is deleted shortly after the end. Channels of users are
            not recorded.
          </p>
          <p>
            We keep the title, category, start, end and viewer numbers of your streams. From your
            broadcasting software we get technical details such as resolution, bitrate and the name
            of the program. The site uses them while you are live. The log of the program that
            converts the video can have them for longer.
          </p>
          <p>
            We store whether search engines may show your channel. You choose that in your
            dashboard. If they may not, we tell them so, also for its live picture, and leave the
            channel out of the list of pages that we give them. We ask them never to list profile
            pictures and banners on their own. Most of them follow that, but it can take weeks until
            one forgets a channel that it knew. On this site everybody can find the channel either
            way, and a link to it that somebody shares elsewhere still shows a preview with your
            name, picture and description.
          </p>
          <p>
            We also store the IP addresses that your streams came from. They are only there for the
            records in the next section.
          </p>
        </>
      ),
    },
    {
      id: 'records',
      title: 'When we suspend an account or need evidence',
      body: ({ privacyContact }) => (
        <>
          <p>
            We keep a record of an account when we suspend it, when it is deleted while it is
            suspended, has open reports or a copyright notice about it waits for us, and when we
            think that it can be needed as evidence, for example after a copyright notice. The
            record says what was known at that moment:
          </p>
          <ul>
            <li>username, email address, day of the sign-up, language, description and links;</li>
            <li>the browsers that were signed in, with their IP addresses and times;</li>
            <li>
              the channel and its streams, with their times and the IP addresses they came from;
            </li>
            <li>
              reports about the channel and about messages that the person wrote in any chat, with
              the text of the message and the name of who sent the report;
            </li>
            <li>
              the chat messages that were still there: those in the channel, also by others, and
              those that the person wrote in other channels, with the usernames. A record about
              copyright leaves them out, and reports about messages as well.
            </li>
          </ul>
          <p>
            It has no video, no pictures and no password. Only we can see it, and we only pass it on
            to somebody who has a right to it, such as the police with an order of a court. We keep
            it for 30 days, or for 6 months when it is about copyright, and longer only if the law
            or a claim needs it, each time for at most 2 more years from then. The 6 months count
            from the day a copyright notice came or, if we make the record by hand, from the day we
            make it. After that it is deleted by itself. It stays when the account is deleted. The
            site doesn’t tell you when there is one. Write to {privacyContact} to ask, and we tell
            you unless the law forbids it.
          </p>
          <p>
            We also keep a list of what we did about accounts, reports, copyright notices and
            settings. It has the time, the username, our reason or note, and our own IP address.
          </p>
        </>
      ),
    },
    {
      id: 'notices',
      title: 'When there is a copyright notice',
      body: () => (
        <>
          <p>
            If you send us a <Link href="/legal/copyright">copyright notice</Link>, with the form or
            by email, we store what is in it. That is what Canadian law asks for: your name, your
            address, your email address, the work, your right in it, the channel, and what happened
            there and when. We also store when the notice came, what became of it, and when we told
            you. The form uses your IP address only for the limits, and does not store it with the
            notice.
          </p>
          <p>
            The law makes us send the whole notice to the owner of the channel. We do that by email,
            so the owner learns your name and how to reach you. We don’t tell you who the owner is.
          </p>
          <p>
            If the notice is about your channel, we store it with your account and make a record of
            the account when we send it to you, or when the account is deleted before that. Then we
            send the notice to the email address in the record. The record has no chat messages. It
            is deleted 6 months after the notice came, or a year after that day if there is a court
            case. If the notice turns out to be spam, its text and a record that is only there
            because of it are deleted at once, and what is left of it, with the name and email
            address of the sender, after 30 days.
          </p>
          <p>
            We keep a notice for 6 months from the day it came, or for a year if the sender goes to
            court and tells us, and at least until 30 days after we have handled it. After that it
            is deleted by itself.
          </p>
        </>
      ),
    },
    {
      id: 'who-sees',
      title: 'Who can see what',
      body: () => (
        <LegalTable
          head={['Who', 'What']}
          rows={[
            [
              'Everybody, and search engines if you let them show your channel',
              'Your username, picture, banner, description, links, level and number of followers, when your channel was created, what you say about your stream, your past streams with their viewer numbers, and your messages in chats, marked if you own or moderate the channel',
            ],
            ['Owners of channels you follow', 'That you follow, since when, and your level'],
            [
              'Owners and moderators of a channel',
              'Who moderates that channel, and who is banned from its chat, for how long and why',
            ],
            [
              'The owner of a channel that your copyright notice is about',
              'The whole notice, with your name, your address and your email address',
            ],
            [
              'We',
              'Everything on this page except your password. We look at it when it is needed to run the site, to handle a report or to answer you',
            ],
          ]}
        />
      ),
    },
    {
      id: 'why',
      title: 'Why we may do this',
      body: () => (
        <>
          <p>
            We use data only for what this page says. Where the law asks for your consent, as the
            privacy laws of Canada and its provinces do, you give it when you create an account,
            fill in your profile, chat, stream or send a copyright notice after you could read this
            page. You can take it back at any time: delete what you entered, or your account.
            Without the data that an account needs, we can’t offer you one. Records, reports and
            logs are there to look into violations and for claims. As far as the law allows it, they
            stay for their time even if you take your consent back.
          </p>
          <p>
            Where the data protection law of the EU, the UK or a similar law applies, we rely on:
          </p>
          <ul>
            <li>
              <strong>our agreement with you</strong>, for your account, your channel, chat, follows
              and levels;
            </li>
            <li>
              <strong>our legitimate interest</strong> in a site that works and is safe, for limits,
              sessions, viewer counts, logs, bans, blocks, reports, copyright notices, records and
              backups;
            </li>
            <li>
              <strong>the law</strong>, when an authority or a court can require data from us.
            </li>
          </ul>
          <p>
            You don’t have to give us data to watch. Without a username, an email address and a
            password you can’t have an account. No program makes decisions about you that have legal
            effects.
          </p>
        </>
      ),
    },
    {
      id: 'others',
      title: 'Who else handles data',
      body: ({ privacyContact }) => (
        <>
          <p>These companies can handle data for us, if we use them for this site:</p>
          <ul>
            <li>
              the company that runs the computer on which the site is hosted, and a network in front
              of it;
            </li>
            <li>
              the company that delivers our emails, which gets your address and the text of the
              email and can keep them for some time;
            </li>
            <li>
              the company that stores our backup copies, if we keep any away from the server. They
              are encrypted before they get there;
            </li>
            <li>
              a storage service from which your browser loads the video. It then sees your IP
              address.
            </li>
          </ul>
          <p>
            If you turn on browser notifications for the site’s own channel, they are delivered by
            the maker of your browser. If you sign in to its chat with an account from the Fediverse
            or with your own website, the server contacts that service to check it. If you follow
            that channel from the Fediverse, it shows your name and picture from there until you
            stop.
          </p>
          <p>
            Some of these companies can be in another province or country than you, for example
            outside Quebec or Canada. The law there then applies to the data as well, and courts and
            authorities there can ask for it. Where the law asks for safeguards for that, we agree
            on them. Write to {privacyContact} if you want to know which companies we use and where
            they are.
          </p>
          <p>
            We pass on data to authorities only when the law requires it, or to protect somebody
            from serious harm. If we learn that the site was used for the sexual abuse of children,
            we tell the hotline or the police that the law names. In that case we may not be allowed
            to tell you.
          </p>
          <p>
            If somebody sends us a notice that a stream violates their copyright, we pass it on to
            the owner of the channel. We don’t tell the sender who that is unless a court orders it
            or the law asks for it.
          </p>
        </>
      ),
    },
    {
      id: 'retention',
      title: 'How long we keep it',
      body: () => (
        <>
          <LegalTable
            head={['Data', 'How long']}
            rows={[
              [
                'Account, profile, channel, follows, level, stream history',
                'Until you delete the account',
              ],
              [
                'An account whose email address was never confirmed, if you signed up while the site could send emails',
                'Until 30 days after our mail server took the first email with a code for that address, and up to about 2 days more. If a later code can’t be sent, the 30 days start again with the next one that can. They also start again if you change the address, but all of that ends after 90 days in which you had a code. The account stays if no code could be sent, if you ever streamed, if it is suspended, if you moderate a channel, or if there is a record of it, a report by you, about your channel or about a message of yours, or a copyright notice about your channel',
              ],
              [
                'A browser that is signed in',
                'Until you sign out, or 30 days after the last visit',
              ],
              [
                'Codes that we send by email',
                'Until they are used, or about a day after they expire',
              ],
              ['Chat messages', 'About 2 hours. A report and a record can keep a copy for longer'],
              [
                'Names in the chat of the site’s own channel, without an account',
                'Until 90 days after you were last there, and up to about 2 days more. If you proved there who you are, or we made you a moderator or blocked you, until we delete them',
              ],
              [
                'The IP addresses that your streams came from',
                'Until 90 days after the stream ended, or until you delete the account',
              ],
              [
                'An open report, with a copy of the message if it is about one',
                'Until we have handled it or the reported account is deleted. If it is about a message, that is the account of who wrote it, so it stays when the channel is deleted, without the name of the channel. If that account was deleted before the report, it stays until we have handled it, without the name. If you sent it and delete your account, it stays without your name, but with what you wrote and whether your email address was confirmed',
              ],
              [
                'A report that we have handled, with our note and which stream was on',
                '1 year, or until your account or the one that it is about is deleted',
              ],
              [
                'A record of an account',
                '30 days, or 6 months when it is about copyright, from the day the notice came or, if we make the record by hand, from the day we make it. Longer only if the law or a claim needs it. Also if the account is deleted. The name of who sent a report stays in it as long, even if that account is deleted',
              ],
              [
                'A copyright notice, with the name and address of who sent it and what became of it',
                '6 months from the day it came, or 1 year if there is a court case, and at least until 30 days after we have handled it. Of spam, the text goes at once and the rest after 30 days. Also if the account is deleted',
              ],
              [
                'What we did about accounts, reports, copyright notices and settings',
                '1 year, also if the account is deleted',
              ],
              ['Blocked networks and email domains, with our note', 'Until we remove them'],
              [
                'Which emails to everybody were meant for you, and what became of them',
                'Until 90 days after the sending ended, or until you delete the account',
              ],
              [
                'Bans from a chat',
                'Until they are lifted or one of the accounts is deleted. Those that ran out are deleted when the channel next bans somebody',
              ],
              [
                'A blocked address, a browser that gets notifications, and followers from the Fediverse, all for the site’s own channel',
                'Until we lift the block, you turn the notifications off, or the follower stops',
              ],
              [
                'What we could not deliver to the server of such a follower',
                'Until about 30 days after we gave up',
              ],
              [
                'Log',
                'The file of a day is deleted after about a week. The newest 500 lines stay in memory until new ones replace them or the server restarts. The log of the program that converts video, and a copy of the log that the system of the server can make, can go back further. Ask us how far',
              ],
              [
                'Backup copies of the database',
                'About a day on the server. A copy from before an update stays until we know that the update works, usually a few days. Encrypted copies elsewhere, if we keep any, up to about 30 days. All of them can hold data that was deleted in the meantime',
              ],
              [
                'What else the law tells us to keep: what we reported to the police, and our notes about security incidents',
                'As long as the law says. We keep this in a record or in notes of our own, also if you delete your account in the meantime',
              ],
            ]}
          />
          <p>
            For accounts that were never confirmed and for names without an account, only the time
            counts in which the server is on.
          </p>
          <p>
            When you delete your account, what belongs to it is deleted at once, except for what
            stays longer according to this table: records, copyright notices, an open report without
            your name, what we did about the account, logs and backups. Messages that you wrote in
            other channels lose your name and are deleted with the other messages, after about two
            hours. If somebody reports one of them in that time, the report keeps a copy without
            your name. For up to 2 days an entry stays that says that there was an account: a number
            that is made up, the time it was created and deleted, and a color. It has no name or
            address.
          </p>
          <p>
            While an account is suspended, its pictures are not shown. A browser or a network in
            front of our server can still have one for up to an hour.
          </p>
        </>
      ),
    },
    {
      id: 'rights',
      title: 'Your rights',
      body: ({ privacyContact }) => (
        <>
          <p>
            You can see and change most of your data in your settings, and delete your account
            there. Depending on where you live, you also have the right to:
          </p>
          <ul>
            <li>know what we have about you, where we got it and who we gave it to;</li>
            <li>
              get a copy of your data, also in a form that other programs can read. For this there
              is “Download your data” under Security in your settings;
            </li>
            <li>have wrong data corrected or data deleted;</li>
            <li>take back your consent;</li>
            <li>
              have us stop showing something about you, or keep search engines from finding it, if
              it does you serious harm or breaks the law. For your channel you can do the second
              yourself in your dashboard;
            </li>
            <li>object to a use that we base on our legitimate interest, or have it restricted;</li>
            <li>
              complain to the authority where you live. In Canada that is the{' '}
              <a href="https://www.priv.gc.ca">Privacy Commissioner of Canada</a>, in Quebec the{' '}
              <a href="https://www.cai.gouv.qc.ca">Commission d’accès à l’information</a>, and
              Alberta and British Columbia have a commissioner of their own.
            </li>
          </ul>
          <p>
            The download is a JSON file, and you can get it up to 3 times an hour. It leaves out
            what would let others into your account: passwords, tokens and your stream key. It also
            doesn’t have who decided about a ban, reports about your channel or your messages,
            copyright notices about your channel, records, or our list of what we did. Of a report
            that you sent about a message, it has the message, unless that was already hidden when
            you sent it. Write to us about what is missing. We can’t always give you all of it, for
            example when it would expose somebody else.
          </p>
          <p>
            If you can’t sign in, for example because your account is suspended or you lost access
            to your email, we can give you a copy or delete the account for you.
          </p>
          <p>
            Write to {privacyContact} for this. We may have to ask for proof that the account is
            yours, usually with an email from its address. We answer within 30 days, at no cost. If
            we need longer or have to say no, we tell you why within that time, and what you can do
            about it.
          </p>
        </>
      ),
    },
    {
      id: 'children',
      title: 'Children',
      body: ({ privacyContact }) => (
        <>
          <p>
            The site is not for children under 14, and in some places the age is higher. If you
            think that a younger child has an account, write to {privacyContact}. We then delete the
            account.
          </p>
          <p>
            Channels, profiles and chats are public for everybody, whatever their age. There is no
            way to make yours private, and we don’t know who is under 18. That is why we ask search
            engines not to show a new channel until its owner allows it in the dashboard. Channels
            from before there was this choice are shown until their owner turns it off. If you are
            under 18, leave it off, don’t use your real name, and don’t show or write where you live
            or which school you go to. Your parents can write to us about your account.
          </p>
        </>
      ),
    },
    {
      id: 'security',
      title: 'How we protect data',
      body: () => (
        <p>
          Passwords, sign-ins and codes are only stored as hashes. Your stream key is stored in a
          way that lets us show it to you, so replace it if somebody saw it. So is the key that
          connects a browser to the chat, which ends when you sign out. The number of wrong
          passwords is limited. No system is perfectly safe: if something happens to your data that
          is a risk of serious harm for you, we tell you and the authority as the law asks for it,
          as soon as we can.
        </p>
      ),
    },
    {
      id: 'cookies',
      title: 'Cookies',
      body: () => (
        <p>
          The site only stores on your device what it needs to work. The page about{' '}
          <Link href="/legal/cookies">cookies</Link> lists all of it.
        </p>
      ),
    },
    {
      id: 'responsible',
      title: 'Who is responsible',
      body: ({ operator, address, privacyPerson, privacyContact }) => (
        <p>
          Responsible is {operator}
          {address && `, ${address}`}.{' '}
          {privacyPerson
            ? `In charge of protecting personal data: ${privacyPerson}.`
            : 'The person in charge of protecting personal data is whoever leads it: the owner or, in a company, its head.'}{' '}
          Write to {privacyContact} with a question, a request or a complaint about your data.
        </p>
      ),
    },
    {
      id: 'changes',
      title: 'Changes',
      body: () => (
        <p>
          We change this page when the site handles data in another way. The date at the top says
          since when it applies. If we want to use data that we already have for something new, we
          ask you first where the law says so.
        </p>
      ),
    },
  ],
};
