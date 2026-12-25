import { FC, ReactElement, ReactNode, useEffect } from 'react';
import Head from 'next/head';
import Link from 'next/link';
import { useRouter } from 'next/router';
import type { HugeiconsIconProps } from '@hugeicons/react';
import {
  Analytics01Icon,
  ArrowUpRight01Icon,
  BubbleChatLockIcon,
  Key01Icon,
  UserGroupIcon,
  Video01Icon,
} from '@hugeicons/core-free-icons';
import { Localization, LocalizationKey } from '../../../types/localization';
import { useTranslation } from '../../../utils/useTranslation';
import { Icon } from '../../ui/Icon/Icon';
import { ChannelLink } from '../links';
import { useRequiredAccount } from '../account/useAccountGuard';
import { useSession } from '../session';
import { PlatformLayout } from '../Shell/PlatformLayout';
import { SiteFooter } from '../Shell/SiteFooter';
import styles from './DashboardFrame.module.scss';

const { Creator, Shell } = Localization.Platform;

type Item = { href: string; label: LocalizationKey; icon: HugeiconsIconProps['icon'] };

const ITEMS: Item[] = [
  { href: '/dashboard', label: Creator.stream, icon: Video01Icon },
  { href: '/dashboard/analytics', label: Creator.analytics, icon: Analytics01Icon },
  { href: '/dashboard/community', label: Creator.community, icon: UserGroupIcon },
  { href: '/dashboard/chat', label: Creator.chat, icon: BubbleChatLockIcon },
  { href: '/dashboard/setup', label: Creator.setup, icon: Key01Icon },
];

// The navigation of the dashboard beside its pages, and above them where there
// is little room. Guests are sent to sign in and come back afterwards.
const DashboardFrame: FC<{ children: ReactNode }> = ({ children }) => {
  const { t } = useTranslation();
  const { pathname } = useRouter();
  const account = useRequiredAccount();
  const { isLive } = useSession();
  const here = ITEMS.find(({ href }) => href === pathname);

  // Brings the current page into view where the navigation scrolls.
  useEffect(() => {
    document
      .querySelector('[data-dashboard-nav] [aria-current]')
      ?.scrollIntoView?.({ block: 'nearest', inline: 'center', behavior: 'instant' });
  }, [pathname, account?.id]);

  return (
    <div className={styles.frame}>
      <Head>
        <title>{`${t(here?.label ?? Shell.dashboard)} - DJL Stream`}</title>
      </Head>
      <nav className={styles.nav} aria-label={t(Shell.dashboard)} data-dashboard-nav>
        <ul>
          {ITEMS.map(({ href, label, icon }) => (
            <li key={href}>
              <Link href={href} aria-current={href === pathname ? 'page' : undefined}>
                <Icon icon={icon} size={18} />
                <span>{t(label)}</span>
                {href === '/dashboard' && isLive && (
                  <span className={styles.live}>{t(Shell.live)}</span>
                )}
              </Link>
            </li>
          ))}
          {account && (
            <li className={styles.channel}>
              <ChannelLink handle={account.username}>
                <Icon icon={ArrowUpRight01Icon} size={18} />
                <span>{t(Creator.viewChannel)}</span>
              </ChannelLink>
            </li>
          )}
        </ul>
      </nav>
      <div className={styles.page}>
        <div className={styles.content}>{account && children}</div>
        <SiteFooter />
      </div>
    </div>
  );
};

// For getLayout, so that everything around the page stays when somebody goes
// from one page of the dashboard to the next.
export const dashboardLayout = (page: ReactElement) => (
  <PlatformLayout frame="plain">
    <DashboardFrame>{page}</DashboardFrame>
  </PlatformLayout>
);
