import { Localization, LocalizationKey } from '../../../types/localization';
import { usePlatformInfo, useSession } from '../session';

const { Discover, Shell } = Localization.Platform;

export type FirstStep = {
  href: string;
  label: LocalizationKey;
  // What a guest needs before going live. Undefined for somebody with an account,
  // and where nobody can get one.
  guestText?: LocalizationKey;
};

const GO_LIVE: FirstStep = { href: '/dashboard', label: Shell.goLive };
const SIGN_UP: FirstStep = {
  href: '/signup',
  label: Shell.signUp,
  guestText: Discover.nobodyLiveGuestText,
};
const SIGN_IN: FirstStep = { href: '/signin', label: Shell.signIn };

// What somebody can do about a list that nobody is live in.
export const useFirstStep = (): FirstStep => {
  const { account } = useSession();
  const info = usePlatformInfo();
  if (account) return GO_LIVE;
  return info?.signupsOpen === false ? SIGN_IN : SIGN_UP;
};
