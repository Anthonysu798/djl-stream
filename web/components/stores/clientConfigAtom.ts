import { atom } from 'jotai';
import { makeEmptyClientConfig } from '../../interfaces/client-config.model';

// How the server's own channel is set up. In a file of its own, because the theme
// around every page reads it, and most pages have no use for the rest of the
// store.
export const clientConfigStateAtom = atom(makeEmptyClientConfig());
