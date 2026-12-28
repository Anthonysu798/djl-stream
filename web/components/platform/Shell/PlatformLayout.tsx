import { FC, ReactNode, useEffect, useLayoutEffect } from 'react';
import { useRouter } from 'next/router';
import { useAtom, useSetAtom } from 'jotai';
import cn from 'classnames';
import { Localization } from '../../../types/localization';
import { platformApi } from '../../../services/platform-api';
import { textDirection } from '../../../utils/format';
import { useLanguageSettled, useSelectedLanguage } from '../../../utils/i18n';
import { useTranslation } from '../../../utils/useTranslation';
import { ToastStack, ToastStackProvider } from '../../arc/toast-stack/toast-stack';
import { textDirectionAtom, useApplyUiTheme } from '../../theme/uiTheme';
import { platformInfoAtom, useSessionKeeper } from '../session';
import { BottomBar } from './BottomBar';
import { Rail } from './Rail';
import { RouteProgress } from './RouteProgress';
import { SiteFooter } from './SiteFooter';
import { SiteNotice } from './SiteNotice';
import { TopBar } from './TopBar';
import { useScrollMemory } from './useScrollMemory';
import styles from './PlatformLayout.module.scss';

const { Toast } = Localization.Admin;
const { Shell } = Localization.Platform;

const useIsomorphicLayoutEffect = typeof window === 'undefined' ? useEffect : useLayoutEffect;

// Mirrors the site for languages that are written from right to left.
const useApplyTextDirection = () => {
  const { lang } = useSelectedLanguage();
  const isSettled = useLanguageSettled();
  const setDirection = useSetAtom(textDirectionAtom);
  const direction = textDirection(lang);
  useIsomorphicLayoutEffect(() => {
    // public/ui-boot.js has set the direction already.
    if (!isSettled) return undefined;
    document.documentElement.dir = direction;
    setDirection(direction);
    return () => {
      document.documentElement.removeAttribute('dir');
      setDirection('ltr');
    };
  }, [direction, isSettled, setDirection]);
};

// Going to another page takes away what had the focus. The keyboard and screen
// readers go on at the new page then, and not at the top of the frame.
const useFocusOnArrival = () => {
  const { events } = useRouter();
  useEffect(() => {
    const onArrival = () => {
      const { activeElement, body } = document;
      if (activeElement && activeElement !== body) return;
      document.getElementById('content')?.focus({ preventScroll: true });
    };
    events.on('routeChangeComplete', onArrival);
    return () => events.off('routeChangeComplete', onArrival);
  }, [events]);
};

export type PlatformLayoutProps = {
  children: ReactNode;
  // "plain" has no rail and no footer, for signing in and up. "wide" lets the
  // page run to the edges and brings its own footer, for a channel.
  frame?: 'default' | 'wide' | 'plain';
};

// The frame around every page of the site. Attach it with getLayout, so that it
// stays when somebody goes from page to page.
export const PlatformLayout: FC<PlatformLayoutProps> = ({ children, frame = 'default' }) => {
  useApplyUiTheme('dark');
  useApplyTextDirection();
  useScrollMemory();
  useFocusOnArrival();
  useSessionKeeper();
  const { t } = useTranslation();
  const [info, setInfo] = useAtom(platformInfoAtom);

  useEffect(() => {
    platformApi
      .getPlatformInfo()
      .then(setInfo)
      .catch(() => undefined);
  }, [setInfo]);

  return (
    <ToastStackProvider>
      <div className={styles.site}>
        <a href="#content" className={styles.skip}>
          {t(Shell.skipToContent)}
        </a>
        <SiteNotice notice={info?.notice} />
        <TopBar />
        <RouteProgress />
        <div className={styles.body}>
          {frame !== 'plain' && <Rail />}
          <main id="content" tabIndex={-1} className={cn(styles.main, styles[frame])}>
            {frame === 'default' ? (
              <>
                <div className={styles.page}>{children}</div>
                <SiteFooter />
              </>
            ) : (
              children
            )}
          </main>
        </div>
        <BottomBar />
      </div>
      <ToastStack
        label={t(Localization.Frontend.BrowserNotifyModal.title)}
        dismissLabel={t(Localization.Platform.Account.close)}
        typeLabels={{
          success: t(Localization.Platform.Creator.done),
          info: t(Toast.info),
          warning: t(Toast.warning),
          error: t(Localization.Platform.Creator.error),
          loading: t(Toast.loading),
        }}
      />
    </ToastStackProvider>
  );
};
