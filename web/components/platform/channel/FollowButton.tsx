import { FC } from 'react';
import { Tick02Icon, UserCheck01Icon } from '@hugeicons/core-free-icons';
import { Localization } from '../../../types/localization';
import { useTranslation } from '../../../utils/useTranslation';
import { withNext } from '../account/nextPath';
import { Button } from '../Button/Button';
import { useSession } from '../session';
import { Follow } from './useFollow';

const { Channel } = Localization.Platform;

export type FollowButtonProps = {
  handle: string;
  name: string;
  follow: Follow;
  // Only a picture once there is nothing left to do with it.
  compact?: boolean;
};

// The one filled button of the page, until there is nothing left to do with it.
export const FollowButton: FC<FollowButtonProps> = ({ handle, name, follow, compact = false }) => {
  const { t } = useTranslation();
  const { account } = useSession();
  if (!account) {
    return (
      <Button variant="primary" href={withNext('/signin', `/${handle}`)}>
        {t(Channel.follow)}
      </Button>
    );
  }
  const { isFollowing, busy, toggle } = follow;
  if (isFollowing && compact) {
    return (
      <Button
        icon={UserCheck01Icon}
        busy={busy}
        title={t(Channel.unfollow, { name })}
        aria-label={t(Channel.followingNow)}
        aria-pressed
        onClick={toggle}
      />
    );
  }
  return (
    <Button
      variant={isFollowing ? 'secondary' : 'primary'}
      icon={isFollowing ? Tick02Icon : undefined}
      busy={busy}
      title={isFollowing ? t(Channel.unfollow, { name }) : undefined}
      aria-pressed={isFollowing}
      onClick={toggle}
    >
      {t(isFollowing ? Channel.followingNow : Channel.follow)}
    </Button>
  );
};
