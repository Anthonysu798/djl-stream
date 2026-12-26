import { ReactElement } from 'react';
import Head from 'next/head';
import { HomePage } from '../components/platform/discover/HomePage/HomePage';
import { PageHead } from '../components/platform/info/PageHead';
import { usePlatformInfo } from '../components/platform/session';
import { PlatformLayout } from '../components/platform/Shell/PlatformLayout';
import { serverName } from '../components/ServerRendered/serverName';
import { ServerRenderedHydration } from '../components/ServerRendered/ServerRenderedHydration';
import { Noscript } from '../components/ui/Noscript/Noscript';

const isProduction = process.env.NODE_ENV === 'production';

export default function Home() {
  const info = usePlatformInfo();
  // Only the exported page goes through the server's template.
  const filledIn = isProduction
    ? serverName(typeof window === 'undefined' ? undefined : (window as object))
    : undefined;
  const name = info?.name || filledIn;
  return (
    <>
      <PageHead />
      <Head>
        {name && <title key="title">{name}</title>}
        {name && <meta key="og:site_name" property="og:site_name" content={name} />}
        {name && <meta key="og:title" property="og:title" content={name} />}
        {isProduction && <ServerRenderedHydration />}
        {/* Other sites find the sign-in with this server's address here. */}
        <link rel="authorization_endpoint" href="/api/auth/provider/indieauth" />
      </Head>
      <HomePage />
      <Noscript />
    </>
  );
}

Home.getLayout = function getLayout(page: ReactElement) {
  return <PlatformLayout>{page}</PlatformLayout>;
};
