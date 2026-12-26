import { FC, memo, ReactNode, useEffect, useRef, useState } from 'react';
import { ChatRules } from '../../../interfaces/platform';
import { ChatRefusalCode, ChatRefusedEvent } from '../../../interfaces/socket-events';
import { Localization } from '../../../types/localization';
import { formatTimeLeft, useTimeLeft } from '../../../utils/chatTimeout';
import { intlLocale } from '../../../utils/format';
import { useSelectedLanguage } from '../../../utils/i18n';
import { useTranslation } from '../../../utils/useTranslation';
import { withNext } from '../account/nextPath';
import { Button } from '../Button/Button';
import { useFormats } from '../creator/useFormats';
import { useNumbers } from '../useNumbers';
import { ChatRoomState } from './useChannelChat';
import { Follow } from './useFollow';
import styles from './ChatStanding.module.scss';

const { Channel, Errors, Shell } = Localization.Platform;
const { Chat } = Localization.Frontend;

type Formats = ReturnType<typeof useFormats>;
type Translate = ReturnType<typeof useTranslation>['t'];

// The settings of the chat that somebody has to know before writing.
const ruleTexts = (rules: ChatRules, t: Translate, formats: Formats): string[] => {
  const { slowModeSeconds, followersOnlyMinutes, minAccountAgeMinutes, minLevel } = rules;
  return [
    followersOnlyMinutes === 0 && t(Channel.ruleFollowers),
    followersOnlyMinutes > 0 &&
      t(Channel.ruleFollowersFor, { time: formats.span(followersOnlyMinutes) }),
    minAccountAgeMinutes > 0 && t(Channel.ruleAge, { time: formats.span(minAccountAgeMinutes) }),
    minLevel > 1 && t(Channel.ruleLevel, { level: minLevel }),
    slowModeSeconds > 0 && t(Channel.ruleSlow, { time: formats.secondsLong(slowModeSeconds) }),
    !rules.allowLinks && t(Channel.ruleLinks),
  ].filter(Boolean);
};

// Whoever may write has met what the chat asks of a person. Only what counts for
// each message is left to know.
const withoutConditions = (rules: ChatRules): ChatRules => ({
  ...rules,
  followersOnlyMinutes: -1,
  minAccountAgeMinutes: 0,
  minLevel: 0,
});

type Reason = { text: string; action?: ReactNode };

const REFUSALS = {
  too_fast: Channel.tooFast,
  repeated: Channel.repeated,
  links: Channel.noLinks,
  blocked_word: Channel.blockedWord,
  spam: Channel.spam,
};

export type ChatStandingProps = {
  handle: string;
  room: ChatRoomState;
  refusal: ChatRefusedEvent | undefined;
  waitUntil: number | null;
  follow: Follow;
  isGuest: boolean;
  // Has a text read out to somebody who does not see this.
  onAnnounce: (text: string) => void;
};

// What stands above the field: why nothing can be written, why the last message
// did not go through, or the rules that apply.
const Standing: FC<ChatStandingProps> = ({
  handle,
  room,
  refusal,
  waitUntil,
  follow,
  isGuest,
  onAnnounce,
}) => {
  const { t } = useTranslation();
  const { lang } = useSelectedLanguage();
  const formats = useFormats();
  const numbers = useNumbers();
  const { canChat, code, role, until, rules } = room;
  const waitLeft = useTimeLeft(waitUntil);
  const banLeft = useTimeLeft(until ? new Date(until).getTime() : null);
  const [showsRules, setShowsRules] = useState(false);

  // Why somebody can't write here at all, with the way out if there is one.
  const standing = (reason: ChatRefusalCode): Reason | null => {
    const { followersOnlyMinutes, minAccountAgeMinutes, minLevel } = rules;
    switch (reason) {
      case 'followers_only':
        return {
          text:
            followersOnlyMinutes > 0
              ? t(Channel.mustFollowFor, { time: formats.span(followersOnlyMinutes) })
              : t(Channel.mustFollow),
          action: !follow.isFollowing && (
            <Button size="small" busy={follow.busy} onClick={follow.toggle}>
              {t(Channel.follow)}
            </Button>
          ),
        };
      case 'account_age':
        return { text: t(Channel.mustBeOlder, { time: formats.span(minAccountAgeMinutes) }) };
      case 'level':
        return {
          text: t(Channel.mustLevel, { level: numbers.exact(minLevel) }),
          action: (
            <Button size="small" href="/level">
              {t(Channel.yourLevel)}
            </Button>
          ),
        };
      case 'banned':
        return {
          text: until
            ? t(Channel.bannedUntil, { time: formats.minutes(Math.ceil(banLeft / 60_000)) })
            : t(Channel.banned),
        };
      case 'email_unverified':
        return {
          text: t(Channel.mustVerify),
          action: (
            <Button size="small" href={withNext('/verify', `/${handle}`)}>
              {t(Channel.verify)}
            </Button>
          ),
        };
      case 'suspended':
        return { text: t(Errors.suspended) };
      case 'signed_out':
        return {
          text: t(Errors.signed_out),
          action: (
            <Button size="small" href={withNext('/signin', `/${handle}`)}>
              {t(Shell.signIn)}
            </Button>
          ),
        };
      default:
        return null;
    }
  };

  // What was wrong with the last message.
  const trouble = (): Reason | null => {
    if (!refusal || refusal.code === 'slow_mode') return null;
    if (refusal.code === 'too_long') {
      return { text: t(Channel.tooLong, { count: numbers.exact(refusal.needed) }) };
    }
    const key = REFUSALS[refusal.code];
    return key ? { text: t(key) } : standing(refusal.code);
  };

  // The bar for guests is the button to sign in.
  const blocked = canChat || isGuest ? null : standing(code);
  const problem = blocked ? null : trouble();
  const isWaiting = !blocked && !problem && waitLeft > 0;
  const isViewer = canChat && !role;
  const applying = isViewer ? withoutConditions(rules) : rules;
  const texts = ruleTexts(applying, t, formats);
  // The wait takes the place of the rule it comes from. The others stay, or the chat
  // would jump up and down with each message that somebody sends.
  const shownTexts = isWaiting ? ruleTexts({ ...applying, slowModeSeconds: 0 }, t, formats) : texts;
  const showsList = !blocked && !problem && (isWaiting || texts.length > 0 || !!rules.rules);

  // Once for each message that did not go through.
  useEffect(() => {
    if (!refusal || blocked) return;
    onAnnounce(
      problem?.text ??
        t(Channel.slowWait, { time: formatTimeLeft(Math.max(0, waitUntil - Date.now())) }),
    );
  }, [refusal]);

  // What changes about writing while somebody is here. The time that is left of a
  // ban is not a change.
  const known = useRef({ canChat, code, until, role, rules: texts.join('\n') });
  useEffect(() => {
    const before = known.current;
    known.current = { canChat, code, until, role, rules: texts.join('\n') };
    if (isGuest) return;
    if (role === 'moderator' && !before.role) onAnnounce(t(Chat.moderatorNotification));
    else if (blocked && (before.canChat || before.code !== code || before.until !== until)) {
      onAnnounce(blocked.text);
    } else if (canChat && !before.canChat) onAnnounce(t(Chat.timeoutOver));
    else if (texts.length && known.current.rules !== before.rules) {
      onAnnounce(new Intl.ListFormat(intlLocale(lang), { type: 'unit' }).format(texts));
    }
  }, [room]);

  return (
    <div className={styles.standing} data-quiet={(!blocked && !problem && !showsList) || undefined}>
      {problem && <p className={styles.problem}>{problem.text}</p>}
      {blocked && <p className={styles.blocked}>{blocked.text}</p>}
      {(blocked ?? problem)?.action}
      {showsList && (
        <div className={styles.rules}>
          {(isWaiting || shownTexts.length > 0) && (
            <ul>
              {isWaiting && (
                <li className={styles.waiting}>
                  <span role="timer" aria-live="off">
                    {t(Channel.slowWait, { time: formatTimeLeft(waitLeft) })}
                  </span>
                </li>
              )}
              {shownTexts.map(text => (
                <li key={text}>{text}</li>
              ))}
            </ul>
          )}
          {rules.rules && (
            <button
              type="button"
              aria-expanded={showsRules}
              onClick={() => setShowsRules(!showsRules)}
            >
              {t(Channel.chatRules)}
            </button>
          )}
          {showsRules && rules.rules && (
            <p className={styles.text}>
              <bdi>{rules.rules}</bdi>
            </p>
          )}
        </div>
      )}
    </div>
  );
};

// Not drawn again for each message that others write.
export const ChatStanding = memo(Standing);
