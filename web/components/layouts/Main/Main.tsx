import { useAtomValue } from 'jotai';
import { FC, useEffect, useRef } from 'react';
import dynamic from 'next/dynamic';
import Script from 'next/script';
import { ErrorBoundary } from 'react-error-boundary';
import {
  ClientConfigStore,
  ClientConfigStoreProps,
  clientConfigStateAtom,
  fatalErrorStateAtom,
} from '../../stores/ClientConfigStore';
import { Content } from '../../ui/Content/Content';
import setupNoLinkReferrer from '../../../utils/no-link-referrer';
import { openOtherSitesInNewTab } from '../../../utils/openLinksInNewTab';
import { TitleNotifier } from '../../TitleNotifier/TitleNotifier';
import { Theme } from '../../theme/Theme';
import styles from './Main.module.scss';

// Lazy loaded components

const FatalErrorStateModal = dynamic(
  () =>
    import('../../modals/FatalErrorStateModal/FatalErrorStateModal').then(
      mod => mod.FatalErrorStateModal,
    ),
  {
    ssr: false,
  },
);

export type MainProps = Pick<ClientConfigStoreProps, 'session'>;

// The channel of the server itself, with everything its owner set up in the
// admin. It is one page of the site among others, see pages/channel.tsx.
export const Main: FC<MainProps> = ({ session }) => {
  const clientConfig = useAtomValue(clientConfigStateAtom);
  const { name } = clientConfig;
  const fatalError = useAtomValue(fatalErrorStateAtom);
  const layoutRef = useRef<HTMLDivElement>(null);

  useEffect(() => {
    setupNoLinkReferrer(layoutRef.current);
  }, []);

  return (
    <>
      <ErrorBoundary
        // eslint-disable-next-line react/no-unstable-nested-components
        fallbackRender={({ error }) => (
          <FatalErrorStateModal
            title="Error"
            message={`There was an unexpected error. Please refresh the page to retry. If this error continues please file a bug with the DJL Stream project: ${error}`}
          />
        )}
      >
        <ClientConfigStore session={session} />
      </ErrorBoundary>
      <TitleNotifier name={name} />
      <Theme />
      {/*
        /customjavascript serves the admin's custom JS followed by
        every loaded plugin's manifest.scripts content (concatenated
        server-side). One <script> tag covers both.
      */}
      <Script strategy="afterInteractive" src="/customjavascript" />
      {/* What the owner and the people in the chat link to leaves the site. */}
      <div ref={layoutRef} className={styles.layout} onClickCapture={openOtherSitesInNewTab}>
        <Content />
        {fatalError && (
          <FatalErrorStateModal title={fatalError.title} message={fatalError.message} />
        )}
      </div>
    </>
  );
};
