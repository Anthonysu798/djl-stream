import { useState } from 'react';
import { ChannelViewer } from '../../../interfaces/platform';
import { platformApi } from '../../../services/platform-api';
import { useTranslation } from '../../../utils/useTranslation';
import { useToastStack } from '../../arc/toast-stack/toast-stack';
import { errorKey } from '../errors';
import { announceFollowChange } from '../Shell/useChannelLists';

export type Follow = {
  isFollowing: boolean;
  busy: boolean;
  toggle: () => Promise<void>;
};

// Follows or unfollows a channel, for somebody who is signed in.
export const useFollow = (
  handle: string,
  isFollowing: boolean,
  onChange: (viewer: ChannelViewer) => void,
): Follow => {
  const { t } = useTranslation();
  const { toast } = useToastStack();
  const [busy, setBusy] = useState(false);

  const toggle = async () => {
    setBusy(true);
    try {
      onChange(
        await (isFollowing
          ? platformApi.unfollowChannel(handle)
          : platformApi.followChannel(handle)),
      );
      announceFollowChange();
    } catch (error) {
      toast({ type: 'error', title: t(errorKey(error)) });
    }
    setBusy(false);
  };

  return { isFollowing, busy, toggle };
};
