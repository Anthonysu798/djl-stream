import Link from 'next/link';
import { LegalDocument } from './types';

export const copyright: LegalDocument = {
  slug: 'copyright',
  effective: '2026-12-24',
  description: 'How to tell us that a stream uses your work without permission, and what we do.',
  intro: ({ site }) => (
    <p>
      People may only stream on {site} what they made or have permission for. If your work is used
      here without permission, tell us, and we look into it.
    </p>
  ),
  sections: [
    {
      id: 'quick',
      title: 'While a stream is live',
      body: () => (
        <p>
          The quickest way is a report: open the channel, choose Report channel and then the reason
          “Uses the work of others without permission”. Say which work it is and that it is yours.
          You need an account for this. Please also send a notice as described below if you want us
          to act on the law that applies to you.
        </p>
      ),
    },
    {
      id: 'notice',
      title: 'What a notice has to say',
      body: ({ contact }) => (
        <>
          <p>Write to {contact} and include:</p>
          <ol>
            <li>your name, address and email address, and for whom you act if it is not you;</li>
            <li>which work it is about, with a link to the original if there is one;</li>
            <li>
              the address of the channel, and the date and time of the stream with its time zone,
              since the channels here are not recorded;
            </li>
            <li>
              a statement that you believe in good faith that the use is not allowed by the owner,
              an agent or the law;
            </li>
            <li>
              a statement that the notice is correct and, under penalty of perjury where the law
              provides for it, that you own the rights or act for the owner;
            </li>
            <li>your signature. Your typed name is enough.</li>
          </ol>
          <p>
            Consider whether the use may be allowed, for example as a quotation, criticism or
            parody. Whoever knowingly sends a false notice can be liable for the damage.
          </p>
        </>
      ),
    },
    {
      id: 'action',
      title: 'What we do',
      body: () => (
        <p>
          If the notice is complete and convincing, we ask the owner of the channel to remove what
          it is about, or suspend the account. A suspension ends the stream and takes the channel
          with its pictures and texts off the site at once. We tell the owner which work it was
          about and can pass on your notice, so that they can respond. Leave out what they should
          not see.
        </p>
      ),
    },
    {
      id: 'counter',
      title: 'If you think it was a mistake',
      body: ({ contact }) => (
        <>
          <p>
            If we asked you to remove something or suspended your account, and you had the right to
            use the work, write to {contact} with:
          </p>
          <ol>
            <li>your name, address and email address;</li>
            <li>what it was about and where it was;</li>
            <li>why you may use it, for example a license, a permission or your own authorship;</li>
            <li>
              a statement, under penalty of perjury where the law provides for it, that you believe
              in good faith that we acted by mistake;
            </li>
            <li>
              your agreement that a court at your place of residence can decide about the matter;
            </li>
            <li>your signature. Your typed name is enough.</li>
          </ol>
          <p>
            We pass this on to the person who sent the notice. If they don’t go to court within 14
            days, we can allow the content again and restore the account.
          </p>
        </>
      ),
    },
    {
      id: 'repeat',
      title: 'Repeated violations',
      body: () => (
        <p>
          We suspend accounts that violate the rights of others again and again. Notices that turned
          out to be wrong don’t count.
        </p>
      ),
    },
    {
      id: 'music',
      title: 'Music in streams',
      body: () => (
        <p>
          A subscription to a music service or a record that you bought allows you to listen, but
          not to broadcast. DJ sets need permission for the recordings and the compositions, often
          from a collecting society in your country. Asking about that before you go live is your
          responsibility, as the <Link href="/legal/terms#your-content">terms</Link> say.
        </p>
      ),
    },
  ],
};
