import { FC, FormEvent, useEffect, useRef, useState } from 'react';
import Link from 'next/link';
import { useRouter } from 'next/router';
import cn from 'classnames';
import {
  ArrowLeft02Icon,
  Moon02Icon,
  Search01Icon,
  Sun03Icon,
  Video01Icon,
} from '@hugeicons/core-free-icons';
import { Localization } from '../../../types/localization';
import { shortcutsOn } from '../../../utils/shortcuts';
import { useTranslation } from '../../../utils/useTranslation';
import { Icon } from '../../ui/Icon/Icon';
import { withNext } from '../account/nextPath';
import { usePreferences } from '../account/usePreferences';
import { AccountMenu } from '../AccountMenu/AccountMenu';
import { Button } from '../Button/Button';
import { LanguageMenu } from '../LanguageMenu/LanguageMenu';
import { useHere } from '../links';
import { PixelLogo } from '../PixelLogo/PixelLogo';
import { usePlatformInfo, useSession } from '../session';
import styles from './TopBar.module.scss';

const { Account, Shell } = Localization.Platform;

const SearchForm: FC = () => {
  const { t } = useTranslation();
  const router = useRouter();
  const input = useRef<HTMLInputElement>(null);
  const opener = useRef<HTMLButtonElement>(null);
  const [text, setText] = useState('');
  // Phones have no room for the field. There it opens over the whole bar.
  const [open, setOpen] = useState(false);
  const { asPath } = router;
  const { q } = router.query;

  // The search page is opened by address too.
  useEffect(() => {
    if (typeof q === 'string') setText(q);
  }, [q]);

  // "/" jumps to the search, like on other video sites.
  useEffect(() => {
    const onKey = (event: KeyboardEvent) => {
      const target = event.target as HTMLElement;
      const isTyping = target.isContentEditable || /^(INPUT|TEXTAREA|SELECT)$/.test(target.tagName);
      if (event.key !== '/' || isTyping || event.metaKey || event.ctrlKey || event.altKey) return;
      if (!shortcutsOn()) return;
      event.preventDefault();
      setOpen(true);
      input.current?.focus();
    };
    window.addEventListener('keydown', onKey);
    return () => window.removeEventListener('keydown', onKey);
  }, []);

  useEffect(() => {
    if (open) input.current?.focus();
  }, [open]);

  // On another page it would still lie over the bar.
  useEffect(() => setOpen(false), [asPath]);

  const close = () => {
    setOpen(false);
    opener.current?.focus();
  };

  const submit = (event: FormEvent) => {
    event.preventDefault();
    const words = text.trim();
    if (!words) return;
    setOpen(false);
    input.current?.blur();
    router.push({ pathname: '/search', query: { q: words } });
  };

  return (
    <>
      <button
        ref={opener}
        type="button"
        className={styles.searchOpener}
        aria-label={t(Shell.search)}
        aria-expanded={open}
        onClick={() => setOpen(true)}
      >
        <Icon icon={Search01Icon} size={22} />
      </button>
      <form
        role="search"
        className={cn(styles.search, open && styles.searchOpen)}
        onSubmit={submit}
        onKeyDown={event => event.key === 'Escape' && open && close()}
      >
        <button
          type="button"
          className={styles.searchCloser}
          aria-label={t(Shell.closeSearch)}
          onClick={close}
        >
          <Icon icon={ArrowLeft02Icon} size={22} />
        </button>
        <div className={styles.field}>
          <Icon icon={Search01Icon} size={18} className={styles.searchIcon} />
          <input
            ref={input}
            type="search"
            name="q"
            value={text}
            maxLength={50}
            autoComplete="off"
            enterKeyHint="search"
            placeholder={t(Shell.searchPlaceholder)}
            aria-label={t(Shell.searchPlaceholder)}
            onChange={event => setText(event.target.value)}
          />
        </div>
      </form>
    </>
  );
};

// People who are signed in have it in their menu.
const ThemeButton: FC = () => {
  const { t } = useTranslation();
  const { theme, chooseTheme } = usePreferences();
  const isDark = theme === 'dark';
  return (
    <Button
      size="small"
      variant="quiet"
      icon={isDark ? Moon02Icon : Sun03Icon}
      className={styles.theme}
      aria-label={`${t(Account.theme)}: ${t(isDark ? Account.dark : Account.light)}`}
      onClick={() => chooseTheme(isDark ? 'light' : 'dark')}
    />
  );
};

export const TopBar: FC = () => {
  const { t } = useTranslation();
  const { pathname } = useRouter();
  const here = useHere();
  const { known, account, isLive } = useSession();
  const info = usePlatformInfo();

  return (
    <header className={styles.bar}>
      <div className={styles.start}>
        <Link href="/" className={styles.logo} aria-label={t(Shell.home)}>
          <PixelLogo height={21} withName />
        </Link>
        <nav className={styles.links} aria-label={t(Shell.mainNavigation)}>
          <Link
            href="/browse"
            aria-current={/^\/(browse|category)/.test(pathname) ? 'page' : undefined}
          >
            {t(Shell.browse)}
          </Link>
          <Link href="/following" aria-current={pathname === '/following' ? 'page' : undefined}>
            {t(Shell.following)}
          </Link>
        </nav>
      </div>
      <SearchForm />
      <div className={styles.end} data-known={known || undefined}>
        {account ? (
          <>
            <Button href="/dashboard" icon={Video01Icon} size="small" className={styles.goLive}>
              {t(isLive ? Shell.dashboard : Shell.goLive)}
            </Button>
            <AccountMenu />
          </>
        ) : (
          <>
            <ThemeButton />
            <LanguageMenu />
            <Button href={withNext('/signin', here)} size="small" variant="quiet">
              {t(Shell.signIn)}
            </Button>
            {info?.signupsOpen !== false && (
              <Button href={withNext('/signup', here)} size="small">
                {t(Shell.signUp)}
              </Button>
            )}
          </>
        )}
      </div>
    </header>
  );
};
