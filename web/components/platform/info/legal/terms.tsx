import Link from 'next/link';
import { LegalDocument } from './types';

export const terms: LegalDocument = {
  slug: 'terms',
  effective: '2026-12-28',
  description: 'What you agree to when you watch, chat or stream on this site.',
  intro: ({ site, operator }) => (
    <p>
      {site} is a website for live video. It is run by {operator} (“we”, “us”). These terms are the
      agreement between you and us. By using the site you accept them. If you don’t, please don’t
      use the site.
    </p>
  ),
  sections: [
    {
      id: 'age',
      title: 'Who can use the site',
      body: () => (
        <>
          <p>
            You have to be at least 14 years old to have an account. If the law where you live asks
            for a higher age to agree to a service like this one, that age applies.
          </p>
          <p>
            If you are not an adult where you live, read these terms with a parent or guardian
            before you sign up, and only sign up if they agree. We ask you to do this, but we don’t
            check it, and we don’t check your age. Parents who agree should know what their child
            does here: channels and chats are public.
          </p>
        </>
      ),
    },
    {
      id: 'account',
      title: 'Your account',
      body: () => (
        <>
          <p>
            Anybody can watch without an account. To follow channels, write in their chats or
            stream, you need one. When you sign up:
          </p>
          <ul>
            <li>
              use an email address that is yours, because it is the way back into your account;
            </li>
            <li>choose a username that does not pretend to be somebody else;</li>
            <li>keep your password and your stream key to yourself.</li>
          </ul>
          <p>
            You are responsible for what happens through your account. If you think that somebody
            else got in, change your password, which signs out every other browser, and replace your
            stream key.
          </p>
          <p>Accounts are for people. Don’t create them with a script, and don’t sell them.</p>
        </>
      ),
    },
    {
      id: 'your-content',
      title: 'What you stream and write',
      body: () => (
        <>
          <p>
            Your streams, messages, pictures and profile remain yours. You allow us to receive,
            store, convert, copy and show them, worldwide and free of charge, as far as it takes to
            run the site. This covers, for example, making smaller versions of your video for slow
            connections and a preview picture of your live stream. The permission ends when the
            content is deleted from the site.
          </p>
          <p>You promise that you may give us this permission. In particular:</p>
          <ul>
            <li>
              you have the rights to everything in your stream, including music, films, games and
              sports that others made;
            </li>
            <li>
              people who can be recognized in your stream agree to that where the law asks for it;
            </li>
            <li>
              what you say about others is not defamation, and does not break a promise or an order
              of a court to keep something secret;
            </li>
            <li>
              your content follows the law and the{' '}
              <Link href="/legal/guidelines">community guidelines</Link>.
            </li>
          </ul>
          <p>
            The site does not keep recordings of the channels of its users. Viewers can still record
            what they see, and we can’t prevent that.
          </p>
        </>
      ),
    },
    {
      id: 'rules',
      title: 'What is not allowed',
      body: () => (
        <>
          <p>
            The <Link href="/legal/guidelines">community guidelines</Link> are part of these terms.
            You also may not:
          </p>
          <ul>
            <li>break the law with the site or help others to do so;</li>
            <li>raise viewer numbers, followers or levels with scripts or bought accounts;</li>
            <li>get around a ban, a suspension or a limit, for example with another account;</li>
            <li>attack the site, look for a way into it without our permission, or overload it;</li>
            <li>collect data about people who use the site.</li>
          </ul>
          <p>
            Players, overlays and other programs that use the public interface of the site are fine
            as long as they keep to its limits.
          </p>
        </>
      ),
    },
    {
      id: 'channels',
      title: 'Channels and their owners',
      body: () => (
        <>
          <p>
            The owner of a channel decides who moderates its chat and who can write there. A ban
            from a chat is a decision of that channel and not of ours.
          </p>
          <p>
            Streams and messages come from the people who make them. We don’t check them before they
            are shown, and they don’t express our opinion. If something here is against the law or
            violates your rights, <Link href="/legal/guidelines#report">tell us</Link>. We look at
            it once we know about it.
          </p>
          <p>
            Levels, experience points and streaks are a game. They have no value in money and can’t
            be sold or passed on. We may change how they work.
          </p>
        </>
      ),
    },
    {
      id: 'measures',
      title: 'What we do when somebody breaks the rules',
      body: ({ contact }) => (
        <>
          <p>
            We can ask you to change something, suspend your account for some time or for good, and
            delete it. A suspension ends the stream at once. While it lasts, nobody can sign in with
            the account and its channel is not shown. We choose what is proportionate and look at
            how serious it was, whether it happened before and whether it was on purpose.
          </p>
          <p>
            We can also block networks and email domains, so that nobody signs up or goes live from
            there, and keep a <Link href="/legal/privacy#records">record</Link> of an account for a
            limited time.
          </p>
          <p>
            If you think that we were wrong, write to {contact} and explain why. Somebody will look
            at the decision again.
          </p>
        </>
      ),
    },
    {
      id: 'ending',
      title: 'Leaving, and the end of the service',
      body: () => (
        <>
          <p>
            You can delete your account in your settings at any time and without giving a reason.
            The <Link href="/legal/privacy#retention">privacy policy</Link> says what is deleted and
            when.
          </p>
          <p>
            We may change the site, limit how many channels can be live at once, or close the site.
            If we close it, we say so here in good time where we can, so that you can copy what you
            want to keep.
          </p>
        </>
      ),
    },
    {
      id: 'price',
      title: 'Price',
      body: () => (
        <p>
          The site is free. Nothing is sold here: there are no subscriptions, no paid features and
          no payments between users.
        </p>
      ),
    },
    {
      id: 'warranty',
      title: 'No promise that everything always works',
      body: () => (
        <p>
          We take care of the site, but we offer it as it is. It can have faults, be interrupted or
          lose data. Don’t rely on it where a failure would do harm, and keep your own copy of
          anything that matters to you. Rights that the law gives you and that can’t be excluded,
          for example as a consumer, stay as they are.
        </p>
      ),
    },
    {
      id: 'liability',
      title: 'Liability',
      body: () => (
        <>
          <p>
            <strong>
              If you are a consumer in Quebec, the next two paragraphs do not apply to you.
            </strong>
          </p>
          <p>
            As far as the law allows, we are not liable for indirect damage, lost profit or lost
            data, or for what users of the site do or say.
          </p>
          <p>
            If somebody makes a claim against us because of what you streamed, wrote or did here in
            breach of these terms, you cover the reasonable costs, as far as you are responsible for
            the breach.
          </p>
          <p>
            Nothing in these terms limits liability for intent or gross negligence, for injury to
            life, body or health, or in any other case in which the law does not allow it.
          </p>
        </>
      ),
    },
    {
      id: 'changes',
      title: 'Changes to these terms',
      body: () => (
        <>
          <p>
            We may change what these terms say about accounts, content, the rules, channels, levels,
            what we do about violations, and how the site works, for example when the site or the
            law changes. The date at the top says since when they apply.
          </p>
          <p>
            If a change gives you more duties or us fewer, we write to everybody with an account at
            least 30 days before it applies: with an email to the address that you confirmed, and
            with a notice on the site for those who have not confirmed one. We then show the old and
            the new text and say from when the new one counts. If you don’t agree, you can delete
            your account, at no cost, until 30 days after that day. A change that we don’t announce
            like this does not count against you where the law asks for it.
          </p>
        </>
      ),
    },
    {
      id: 'law',
      title: 'Law and disputes',
      body: ({ law, contact }) => (
        <>
          <p>
            <strong>
              If you are a consumer in Quebec, the law of Quebec applies to these terms, and not the
              law in the next sentence.
            </strong>{' '}
            These terms are governed by {law}. If you are a consumer, you also keep the protection
            of the law of the province or country where you live, and can go to court there.
          </p>
          <p>
            Nothing here makes you go to arbitration, or keeps you from starting or joining a class
            action.
          </p>
          <p>
            If one part of these terms is not valid, the rest still applies. Please write to{' '}
            {contact} first. Most problems can be solved without a court.
          </p>
          <p>
            These terms and the other legal pages are in English and in French. If the two versions
            differ, the one that is better for you counts.
          </p>
        </>
      ),
    },
    {
      id: 'contact',
      title: 'Contact',
      body: ({ operator, address, contact }) => (
        <p>
          The site is run by {operator}
          {address && `, ${address}`}. Write to {contact}.
        </p>
      ),
    },
  ],
};
