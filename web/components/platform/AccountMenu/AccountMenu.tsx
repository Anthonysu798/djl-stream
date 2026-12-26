import { FC, KeyboardEvent, ReactNode, useEffect, useRef, useState } from 'react';
import Link from 'next/link';
import type { HugeiconsIconProps } from '@hugeicons/react';
import {
  ArrowLeft01Icon,
  ArrowRight01Icon,
  Cancel01Icon,
  ContrastIcon,
  DashboardSquare01Icon,
  FavouriteIcon,
  Globe02Icon,
  HelpCircleIcon,
  JusticeScale01Icon,
  Logout03Icon,
  Moon02Icon,
  RankingIcon,
  Settings01Icon,
  Sun03Icon,
  TvSmartIcon,
} from '@hugeicons/core-free-icons';
import { languageOf } from '../../../i18n/languages';
import { Localization } from '../../../types/localization';
import { languageTag } from '../../../utils/format';
import { useTranslation } from '../../../utils/useTranslation';
import { Icon } from '../../ui/Icon/Icon';
import { DropPanel, useDropPanel } from '../account/DropPanel/DropPanel';
import { LanguageList } from '../account/LanguageList/LanguageList';
import { LevelProgress } from '../account/LevelProgress/LevelProgress';
import { useClaim } from '../account/useClaim';
import { usePreferences } from '../account/usePreferences';
import { useSignOut } from '../account/useSignOut';
import { Avatar } from '../Avatar/Avatar';
import { Button } from '../Button/Button';
import { LevelBadge } from '../LevelBadge/LevelBadge';
import { ChannelLink } from '../links';
import { useSession } from '../session';
import { useNumbers } from '../useNumbers';
import styles from './AccountMenu.module.scss';

const { Account, Shell } = Localization.Platform;

type ItemContent = { icon: HugeiconsIconProps['icon']; label: string; value?: ReactNode };

const itemContent = ({ icon, label, value }: ItemContent) => (
  <>
    <Icon icon={icon} size={19} />
    <span className={styles.label}>{label}</span>
    {value && <span className={styles.value}>{value}</span>}
  </>
);

const PageItem: FC<ItemContent & { href: string }> = ({ href, ...content }) => (
  <li>
    <Link href={href} className={styles.item}>
      {itemContent(content)}
    </Link>
  </li>
);

// Level, streak and the reward of the day.
const LevelPart: FC = () => {
  const { t } = useTranslation();
  const { exact } = useNumbers();
  const { level } = useSession();
  const { claim, isClaiming } = useClaim();
  if (!level) return null;

  const days = level.streakDays;
  const streak = t(days === 1 ? Account.streak_one : Account.streak, { count: exact(days) });
  return (
    <div className={styles.level}>
      <LevelProgress level={level} />
      <div className={styles.streak}>
        <span>{days > 0 ? streak : t(Account.noStreak)}</span>
        {level.canClaim && (
          <Button size="small" busy={isClaiming} onClick={claim} className={styles.claim}>
            {t(Account.claim, { xp: exact(level.nextReward) })}
          </Button>
        )}
      </div>
    </div>
  );
};

const Menu: FC = () => {
  const { close, isSheet } = useDropPanel();
  const { t } = useTranslation();
  const { account, level } = useSession();
  const { lang, theme, chooseLanguage, chooseTheme } = usePreferences();
  const signOut = useSignOut();
  // The list of languages is as tall as the menu that it replaces.
  const [height, setHeight] = useState<number>();
  const isChoosingLanguage = height !== undefined;
  const menu = useRef<HTMLDivElement>(null);
  const languages = useRef<HTMLDivElement>(null);
  const languageItem = useRef<HTMLButtonElement>(null);
  const [hasReturned, setHasReturned] = useState(false);

  // The focus follows into the list and back out of it.
  useEffect(() => {
    if (isChoosingLanguage) {
      const target =
        languages.current.querySelector<HTMLElement>('[data-autofocus]') ??
        languages.current.querySelector('button');
      target?.focus({ preventScroll: true });
    } else if (hasReturned) {
      languageItem.current?.focus();
    }
  }, [isChoosingLanguage, hasReturned]);

  if (!account) return null;

  if (isChoosingLanguage) {
    const goBack = () => {
      setHasReturned(true);
      setHeight(undefined);
    };
    return (
      // eslint-disable-next-line jsx-a11y/no-static-element-interactions
      <div
        ref={languages}
        className={styles.languages}
        style={isSheet ? undefined : { height }}
        data-sheet={isSheet || undefined}
        onKeyDown={(event: KeyboardEvent) => {
          if (event.key !== 'Escape' || event.nativeEvent.isComposing) return;
          event.preventDefault();
          goBack();
        }}
      >
        <div className={styles.head}>
          <Button
            variant="quiet"
            size="small"
            icon={ArrowLeft01Icon}
            className={styles.back}
            aria-label={t(Account.back)}
            onClick={goBack}
          />
          <h2>{t(Shell.language)}</h2>
        </div>
        <LanguageList
          current={lang}
          onChoose={code => {
            chooseLanguage(code);
            goBack();
          }}
        />
      </div>
    );
  }

  const isDark = theme === 'dark';
  return (
    <div ref={menu} className={styles.menu} data-returning={hasReturned || undefined}>
      <div className={styles.person}>
        <Avatar name={account.username} src={account.avatarUrl} size={44} />
        <div className={styles.names}>
          <span className={styles.name}>
            <bdi>{account.username}</bdi>
            {level && <LevelBadge level={level.level} />}
          </span>
          <bdi className={styles.email}>{account.email}</bdi>
        </div>
        {isSheet && (
          <Button
            variant="quiet"
            icon={Cancel01Icon}
            aria-label={t(Account.close)}
            onClick={close}
          />
        )}
      </div>
      <LevelPart />
      <ul className={styles.items}>
        <li>
          <ChannelLink handle={account.username} className={styles.item}>
            {itemContent({ icon: TvSmartIcon, label: t(Account.yourChannel) })}
          </ChannelLink>
        </li>
        <PageItem href="/dashboard" icon={DashboardSquare01Icon} label={t(Shell.dashboard)} />
        <PageItem href="/following" icon={FavouriteIcon} label={t(Shell.following)} />
        <PageItem href="/level" icon={RankingIcon} label={t(Account.level)} />
      </ul>
      <ul className={styles.items}>
        <PageItem href="/settings" icon={Settings01Icon} label={t(Account.settings)} />
        <li>
          <button
            ref={languageItem}
            type="button"
            className={styles.item}
            onClick={() => setHeight(menu.current.offsetHeight)}
          >
            {itemContent({
              icon: Globe02Icon,
              label: t(Shell.language),
              value: (
                <>
                  <bdi lang={languageTag(lang)}>{languageOf(lang)?.name}</bdi>
                  <Icon icon={ArrowRight01Icon} size={16} className={styles.arrow} />
                </>
              ),
            })}
          </button>
        </li>
        <li>
          <button
            type="button"
            className={styles.item}
            onClick={() => chooseTheme(isDark ? 'light' : 'dark')}
          >
            {itemContent({
              icon: ContrastIcon,
              label: t(Account.theme),
              // Shows that there are two and that a press changes them. The other
              // items lead somewhere.
              value: (
                <>
                  <span className="visually-hidden">
                    {t(isDark ? Account.dark : Account.light)}
                  </span>
                  <span className={styles.themes} aria-hidden="true">
                    <span data-on={isDark || undefined}>
                      <Icon icon={Moon02Icon} size={15} />
                    </span>
                    <span data-on={!isDark || undefined}>
                      <Icon icon={Sun03Icon} size={15} />
                    </span>
                  </span>
                </>
              ),
            })}
          </button>
        </li>
      </ul>
      <ul className={styles.items}>
        <PageItem href="/help" icon={HelpCircleIcon} label={t(Shell.help)} />
        <PageItem href="/legal" icon={JusticeScale01Icon} label={t(Account.legal)} />
      </ul>
      <ul className={styles.items}>
        <li>
          <button
            type="button"
            className={styles.item}
            onClick={() => {
              close();
              signOut();
            }}
          >
            {itemContent({ icon: Logout03Icon, label: t(Account.signOut) })}
          </button>
        </li>
      </ul>
    </div>
  );
};

// Everything about the signed-in person, behind their picture in the top bar.
export const AccountMenu: FC = () => {
  const { t } = useTranslation();
  const { account, level, isLive } = useSession();
  if (!account) return null;

  return (
    <DropPanel
      label={t(Shell.account)}
      trigger={props => (
        <button
          type="button"
          {...props}
          className={styles.trigger}
          aria-label={`${t(Shell.account)}: ${account.username}`}
        >
          <Avatar name={account.username} src={account.avatarUrl} size={34} live={isLive} />
          {level?.canClaim && <span className={styles.dot} />}
        </button>
      )}
    >
      <Menu />
    </DropPanel>
  );
};
