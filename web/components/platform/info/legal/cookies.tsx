import Link from 'next/link';
import { LegalTable } from './LegalTable';
import { LegalDocument } from './types';

export const cookies: LegalDocument = {
  slug: 'cookies',
  effective: '2026-12-28',
  description: 'Everything that this site stores in your browser, and what it is for.',
  intro: ({ site }) => (
    <p>
      {site} uses no cookies for advertising or statistics, and other companies set none here. What
      it does store in your browser is on this page. It makes the site work the way you asked and is
      never used to track you, which is why the site doesn’t ask for consent.
    </p>
  ),
  sections: [
    {
      id: 'cookies',
      title: 'Cookies',
      body: () => (
        <>
          <p>
            The server sets these cookies. Scripts in your browser can’t read them. Over https, the
            names of the first two and of the last one begin with <code>__Host-</code>, which keeps
            other addresses from setting them.
          </p>
          <LegalTable
            head={['Name', 'What it is for', 'How long it lasts']}
            rows={[
              [
                <code>djl_stream_account</code>,
                'Keeps you signed in to your account',
                '30 days after your last visit, or until you sign out',
              ],
              [
                <code>djl_stream_device</code>,
                'Remembers that you signed in to your account in this browser before, so that strangers who guess at your password can’t keep you out. It holds the number of your account and signs nobody in',
                '1 year after you last signed in. It has no effect once your password changes',
              ],
              [
                <code>djl_stream_chat_token</code>,
                'Remembers who you are in the chat of the site’s own channel',
                '1 year',
              ],
              [
                <>
                  <code>djl_stream_viewer</code>, <code>djl_stream_viewer_embed</code>
                </>,
                'Remembers that you entered the password, while the site’s own channel is private',
                '30 days',
              ],
              [
                <code>djl_stream_session</code>,
                'Remembers that you signed in to the site’s own channel, if the operator installed a plugin that asks for it',
                'A day in most cases, 30 days at most',
              ],
              [
                <code>djl_stream_admin_session</code>,
                'Keeps the operator signed in to the administration. Visitors never get it',
                '8 hours after the last use, 7 days at most',
              ],
            ]}
          />
        </>
      ),
    },
    {
      id: 'storage',
      title: 'Settings in your browser',
      body: () => (
        <>
          <p>
            Your browser also remembers some choices in its local storage. They stay on your device
            until you clear the data of the site, and are not sent with every request as cookies
            are.
          </p>
          <ul>
            <li>
              the language, light or dark, whether the list of channels and the chat are open, that
              you turned off the keyboard shortcuts, and that you closed the note on the start page;
            </li>
            <li>the volume, whether the player keeps close to live, and how wide the chat is;</li>
            <li>that you said that you are 18 or older, if a stream asked for it;</li>
            <li>
              for the chat of the site’s own channel: the key that belongs to your name there;
            </li>
            <li>
              how often you opened the site’s own channel, and that it offered notifications to you,
              so that it does so only once;
            </li>
            <li>
              if you closed a notice of the site: the random number of that notice, so that you
              don’t see it again. The server never gets it.
            </li>
          </ul>
          <p>
            Until you close the tab, it also remembers how far down you were on the pages you
            visited, how well the video played, to choose a good distance to live, and which file
            was missing when it loaded a page again after an update of the site.
          </p>
        </>
      ),
    },
    {
      id: 'worker',
      title: 'Files kept for a faster start',
      body: () => (
        <p>
          The browser keeps the parts of the site that are the same for everybody, so that it opens
          faster the next time. If you turned on notifications for the site’s own channel, it can
          also show them while no page of the site is open.
        </p>
      ),
    },
    {
      id: 'control',
      title: 'How to remove them',
      body: () => (
        <p>
          You can delete all of this in the settings of your browser at any time. You are then
          signed out, and the site starts with its defaults. If your browser blocks cookies for this
          site, you can watch, but not sign in. The{' '}
          <Link href="/legal/privacy">privacy policy</Link> says which data is on our server.
        </p>
      ),
    },
  ],
};
