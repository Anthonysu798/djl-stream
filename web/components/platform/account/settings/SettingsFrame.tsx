import { FC, ReactNode, useEffect, useId, useRef } from 'react';
import Link from 'next/link';
import { useRouter } from 'next/router';
import { SquareLock02Icon, SlidersHorizontalIcon, UserIcon } from '@hugeicons/core-free-icons';
import { Localization } from '../../../../types/localization';
import { useTranslation } from '../../../../utils/useTranslation';
import { Icon } from '../../../ui/Icon/Icon';
import { PageHead } from '../../info/PageHead';
import { useRequiredAccount } from '../useAccountGuard';
import styles from './SettingsFrame.module.scss';

const { Account } = Localization.Platform;

const PAGES = [
  { href: '/settings', label: Account.profile, icon: UserIcon },
  { href: '/settings/security', label: Account.security, icon: SquareLock02Icon },
  { href: '/settings/preferences', label: Account.preferences, icon: SlidersHorizontalIcon },
];

// The pages of settings, with the way between them.
export const SettingsFrame: FC<{ children: ReactNode }> = ({ children }) => {
  const { t } = useTranslation();
  const { pathname } = useRouter();
  const account = useRequiredAccount();
  const page = PAGES.find(({ href }) => href === pathname);
  const nav = useRef<HTMLElement>(null);

  // With long names the current page can be past the edge of a phone.
  useEffect(() => {
    const current = nav.current.querySelector<HTMLElement>('[aria-current]');
    if (current) {
      const { left, width } = nav.current.getBoundingClientRect();
      const link = current.getBoundingClientRect();
      nav.current.scrollLeft += link.left + link.width / 2 - (left + width / 2);
    }
  }, [pathname]);

  return (
    <div className={styles.page}>
      <PageHead title={t(page?.label ?? Account.settings)} isPrivate />
      <div className={styles.frame}>
        <h1>{t(Account.settings)}</h1>
        <nav ref={nav} aria-label={t(Account.settings)}>
          {PAGES.map(({ href, label, icon }) => (
            <Link key={href} href={href} aria-current={pathname === href ? 'page' : undefined}>
              <Icon icon={icon} size={18} />
              {t(label)}
            </Link>
          ))}
        </nav>
        <div className={styles.content} aria-busy={!account}>
          {account && children}
        </div>
      </div>
    </div>
  );
};

export type SettingsRowProps = {
  title: string;
  help?: ReactNode;
  // Puts the content below the title, for what needs the width.
  wide?: boolean;
  children: ReactNode;
};

// What a setting is at the start, and the way to change it at the end.
export const SettingsRow: FC<SettingsRowProps> = ({ title, help, wide = false, children }) => {
  const id = useId();
  return (
    // The buttons of two rows can have the same name.
    <section role="group" aria-labelledby={id} className={styles.row} data-wide={wide || undefined}>
      <div className={styles.about}>
        <h2 id={id}>{title}</h2>
        {help && <p>{help}</p>}
      </div>
      <div className={styles.control}>{children}</div>
    </section>
  );
};
