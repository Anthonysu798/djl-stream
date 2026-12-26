import { atom } from 'jotai';

// When a code was last sent to confirm an address, as far as this page knows.
// Whoever comes back later does not wait for another one.
export const codeSentAtAtom = atom(0);
