import { FC, useCallback, useEffect, useRef, useState } from 'react';
import { LevelDetails } from '../../../../interfaces/platform';
import { platformApi } from '../../../../services/platform-api';
import { Localization } from '../../../../types/localization';
import { intlLocale } from '../../../../utils/format';
import { useSelectedLanguage } from '../../../../utils/i18n';
import { useTranslation } from '../../../../utils/useTranslation';
import { Loader } from '../../../ui/Loader/Loader';
import { Button } from '../../Button/Button';
import { errorKey } from '../../errors';
import { PageHead } from '../../info/PageHead';
import { BADGE_STEPS, LevelBadge } from '../../LevelBadge/LevelBadge';
import { useNumbers } from '../../useNumbers';
import { LevelProgress } from '../LevelProgress/LevelProgress';
import { useSession } from '../../session';
import { useRequiredAccount } from '../useAccountGuard';
import { useAccountUpdate } from '../useAccountUpdate';
import { useClaim } from '../useClaim';
import { nextDay } from './days';
import { EarnedToday } from './EarnedToday';
import { StreakDays } from './StreakDays';
import styles from './LevelPage.module.scss';

const { Account, Shell } = Localization.Platform;

const SPARKS = Array.from({ length: 8 }, (_, index) => index);

type DetailsProps = {
  username: string;
  details: LevelDetails;
  onChange: (next: LevelDetails) => void;
};

const Details: FC<DetailsProps> = ({ username, details, onChange }) => {
  const { t } = useTranslation();
  const { lang } = useSelectedLanguage();
  const { exact } = useNumbers();
  const { claim, isClaiming } = useClaim(onChange);
  const { summary, longestStreak, today, claimedDays } = details;
  const { level, streakDays, canClaim, nextReward } = summary;

  // A new level is celebrated once, and not when the page is opened.
  const seenLevel = useRef(level);
  const [isNewLevel, setIsNewLevel] = useState(false);
  useEffect(() => {
    if (level > seenLevel.current) setIsNewLevel(true);
    seenLevel.current = level;
  }, [level]);

  // The button is gone once the reward is claimed. The keyboard goes on at the
  // text that takes its place, and not at the top of the page.
  const claimed = useRef<HTMLSpanElement>(null);
  const couldClaim = useRef(canClaim);
  useEffect(() => {
    const isLost = document.activeElement === document.body;
    if (couldClaim.current && !canClaim && isLost) claimed.current?.focus({ preventScroll: true });
    couldClaim.current = canClaim;
  }, [canClaim]);

  const time = new Intl.DateTimeFormat(intlLocale(lang), { timeStyle: 'short' }).format(
    nextDay(Date.now()),
  );
  const step = BADGE_STEPS.findLastIndex(start => level >= start);
  const nextStep = BADGE_STEPS[step + 1];

  return (
    <>
      <div className={styles.top}>
        <section className={styles.level} aria-label={t(Shell.level, { level: exact(level) })}>
          <div className={styles.now}>
            <span className={styles.badge} data-new={isNewLevel || undefined}>
              <LevelBadge level={level} large />
              {isNewLevel &&
                SPARKS.map(spark => (
                  <span
                    key={spark}
                    className={styles.spark}
                    style={{ rotate: `${spark * 45}deg` }}
                  />
                ))}
            </span>
            <div className={styles.words}>
              <h2>
                <bdi>{username}</bdi>
              </h2>
              {nextStep && <p>{t(Account.nextBadge, { level: exact(nextStep) })}</p>}
            </div>
          </div>
          <LevelProgress level={summary} large />
        </section>
        <section className={styles.streak}>
          <div className={styles.heading}>
            <h2>{t(Account.streakTitle)}</h2>
            <span>
              {t(longestStreak === 1 ? Account.longestStreak_one : Account.longestStreak, {
                count: exact(longestStreak),
              })}
            </span>
          </div>
          <StreakDays claimedDays={claimedDays} />
          <div className={styles.claim}>
            <span>
              {streakDays > 0
                ? t(streakDays === 1 ? Account.streak_one : Account.streak, {
                    count: exact(streakDays),
                  })
                : t(Account.noStreak)}
            </span>
            {canClaim ? (
              <Button variant="primary" busy={isClaiming} onClick={claim}>
                {t(Account.claim, { xp: exact(nextReward) })}
              </Button>
            ) : (
              <span ref={claimed} tabIndex={-1} className={styles.claimed}>
                {t(Account.claimedToday, { xp: exact(nextReward) })}
              </span>
            )}
          </div>
          <p className={styles.help}>{t(Account.streakHelp, { time })}</p>
        </section>
      </div>
      <section className={styles.section}>
        <h2>{t(Account.earnedToday)}</h2>
        <EarnedToday today={today} />
      </section>
      <section className={styles.section}>
        <h2>{t(Account.badges)}</h2>
        <p className={styles.help}>{t(Account.badgesHelp)}</p>
        <ul className={styles.badges}>
          {BADGE_STEPS.map((start, index) => (
            <li key={start} aria-current={index === step || undefined}>
              <LevelBadge level={index === step ? level : start} />
              <span>
                {t(index === step ? Account.yours : Account.fromLevel, { level: exact(start) })}
              </span>
            </li>
          ))}
        </ul>
      </section>
    </>
  );
};

export const LevelPage: FC = () => {
  const { t } = useTranslation();
  const account = useRequiredAccount();
  const { level } = useSession();
  const { updateLevel } = useAccountUpdate();
  const [details, setDetails] = useState<LevelDetails>();
  const [error, setError] = useState<unknown>();

  const load = useCallback(async () => {
    setError(undefined);
    try {
      const next = await platformApi.getLevel();
      setDetails(next);
      // The account menu shows the same numbers.
      updateLevel(next.summary);
    } catch (reason) {
      setError(reason);
    }
  }, [updateLevel]);
  const id = account?.id;
  useEffect(() => {
    if (id) load();
  }, [id, load]);

  // The reward can be claimed in the account menu, and the session can hear of
  // more XP first.
  const isBehind =
    details &&
    level &&
    (level.xp > details.summary.xp || level.canClaim !== details.summary.canClaim);
  useEffect(() => {
    if (isBehind) load();
  }, [isBehind, load]);

  return (
    <div className={styles.page}>
      <PageHead title={t(Account.level)} isPrivate />
      <h1>{t(Account.level)}</h1>
      {details && account && (
        <Details username={account.username} details={details} onChange={setDetails} />
      )}
      {error && !details && (
        <div role="alert" className={styles.failed}>
          <p>{t(errorKey(error))}</p>
          <Button onClick={load}>{t(Account.tryAgain)}</Button>
        </div>
      )}
      {!details && !error && (
        <div className={styles.loading}>
          <Loader />
        </div>
      )}
    </div>
  );
};
