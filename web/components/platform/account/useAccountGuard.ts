import { useEffect, useState } from 'react';
import { useRouter } from 'next/router';
import { PlatformAccount } from '../../../interfaces/platform';
import { useSession } from '../session';
import { safeNext, withNext } from './nextPath';

// Leaves for another page of the site as soon as there is a path.
export const useGoTo = (path: string | false | undefined) => {
  const router = useRouter();
  useEffect(() => {
    if (path && router.isReady) router.replace(path);
    // The router is another one after every step.
  }, [path, router.isReady]);
};

// Sends guests to sign in, and back here afterwards. Returns nothing until it is
// known that somebody is signed in.
export const useRequiredAccount = (): PlatformAccount | undefined => {
  const router = useRouter();
  const { known, account } = useSession();
  // From the time that it is known. The address changes while the page leaves.
  const [from, setFrom] = useState('');
  const isGuest = known && !account;
  useEffect(() => {
    if (isGuest && router.isReady) setFrom(current => current || router.asPath);
  }, [isGuest, router.isReady, router.asPath]);
  useGoTo(isGuest && from && withNext('/signin', from));

  return account;
};

// Where the address asks to go after signing in.
export const useNextPath = () => {
  const { pathname, query } = useRouter();
  return safeNext(query.next, pathname);
};
