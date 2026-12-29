import Link from 'next/link';
import { LegalDocument } from './types';

export const copyright: LegalDocument = {
  slug: 'copyright',
  effective: '2026-12-28',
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
          You need an account for this. A report is only for us: we don’t pass it on. If you want
          the owner of the channel to get your claim, send a notice as described below.
        </p>
      ),
    },
    {
      id: 'notice',
      title: 'What a notice has to say',
      body: ({ contact }) => (
        <>
          <p>
            Use <Link href="/legal/copyright-notice">the form</Link>, for which you don’t need an
            account, or write to {contact}. A notice needs:
          </p>
          <ol>
            <li>
              your name, your address and how else to reach you, and for whom you act if it is not
              you;
            </li>
            <li>which work it is about, with a link to the original if there is one;</li>
            <li>which right you have in it, for example that you own the copyright;</li>
            <li>the address of the channel;</li>
            <li>what was done with the work there that you did not allow;</li>
            <li>
              the date and time of the stream with its time zone, since the channels here are not
              recorded.
            </li>
          </ol>
          <p>
            Leave out offers to settle, demands for money or for personal data, and links to them.
            Under Canadian law, a notice with any of these is not valid, and we don’t pass it on.
          </p>
          <p>
            If you act under the law of the United States, write to us instead of using the form,
            and add a statement that you believe in good faith that the use is not allowed by the
            owner, an agent or the law; a statement that the notice is correct and, under penalty of
            perjury, that you may act for the owner; and your signature. Your typed name is enough.
          </p>
          <p>
            Consider whether the use may be allowed, for example as criticism, news, teaching or
            parody. Whoever knowingly sends a false notice can be liable for the damage where the
            law says so.
          </p>
        </>
      ),
    },
    {
      id: 'action',
      title: 'What we do with a notice',
      body: () => (
        <>
          <p>
            When a notice has everything in the list above, we send it on to the owner of the
            channel as soon as we can, and tell you that we did. If we can’t, we tell you why. This
            is free. The owner sees the whole notice, with your name and address.
          </p>
          <p>
            We also keep a record of whose channel it was, for six months from the day we got the
            notice. If you go to court about it and tell us within that time, we keep it for a year
            from that day. We only say who it is when a court orders it or the law asks for it. The
            notice itself is deleted after the same time.
          </p>
          <p>
            A notice is a claim and not a judgment. We look at it ourselves as well. When it
            convinces us, we ask the owner to stop, or suspend the account, which ends the stream
            and takes the channel with its pictures and texts off the site at once. We follow the
            order of a court.
          </p>
        </>
      ),
    },
    {
      id: 'counter',
      title: 'If you got a notice',
      body: ({ contact }) => (
        <>
          <p>
            A notice that we passed on to you says what somebody claims. It does not mean that a
            court agreed, and you don’t have to answer it. If the claim is right, stop using the
            work. If you are not sure, ask a lawyer.
          </p>
          <p>
            If we asked you to remove something or suspended your account, and you had the right to
            use the work, write to {contact}. Say what it was about, where it was, and why you may
            use it, for example a license, a permission, your own authorship or an exception in the
            law. We look at it again and restore the account if we were wrong.
          </p>
          <p>
            If the notice came under the law of the United States, also add your name, address and
            telephone number, a statement under penalty of perjury that you believe in good faith
            that we acted by mistake, your agreement that a court at your place of residence can
            decide, and your signature. We pass that on to the person who sent the notice, and can
            allow the content again if they don’t go to court within 14 business days.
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
          not to broadcast. DJ sets need permission for the compositions and for the recordings,
          often from different societies. In Canada, SOCAN stands for composers and publishers, and
          Re:Sound for performers and labels. Ask before you go live what you need, because the
          rights in your stream are your responsibility, as the{' '}
          <Link href="/legal/terms#your-content">terms</Link> say.
        </p>
      ),
    },
  ],
};
