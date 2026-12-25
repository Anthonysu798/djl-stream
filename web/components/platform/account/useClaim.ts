import { useState } from 'react';
import { LevelDetails } from '../../../interfaces/platform';
import { platformApi } from '../../../services/platform-api';
import { Localization } from '../../../types/localization';
import { useTranslation } from '../../../utils/useTranslation';
import { useToastStack } from '../../arc/toast-stack/toast-stack';
import { errorKey } from '../errors';
import { useSession } from '../session';
import { useNumbers } from '../useNumbers';
import { useAccountUpdate } from './useAccountUpdate';

const { Account } = Localization.Platform;

// Claims the reward of today and says what it brought.
export const useClaim = (onClaimed?: (details: LevelDetails) => void) => {
  const { t } = useTranslation();
  const { exact } = useNumbers();
  const { toast } = useToastStack();
  const { refresh } = useSession();
  const { updateLevel } = useAccountUpdate();
  const [isClaiming, setIsClaiming] = useState(false);

  const claim = async () => {
    setIsClaiming(true);
    try {
      const details = await platformApi.claimDailyReward();
      const { level, xp, levelStartXp } = details.summary;
      updateLevel(details.summary);
      onClaimed?.(details);
      // Watching earns XP too, so the total says nothing about the reward.
      const gained = details.today.find(({ source }) => source === 'daily')?.xp ?? 0;
      const hasLeveledUp = xp - gained < levelStartXp;
      toast({
        type: 'success',
        title: hasLeveledUp
          ? t(Account.levelUp, { level: exact(level) })
          : t(Account.claimed, { xp: exact(gained) }),
        description: hasLeveledUp ? t(Account.claimed, { xp: exact(gained) }) : undefined,
      });
    } catch (error) {
      toast({ type: 'error', title: t(errorKey(error)) });
      // It may have been claimed on another device.
      refresh();
    } finally {
      setIsClaiming(false);
    }
  };

  return { claim, isClaiming };
};
