import { atom } from 'jotai';

// The address that asked for a new password. It goes from page to page here and
// not in the address bar, where it would stay in the history.
export const resetEmailAtom = atom('');

// The address somebody typed to sign in, so that they don't type it again when
// they forgot the password.
export const typedEmailAtom = atom('');
