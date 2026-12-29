import { useEffect, useState } from 'react';
import Head from 'next/head';
import { ConsentScreen } from '../../components/admin/authorize/ConsentScreen';
import { SignedOutDialog } from '../../components/admin/signin/SignedOutDialog';
import { useApplyUiTheme } from '../../components/theme/uiTheme';
import { useApplyTextDirection } from '../../components/theme/useTextDirection';
import { fetchData, INDIEAUTH_ANSWER, SERVER_CONFIG } from '../../utils/apis';
import { AuthorizeRequest, readAuthorizeRequest } from '../../utils/authorizeRequest';

export default function Authorize() {
  useApplyUiTheme();
  useApplyTextDirection();
  // Undefined until the address has been read, which only the browser can do.
  const [request, setRequest] = useState<AuthorizeRequest | null>();
  const [loadFailed, setLoadFailed] = useState(false);
  const [server, setServer] = useState<{ name: string; url: string }>();

  useEffect(() => {
    setRequest(readAuthorizeRequest(window.location.search));
    fetchData(SERVER_CONFIG)
      .then(({ instanceDetails, yp }) =>
        setServer({ name: instanceDetails.name, url: yp.instanceUrl }),
      )
      .catch(() => setLoadFailed(true));
  }, []);

  const answer = async (allow: boolean) => {
    const { clientId, redirectUri, codeChallenge, state, me } = request;
    const { redirect } = await fetchData(INDIEAUTH_ANSWER, {
      method: 'POST',
      data: { clientId, redirectUri, codeChallenge, state, me, allow },
    });
    window.location.assign(redirect);
  };

  return (
    <>
      <Head>
        <title>DJL Stream</title>
        <meta name="robots" content="noindex" />
        <link rel="icon" href="/favicon.ico" />
      </Head>
      {request !== undefined && (
        <ConsentScreen
          request={request}
          serverName={server?.name ?? ''}
          serverUrl={server?.url}
          loadFailed={loadFailed}
          onAnswer={answer}
        />
      )}
      <SignedOutDialog />
    </>
  );
}
