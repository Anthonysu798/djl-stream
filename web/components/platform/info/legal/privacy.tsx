import Link from 'next/link';
import { LegalTable } from './LegalTable';
import { LegalDocument } from './types';

export const privacy: LegalDocument = {
  slug: 'privacy',
  effective: '2026-12-24',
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
              <strong>Finding faults.</strong> The player on the site’s own channel tells the server
              how well the video plays: speed, delay and errors. The server uses it to show us
              averages.
            </li>
            <li>
              <strong>Log.</strong> The server keeps a log of faults, of streams that start and end,
              and of wrong passwords for the administration. It has the address that a stream or a
              wrong password came from. While we look for a fault, we can have it note every
              request. The log is deleted after two weeks at the latest.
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
            <li>your username, your email address and whether you confirmed it;</li>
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
              your experience points, your streak, what you earned on recent days, and which
              channels already gave you points for following them;
            </li>
            <li>reports that you send, with your name;</li>
            <li>when and why we suspended your account, if we did.</li>
          </ul>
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
          minute. If you chat on the site’s own channel without an account, it stores the names and
          the color that you get or choose there.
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
            of the program. They are only in memory while you are live.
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
              'Everybody',
              'Your username, picture, banner, description, links, level and number of followers, when your channel was created, what you say about your stream, your past streams with their viewer numbers, and your messages in chats, marked if you own or moderate the channel',
            ],
            ['Owners of channels you follow', 'That you follow, since when, and your level'],
            [
              'Owners and moderators of a channel',
              'Who moderates that channel, and who is banned from its chat, for how long and why',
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
            Where the data protection law of the EU, the UK or a similar law applies, we rely on:
          </p>
          <ul>
            <li>
              <strong>our agreement with you</strong>, for your account, your channel, chat, follows
              and levels;
            </li>
            <li>
              <strong>our legitimate interest</strong> in a site that works and is safe, for limits,
              sessions, viewer counts, logs, bans, reports and backups;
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
      body: () => (
        <>
          <p>These companies can handle data for us, if we use them for this site:</p>
          <ul>
            <li>
              the company that runs the computer on which the site is hosted, and a network in front
              of it;
            </li>
            <li>
              the company that delivers our emails, which gets your address and the text of the
              email;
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
            Some of these companies can be in another country than you. Where the law asks for
            safeguards for that, we agree on them. Write to us if you want to know which companies
            we use.
          </p>
          <p>
            We pass on data to authorities only when the law requires it, or to protect somebody
            from serious harm.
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
                'A browser that is signed in',
                'Until you sign out, or 30 days after the last visit',
              ],
              [
                'Codes that we send by email',
                'Until they are used, or about a day after they expire',
              ],
              ['Chat messages', 'About 2 hours'],
              [
                'Names in the chat of the site’s own channel, without an account',
                'Until we delete them',
              ],
              ['Reports', 'Until the account of the reporter or of the channel is deleted'],
              ['Log', 'Up to 2 weeks'],
              [
                'Backup copies of the database',
                'About a day. They can hold data that was deleted in the meantime',
              ],
            ]}
          />
          <p>
            When you delete your account, what belongs to it is deleted at once. Messages that you
            wrote in other channels lose your name and are deleted with the other messages, after
            about two hours.
          </p>
        </>
      ),
    },
    {
      id: 'rights',
      title: 'Your rights',
      body: ({ contact }) => (
        <>
          <p>
            You can see and change most of your data in your settings, and delete your account
            there. Depending on where you live, you also have the right to:
          </p>
          <ul>
            <li>get a copy of your data, also in a form that other programs can read;</li>
            <li>have wrong data corrected or data deleted;</li>
            <li>object to a use that we base on our legitimate interest, or have it restricted;</li>
            <li>complain to the data protection authority where you live.</li>
          </ul>
          <p>
            If you can’t sign in, for example because your account is suspended or you lost access
            to your email, we can delete the account for you.
          </p>
          <p>
            Write to {contact} for this. We may have to ask for proof that the account is yours,
            usually with an email from its address.
          </p>
        </>
      ),
    },
    {
      id: 'children',
      title: 'Children',
      body: ({ contact }) => (
        <p>
          The site is not for children under 13, and in some countries the age is higher. If you
          think that a younger child has an account, write to {contact}. We then delete the account.
        </p>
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
          is a risk for you, we tell you as the law asks for it.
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
      id: 'changes',
      title: 'Changes and contact',
      body: ({ operator, address, contact }) => (
        <p>
          We change this page when the site handles data in another way. The date at the top says
          since when it applies. Responsible is {operator}
          {address && `, ${address}`}. Write to {contact}.
        </p>
      ),
    },
  ],
};
