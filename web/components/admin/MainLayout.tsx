import { FC, ReactNode, useContext, useEffect, useMemo, useRef, useState } from 'react';
import Head from 'next/head';
import { useRouter } from 'next/router';
import { Alert, Drawer } from 'antd';
import {
  ArrowUpRight01Icon,
  Copy01Icon,
  Logout01Icon,
  Moon02Icon,
  PencilEdit02Icon,
  SidebarLeftIcon,
  StopCircleIcon,
  Sun03Icon,
  TextIcon,
} from '@hugeicons/core-free-icons';
import classNames from 'classnames';
import { useAtomValue } from 'jotai';
import { useTranslation } from '../../utils/useTranslation';
import { upgradeVersionAvailable } from '../../utils/apis';
import { signOut } from '../../utils/adminSession';
import { PluginsContext } from '../../utils/plugins-context';
import { Localization } from '../../types/localization';
import { ServerStatusContext } from '../../utils/server-status-context';
import { AlertMessageContext } from '../../utils/alert-message-context';
import { usePendingFeatureRequestCount } from '../../hooks/useFeatureRequests';
import { useOpenNoticeCount, useOpenReportCount } from '../../hooks/useOpenReports';
import { writeClipboard } from '../arc/lib/use-copy-feedback';
import { useToastStack } from '../arc/toast-stack/toast-stack';
import { FatalErrorStateModal } from '../modals/FatalErrorStateModal/FatalErrorStateModal';
import { textDirectionAtom, useUiTheme } from '../theme/uiTheme';
import { Icon, IconProps } from '../ui/Icon/Icon';
import { ComposeFederatedPost } from './ComposeFederatedPost';
import { Command, CommandMenu } from './shell/CommandMenu';
import { activeNavKey, buildNavigation } from './shell/navigation';
import { Sidebar } from './shell/Sidebar';
import { StreamTitleHandle } from './shell/StreamTitle';
import { streamUrl } from './shell/streamUrl';
import { TopBar } from './shell/TopBar';
import { useLeaveGuard } from './shell/useLeaveGuard';
import { useSidebarRail } from './shell/useSidebarRail';
import { useStreamEnd } from './shell/useStreamEnd';
import { SignedOutDialog } from './signin/SignedOutDialog';
import { ServerWarningBanner } from './warnings/ServerWarnings';
import styles from './MainLayout.module.scss';

export type MainLayoutProps = {
  children: ReactNode;
};

const { EndStream, Nav, Shell, SignIn } = Localization.Admin;

const MIRRORED: IconProps['icon'][] = [ArrowUpRight01Icon, Logout01Icon, SidebarLeftIcon];

export const MainLayout: FC<MainLayoutProps> = ({ children }) => {
  const { t } = useTranslation();
  const context = useContext(ServerStatusContext);
  const { serverConfig, online, broadcaster, versionNumber, error: serverError } = context || {};
  const { chatDisabled, federation, rtmpServerPort } = serverConfig;
  const { enabled: federationEnabled } = federation;

  const alertMessage = useContext(AlertMessageContext);
  // Shared with the Plugins page, so an install or uninstall there updates the
  // sidebar without a refresh.
  const { plugins } = useContext(PluginsContext);
  const pendingFeatureRequests = usePendingFeatureRequestCount(federationEnabled);
  const openReports = useOpenReportCount();
  const openNotices = useOpenNoticeCount();
  const { toast } = useToastStack();
  const [theme, setTheme] = useUiTheme();
  const direction = useAtomValue(textDirectionAtom);
  const [rail, toggleRail] = useSidebarRail();
  const guardLeave = useLeaveGuard();
  const { endStream } = useStreamEnd();

  const router = useRouter();
  const route = router?.route || '/admin';

  const [composeOpen, setComposeOpen] = useState(false);
  const [menuOpen, setMenuOpen] = useState(false);
  const [searchOpen, setSearchOpen] = useState(false);
  const [upgradeVersion, setUpgradeVersion] = useState('');
  const title = useRef<StreamTitleHandle>(null);

  useEffect(() => {
    if (versionNumber === '0.0.0') return;
    upgradeVersionAvailable(versionNumber)
      .then(version => setUpgradeVersion(version || ''))
      .catch(error => console.log('==== error', error));
  }, [versionNumber]);

  useEffect(() => {
    const onKeyDown = (event: KeyboardEvent) => {
      if ((event.metaKey || event.ctrlKey) && event.key.toLowerCase() === 'k') {
        event.preventDefault();
        setSearchOpen(open => !open);
      }
    };
    window.addEventListener('keydown', onKeyDown);
    return () => window.removeEventListener('keydown', onKeyDown);
  }, []);

  const groups = buildNavigation({
    t,
    chatDisabled,
    federationEnabled,
    pendingFeatureRequests,
    openReports,
    openNotices,
    plugins,
    upgradeVersion: `${upgradeVersion || ''}`,
  });
  const activeKey = activeNavKey(groups, route, router?.query?.id as string);
  const pageName = groups.flatMap(({ items }) => items).find(({ key }) => key === activeKey)?.label;

  const copyStreamUrl = async () => {
    const url = streamUrl(rtmpServerPort);
    try {
      await writeClipboard(url);
      toast({ type: 'success', title: t(Shell.streamUrlCopied), description: url });
    } catch {
      toast({
        type: 'error',
        title: t(Shell.copyFailed),
        description: t(Shell.copyFailedHint, { url }),
      });
    }
  };

  const leaveAdmin = () =>
    guardLeave(async () => {
      if (await signOut()) window.location.assign('/admin/login/');
      else toast({ type: 'error', title: t(SignIn.signOutFailed) });
    });

  const commands = useMemo<Command[]>(() => {
    if (!searchOpen) return [];
    const action = (
      id: string,
      labelKey: string,
      icon: Parameters<typeof Icon>[0]['icon'],
      run: () => void,
      keywords: string[] = [],
    ): Command => ({
      id,
      label: t(labelKey),
      group: t(Shell.actions),
      icon: <Icon icon={icon} mirrors={MIRRORED.includes(icon)} />,
      run,
      keywords,
    });

    return [
      ...groups.flatMap(group =>
        group.items.map(item => ({
          id: item.key,
          label: item.label,
          group: group.label,
          icon: item.icon,
          keywords: item.keywords,
          run: () => guardLeave(() => router.push(item.href)),
        })),
      ),
      {
        id: '/admin/config-social-items',
        label: t(Nav.socialLinks),
        group: t(Nav.configure),
        icon: <Icon icon={ArrowUpRight01Icon} mirrors />,
        keywords: ['social', 'handles'],
        run: () => guardLeave(() => router.push('/admin/config-social-items')),
      },
      {
        id: 'edit-title',
        label: t(Shell.editTitle),
        group: t(Shell.actions),
        icon: <Icon icon={TextIcon} />,
        keywords: ['rename'],
        run: () => title.current?.focus(),
      },
      ...(streamUrl(rtmpServerPort)
        ? [
            action('copy-url', Shell.copyStreamUrl, Copy01Icon, copyStreamUrl, [
              'rtmp',
              'obs',
              'server',
            ]),
          ]
        : []),
      ...(federationEnabled
        ? [
            action('compose', Shell.composePost, PencilEdit02Icon, () => setComposeOpen(true), [
              'fediverse',
            ]),
          ]
        : []),
      action(
        'theme',
        theme === 'dark' ? Shell.useLightTheme : Shell.useDarkTheme,
        theme === 'dark' ? Sun03Icon : Moon02Icon,
        () => setTheme(theme === 'dark' ? 'light' : 'dark'),
        ['appearance', 'mode', 'theme', 'dark', 'light'],
      ),
      action('rail', rail ? Shell.expandSidebar : Shell.collapseSidebar, SidebarLeftIcon, () =>
        toggleRail(),
      ),
      ...(broadcaster
        ? [action('end-stream', EndStream.action, StopCircleIcon, endStream, ['stop', 'offline'])]
        : []),
      action('open-page', Shell.viewPage, ArrowUpRight01Icon, () => {
        window.open('/', '_blank', 'noopener');
      }),
      action('sign-out', SignIn.signOut, Logout01Icon, leaveAdmin, ['log out', 'leave']),
    ];
    // The list is a snapshot taken when the palette opens, so results do not
    // shift under the pointer when a poll lands.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [searchOpen]);

  return (
    <div id="admin-page" className={classNames('app-container', styles.shell, { online })}>
      <Head>
        <title>{[pageName, 'DJL Stream'].filter(Boolean).join(' - ')}</title>
        <link rel="icon" href="/favicon.ico" />
      </Head>

      <a href="#admin-content" className={styles.skip}>
        {t(Shell.skipToContent)}
      </a>

      {serverError?.type === 'DJL_STREAM_SERVICE_UNREACHABLE' && (
        <FatalErrorStateModal title={t(Shell.unreachableTitle)} message={t(Shell.unreachable)} />
      )}

      <aside className={styles.aside}>
        <Sidebar groups={groups} activeKey={activeKey} rail={rail} onSignOut={leaveAdmin} />
      </aside>

      <Drawer
        open={menuOpen}
        onClose={() => setMenuOpen(false)}
        placement={direction === 'rtl' ? 'right' : 'left'}
        size={296}
        closable={false}
        aria-label={t(Nav.label)}
        styles={{ body: { padding: 0 } }}
      >
        <Sidebar
          groups={groups}
          activeKey={activeKey}
          onNavigate={() => setMenuOpen(false)}
          onSignOut={leaveAdmin}
          testId="admin-nav-menu"
        />
      </Drawer>

      <div className={styles.main}>
        <TopBar
          rail={rail}
          onToggleRail={toggleRail}
          menuOpen={menuOpen}
          onOpenMenu={() => setMenuOpen(true)}
          onOpenSearch={() => setSearchOpen(true)}
          onCompose={federationEnabled ? () => setComposeOpen(true) : undefined}
          titleRef={title}
        />

        {alertMessage.message && (
          <Alert
            title={alertMessage.message}
            afterClose={() => alertMessage.setMessage(null)}
            banner
            closable
          />
        )}

        {/* The page itself lists them all. */}
        {route !== '/admin/stream-health' && <ServerWarningBanner />}

        <main id="admin-content" className={styles.content} tabIndex={-1}>
          <div key={route} className={styles.page}>
            {children}
          </div>
        </main>

        <footer className={styles.footer}>
          <a
            href="https://github.com/Anthonysu798/djl-stream"
            target="_blank"
            rel="noopener noreferrer"
          >
            {t(Shell.about, { version: versionNumber })}
          </a>
        </footer>
      </div>

      <SignedOutDialog />
      <CommandMenu open={searchOpen} onClose={() => setSearchOpen(false)} commands={commands} />
      <ComposeFederatedPost open={composeOpen} handleClose={() => setComposeOpen(false)} />
    </div>
  );
};
