import { useEffect, useState } from 'react';
import Head from 'next/head';
import { SignInScreen } from '../../components/admin/signin/SignInScreen';
import type { StreamState } from '../../components/admin/signin/Studio';
import { useApplyUiTheme } from '../../components/theme/uiTheme';
import { useApplyTextDirection } from '../../components/theme/useTextDirection';
import { FETCH_INTERVAL, getUnauthedData } from '../../utils/apis';
import { adminDestination } from '../../utils/adminSession';
import { useTranslation } from '../../utils/useTranslation';
import { Localization } from '../../types/localization';

export default function Login() {
  useApplyUiTheme();
  useApplyTextDirection();
  const { t } = useTranslation();
  const [stream, setStream] = useState<StreamState>();
  const [serverName, setServerName] = useState('');

  // A login plugin can keep both of these from visitors. The page works
  // without them.
  useEffect(() => {
    const refresh = () =>
      getUnauthedData('/api/status')
        .then(setStream)
        .catch(() => {});
    refresh();
    getUnauthedData('/api/config')
      .then(config => setServerName(config.name))
      .catch(() => {});
    const interval = setInterval(refresh, FETCH_INTERVAL);
    return () => clearInterval(interval);
  }, []);

  const enter = () => {
    const next = new URLSearchParams(window.location.search).get('next');
    window.location.replace(adminDestination(next));
  };

  return (
    <>
      <Head>
        <title>{`${t(Localization.Admin.SignIn.title)} | DJL Stream`}</title>
        <meta name="robots" content="noindex" />
        <link rel="icon" href="/favicon.ico" />
      </Head>
      <SignInScreen serverName={serverName} stream={stream} onSignedIn={enter} />
    </>
  );
}
