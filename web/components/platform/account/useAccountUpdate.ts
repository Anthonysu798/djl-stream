import { useCallback } from 'react';
import { useSetAtom } from 'jotai';
import { LevelSummary, PlatformAccount } from '../../../interfaces/platform';
import { sessionAtom, useSession } from '../session';

// Changes a part of the session after a request that returned only that part.
export const useAccountUpdate = () => {
  const { account } = useSession();
  const setSession = useSetAtom(sessionAtom);

  const updateAccount = useCallback(
    (next: PlatformAccount) =>
      setSession(session => (session?.account ? { ...session, account: next } : session)),
    [setSession],
  );
  const updateLevel = useCallback(
    (level: LevelSummary) =>
      setSession(session => (session?.account ? { ...session, level } : session)),
    [setSession],
  );

  return { account, updateAccount, updateLevel };
};
