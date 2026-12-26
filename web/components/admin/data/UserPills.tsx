import { FC } from 'react';
import { useTranslation } from '../../../utils/i18n';
import {
  BotIcon,
  Clock01Icon,
  SecurityCheckIcon,
  Shield01Icon,
  UserBlock01Icon,
} from '@hugeicons/core-free-icons';
import { formatTimeLeft, timeoutEnd, useTimeLeft } from '../../../utils/chatTimeout';
import { useClockSkew } from '../../../utils/serverClock';
import { User } from '../../../types/chat';
import { Localization } from '../../../types/localization';
import { Pill, PillGroup } from './Pill';

const { Users } = Localization.Admin;
const { Moderation } = Localization.Frontend;

// What sets this person apart. Nothing at all for an ordinary viewer.
export const UserPills: FC<{ user: User; showAuth?: boolean }> = ({ user, showAuth = false }) => {
  const { t } = useTranslation();
  const isModerator = user.scopes?.includes('MODERATOR');
  const providers = showAuth ? user.authProviders : undefined;
  const authenticated = showAuth && (user.authenticated || providers?.length > 0);
  const timeoutUntil = user.disabledAt ? undefined : user.timeoutUntil;
  const clockSkew = useClockSkew(!!timeoutUntil);
  const timeoutLeft = useTimeLeft(timeoutEnd(timeoutUntil, clockSkew));
  if (!user.disabledAt && !timeoutLeft && !isModerator && !user.isBot && !authenticated)
    return null;

  return (
    <PillGroup>
      {/* A bot's account is switched off when its access token is deleted. */}
      {user.disabledAt && user.isBot && <Pill>{t(Users.accessRemoved)}</Pill>}
      {user.disabledAt && !user.isBot && (
        <Pill tone="error" icon={UserBlock01Icon}>
          {t(Users.banned)}
        </Pill>
      )}
      {timeoutLeft > 0 && (
        <Pill tone="warning" icon={Clock01Icon}>
          {t(Moderation.timedOutLeft, { time: formatTimeLeft(timeoutLeft) })}
        </Pill>
      )}
      {isModerator && <Pill icon={Shield01Icon}>{t(Users.moderator)}</Pill>}
      {user.isBot && <Pill icon={BotIcon}>{t(Users.bot)}</Pill>}
      {authenticated && (
        <Pill icon={SecurityCheckIcon}>{providers?.join(', ') || t(Users.signedIn)}</Pill>
      )}
    </PillGroup>
  );
};
