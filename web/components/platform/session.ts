import { useCallback, useEffect } from 'react';
import { atom, useAtomValue, useSetAtom } from 'jotai';
import { PlatformAccount, PlatformInfo, PlatformSession } from '../../interfaces/platform';
import { platformApi, SIGNED_OUT_EVENT } from '../../services/platform-api';

// Who is signed in. Null until the server has answered.
export const sessionAtom = atom(null as PlatformSession | null);

// What the site is. Null until the server has answered.
export const platformInfoAtom = atom(null as PlatformInfo | null);

export type Session = {
  // False until it is known whether somebody is signed in. Don't show "Sign in"
  // before that.
  known: boolean;
  account: PlatformAccount | undefined;
  level: PlatformSession['level'];
  chatAccessToken: string | undefined;
  isLive: boolean;
  // Asks the server again, for example after something earned XP. False when it
  // could not be asked: then what is known stays, and nobody is signed out.
  refresh: () => Promise<boolean>;
  // Takes over a session that a request returned, or null after signing out.
  update: (session: PlatformSession | null) => void;
};

const GUEST: PlatformSession = { isLive: false };

export const useSession = (): Session => {
  const session = useAtomValue(sessionAtom);
  const setSession = useSetAtom(sessionAtom);

  const refresh = useCallback(async () => {
    try {
      setSession(await platformApi.getAccountSession());
      return true;
    } catch {
      return false;
    }
  }, [setSession]);

  const update = useCallback(
    (next: PlatformSession | null) => setSession(next ?? GUEST),
    [setSession],
  );

  return {
    known: session !== null,
    account: session?.account,
    level: session?.level,
    chatAccessToken: session?.chatAccessToken,
    isLive: session?.isLive ?? false,
    refresh,
    update,
  };
};

const FIRST_RETRY = 2_000;
const LONGEST_RETRY = 30_000;
const STALE_AFTER = 3 * 60_000;

// Finds out who is signed in, and keeps it right: it goes on asking while the
// server can't be reached, looks again when somebody comes back to the page after
// a while, and notices when a session was ended elsewhere. Once per page.
export const useSessionKeeper = () => {
  const { refresh, update } = useSession();

  useEffect(() => {
    let timer: ReturnType<typeof setTimeout>;
    let isOver = false;
    let askedAt = 0;

    const ask = async (retryAfter: number) => {
      clearTimeout(timer);
      askedAt = Date.now();
      const isAnswered = await refresh();
      if (isAnswered || isOver) return;
      timer = setTimeout(() => ask(Math.min(retryAfter * 2, LONGEST_RETRY)), retryAfter);
    };
    const onVisible = () => {
      const isStale = Date.now() - askedAt >= STALE_AFTER;
      if (document.visibilityState === 'visible' && isStale) ask(FIRST_RETRY);
    };
    const onSignedOut = () => update(null);

    ask(FIRST_RETRY);
    document.addEventListener('visibilitychange', onVisible);
    window.addEventListener(SIGNED_OUT_EVENT, onSignedOut);
    return () => {
      isOver = true;
      clearTimeout(timer);
      document.removeEventListener('visibilitychange', onVisible);
      window.removeEventListener(SIGNED_OUT_EVENT, onSignedOut);
    };
  }, [refresh, update]);
};

export const usePlatformInfo = () => useAtomValue(platformInfoAtom);
