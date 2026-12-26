// All these imports are almost exclusively for the Admin.
// We should not be loading them for the main frontend UI.

// order matters!
import '../styles/variables.css';
import '../styles/globals.scss';
import '../styles/arc-tokens.css';
import '../components/arc/utilities.css';
// Pre-extracted Ant Design styles (see build-scripts/extract-antd-styles.js).
import '../styles/antd.css';
// The override sheet loads after antd.css so its equal-specificity rules win
// the cascade.
import '../styles/ant-overrides.scss';

// TODO: Move this videojs sass to the player component.
// video.js core styles first so the local overrides below win the cascade.
// This used to be a require() inside VideoJS.tsx to dodge webpack's
// global-css-outside-_app rule, but Turbopack compiles that require to a
// module reference it never emits, crashing every page that loads the
// player from a small chunk graph (the /embed/video pages).
import 'video.js/dist/video-js.css';
import '../components/video/VideoJS/VideoJS.scss';

import { AppProps } from 'next/app';
import { ReactElement, ReactNode, useEffect } from 'react';
import { NextPage } from 'next';
import { Provider } from 'jotai';
import { preferredLanguage, showLanguage, useSelectedLanguage } from '../utils/i18n';
import { AntdProvider } from '../components/theme/AntdProvider';
import { languageTag } from '../utils/format';
import { ensureLocalStorage } from '../utils/ensureLocalStorage';
import { registerServiceWorker } from '../utils/registerServiceWorker';
import { reloadAfterUpgrade } from '../utils/reloadAfterUpgrade';

if (typeof window !== 'undefined') {
  ensureLocalStorage(window);
}

export type NextPageWithLayout<P = {}, IP = P> = NextPage<P, IP> & {
  getLayout?: (page: ReactElement) => ReactNode;
};

type AppPropsWithLayout = AppProps & {
  Component: NextPageWithLayout;
};

// Fetches the texts of the visitor's language. Everything shows in English until
// they are there.
function LocaleSync() {
  const { lang } = useSelectedLanguage();
  useEffect(() => {
    showLanguage(preferredLanguage());
  }, []);
  useEffect(() => {
    // Screen readers pick their voice from this, and browsers the shapes of
    // Chinese characters.
    document.documentElement.lang = languageTag(lang);
  }, [lang]);
  return null;
}

export default function App({ Component, pageProps }: AppPropsWithLayout) {
  const layout = Component.getLayout ?? (page => page);

  // Register the production service worker (generated at build time by
  // build-scripts/generate-sw.js). Dev never registers one: a rewrite
  // serves a self-destroying worker at /sw.js instead, to clean up stale
  // production workers browsers may have pinned to a dev port.
  useEffect(() => {
    if (process.env.NODE_ENV !== 'production') return undefined;
    registerServiceWorker();
    return reloadAfterUpgrade();
  }, []);

  return (
    <>
      <LocaleSync />
      {/* The jotai Provider and the Ant Design theme bridge wrap the page layout
          too, not just the page component: layouts attached via getLayout
          (e.g. the admin's AdminLayout/MainLayout) also render antd
          components and must be inside the provider to receive the DJL Stream
          theme tokens. */}
      <Provider>
        <AntdProvider>{layout(<Component {...pageProps} />)}</AntdProvider>
      </Provider>
    </>
  );
}
