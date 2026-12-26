export const PRIVATE_PAGE = '/private/';
const ENDPOINT = '/api/access';

// What the server tells everyone, with and without the password.
export type StreamAccess = {
  private: boolean;
  signedIn: boolean;
  name?: string;
  // Only there when the owner shows it.
  online?: boolean;
};

export type PrivateSignInResult = 'ok' | 'wrong' | 'tooMany' | 'unreachable';

export async function getAccess(): Promise<StreamAccess> {
  const response = await fetch(ENDPOINT, { cache: 'no-store' });
  if (!response.ok) throw new Error(`the server answered ${response.status}`);
  return response.json();
}

export const isEmbedded = () => window.self !== window.top;

// Takes the password or the key of the guest link.
export async function signInToStream(
  credential: { password: string } | { guestKey: string },
): Promise<PrivateSignInResult> {
  try {
    const { ok, status } = await fetch(ENDPOINT, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ ...credential, embedded: isEmbedded() }),
    });
    if (ok) return 'ok';
    if (status === 401) return 'wrong';
    if (status === 429) return 'tooMany';
  } catch {
    // Offline, or the server is down.
  }
  return 'unreachable';
}

// The key of a guest link is the part of the address after the "#", which a
// browser never sends to any server. This takes it out of the address bar and
// the history as well.
export function takeGuestKey(): string {
  const key = window.location.hash.slice(1);
  if (key) {
    const clean = window.location.pathname + window.location.search;
    window.history.replaceState({ ...window.history.state, url: clean, as: clean }, '', clean);
  }
  return key;
}

// The page of the server's own stream, which is the one with the password.
const PRIVATE_CHANNEL = '/main/';

// Where to go with the password. Anything but another page of this server leads
// to the stream, so a prepared link cannot send someone to another site from here.
//
// The answer is a whole address. A path alone may start with two slashes, as
// that of "/.//example.org" does, and a browser takes what follows for a site.
export function privateDestination(next: string | null): string {
  if (!next) return PRIVATE_CHANNEL;
  let url: URL;
  try {
    url = new URL(next, window.location.origin);
  } catch {
    return PRIVATE_CHANNEL;
  }
  const stays = url.origin === window.location.origin && !url.pathname.startsWith('/private');
  return stays ? url.origin + url.pathname + url.search : PRIVATE_CHANNEL;
}

let isLeaving = false;

const leaveForPassword = (address: string) => {
  window.location.assign(address);
};

// Goes to the password page when an answer says that the stream has become
// private, or that the password was changed. It does not settle then, because
// the page that waits for the answer is about to be gone.
export async function checkPrivateStream(response: Response, leave = leaveForPassword) {
  if (response.status !== 401) return;
  const answer = await response
    .clone()
    .json()
    .catch(() => null);
  if (answer?.errorCode !== 'private_stream') return;

  if (!isLeaving) {
    isLeaving = true;
    const here = window.location.pathname + window.location.search;
    leave(here === '/' ? PRIVATE_PAGE : `${PRIVATE_PAGE}?next=${encodeURIComponent(here)}`);
  }
  await new Promise(() => {});
}
