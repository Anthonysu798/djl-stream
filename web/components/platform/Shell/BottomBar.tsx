import { FC } from 'react';
import Link from 'next/link';
import { useRouter } from 'next/router';
import type { HugeiconsIconProps } from '@hugeicons/react';
import {
  DiscoverCircleIcon,
  FavouriteIcon,
  Home01Icon,
  UserCircleIcon,
  Video01Icon,
} from '@hugeicons/core-free-icons';
import { Localization, LocalizationKey } from '../../../types/localization';
import { useTranslation } from '../../../utils/useTranslation';
import { Icon } from '../../ui/Icon/Icon';
import { withNext } from '../account/nextPath';
import { useHere } from '../links';
import { useSession } from '../session';
import styles from './BottomBar.module.scss';

const { Creator, Shell } = Localization.Platform;

type Tab = {
  href: string;
  label: LocalizationKey;
  icon: HugeiconsIconProps['icon'];
  matches: RegExp;
};

const TABS: Tab[] = [
  { href: '/', label: Shell.home, icon: Home01Icon, matches: /^\/$/ },
  {
    href: '/browse',
    label: Shell.browse,
    icon: DiscoverCircleIcon,
    matches: /^\/(browse|category)/,
  },
  { href: '/following', label: Shell.following, icon: FavouriteIcon, matches: /^\/following/ },
];

// The navigation on phones.
export const BottomBar: FC = () => {
  const { t } = useTranslation();
  const { pathname } = useRouter();
  const here = useHere();
  const { account, isLive } = useSession();
  const tabs: Tab[] = [
    ...TABS,
    {
      href: '/dashboard',
      // Short, because five of them share the width of a phone.
      label: isLive ? Creator.stream : Shell.goLive,
      icon: Video01Icon,
      matches: /^\/dashboard/,
    },
    {
      href: account ? '/settings' : withNext('/signin', here),
      label: Shell.account,
      icon: UserCircleIcon,
      matches: /^\/(settings|signin|signup|level)/,
    },
  ];

  return (
    <nav className={styles.bar} aria-label={t(Shell.mainNavigation)}>
      {tabs.map(({ href, label, icon, matches }) => (
        <Link key={href} href={href} aria-current={matches.test(pathname) ? 'page' : undefined}>
          <Icon icon={icon} size={22} />
          <span>{t(label)}</span>
        </Link>
      ))}
    </nav>
  );
};
