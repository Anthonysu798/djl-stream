import { useEffect, useState } from 'react';
import Head from 'next/head';
import { PrivateNotice, PrivateScreen } from '../components/private/PrivateScreen';
import { FETCH_INTERVAL } from '../utils/apis';
import {
  getAccess,
  isEmbedded,
  privateDestination,
  signInToStream,
  StreamAccess,
  takeGuestKey,
} from '../utils/privateStream';
import { useTranslation } from '../utils/useTranslation';
import { Localization } from '../types/localization';

const enter = () => {
  const next = new URLSearchParams(window.location.search).get('next');
  window.location.replace(privateDestination(next));
};

const mayWatch = (access: StreamAccess) => !access.private || access.signedIn;

export default function Private() {
  const { t } = useTranslation();
  // Undefined until there is something to show.
  const [access, setAccess] = useState<StreamAccess>();
  const [notice, setNotice] = useState<PrivateNotice>();

  // The right password is of no use to a browser that refuses the cookie, as
  // some do inside another website.
  const enterIfRemembered = async () => {
    const latest = await getAccess();
    if (mayWatch(latest)) {
      enter();
      // Keeps the form busy until the page is gone.
      await new Promise(() => {});
    }
    setAccess(latest);
    setNotice('notRemembered');
  };

  useEffect(() => {
    const guestKey = takeGuestKey();
    const start = async () => {
      const first = await getAccess();
      if (mayWatch(first)) {
        enter();
        return;
      }
      if (guestKey) {
        const result = await signInToStream({ guestKey });
        if (result === 'ok') {
          await enterIfRemembered();
          return;
        }
        if (result === 'wrong') setNotice('linkEnded');
      }
      setAccess(first);
    };
    start().catch(() => setAccess({ private: true, signedIn: false }));
  }, []);

  // Only there when visitors may know it.
  const showsLiveState = access?.online !== undefined;
  useEffect(() => {
    if (!showsLiveState) return undefined;
    const refresh = () =>
      getAccess()
        .then(setAccess)
        .catch(() => {});
    const interval = setInterval(refresh, FETCH_INTERVAL);
    return () => clearInterval(interval);
  }, [showsLiveState]);

  const submit = async (password: string) => {
    setNotice(undefined);
    const result = await signInToStream({ password });
    if (result !== 'ok') return result;
    try {
      await enterIfRemembered();
      return result;
    } catch {
      return 'unreachable';
    }
  };

  return (
    <>
      <Head>
        <title>{access?.name || t(Localization.Frontend.Private.title)}</title>
        <meta name="robots" content="noindex" />
        <meta name="referrer" content="no-referrer" />
        <link rel="icon" href="/favicon.ico" />
      </Head>
      {access && (
        <PrivateScreen
          serverName={access.name ?? ''}
          online={access.online}
          notice={notice}
          embedded={isEmbedded()}
          onSubmit={submit}
        />
      )}
    </>
  );
}
