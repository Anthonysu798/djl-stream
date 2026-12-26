import { useCallback } from 'react';
import { PlatformSession } from '../../../interfaces/platform';
import { useSession } from '../session';
import { usePreferences } from './usePreferences';

// Takes over the session after signing in.
export const useEnter = () => {
  const { update } = useSession();
  const { applyAccount } = usePreferences();
  return useCallback(
    (session: PlatformSession) => {
      if (session.account) applyAccount(session.account);
      update(session);
    },
    [applyAccount, update],
  );
};
