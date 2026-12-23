import { FC } from 'react';
import { useTranslation } from 'next-export-i18n';
import {
  BotIcon,
  SecurityCheckIcon,
  Shield01Icon,
  UserBlock01Icon,
} from '@hugeicons/core-free-icons';
import { User } from '../../../types/chat';
import { Localization } from '../../../types/localization';
import { Pill, PillGroup } from './Pill';

const { Users } = Localization.Admin;

// What sets this person apart. Nothing at all for an ordinary viewer.
export const UserPills: FC<{ user: User; showAuth?: boolean }> = ({ user, showAuth = false }) => {
  const { t } = useTranslation();
  const isModerator = user.scopes?.includes('MODERATOR');
  const providers = showAuth ? user.authProviders : undefined;
  const authenticated = showAuth && (user.authenticated || providers?.length > 0);
  if (!user.disabledAt && !isModerator && !user.isBot && !authenticated) return null;

  return (
    <PillGroup>
      {/* A bot's account is switched off when its access token is deleted. */}
      {user.disabledAt && user.isBot && <Pill>{t(Users.accessRemoved)}</Pill>}
      {user.disabledAt && !user.isBot && (
        <Pill tone="error" icon={UserBlock01Icon}>
          {t(Users.banned)}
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
