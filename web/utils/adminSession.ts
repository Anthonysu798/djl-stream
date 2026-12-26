import { ADMIN_CSRF_HEADER } from './apis';

export const ADMIN_HOME = '/admin/';
const SIGN_IN_PAGE = '/admin/login';

export type SignInResult = { type: 'ok' | 'wrongPassword' | 'tooMany' | 'unreachable' };

const post = (path: string, body?: object) =>
  fetch(path, {
    method: 'POST',
    credentials: 'same-origin',
    headers: { 'Content-Type': 'application/json', [ADMIN_CSRF_HEADER]: '1' },
    body: body && JSON.stringify(body),
  });

export async function signIn(password: string): Promise<SignInResult> {
  try {
    const response = await post('/api/admin/login', { password });
    if (response.ok) return { type: 'ok' };
    if (response.status === 401) return { type: 'wrongPassword' };
    if (response.status === 429) return { type: 'tooMany' };
  } catch {
    // Offline, or the server is down.
  }
  return { type: 'unreachable' };
}

// Answers whether the server ended the session.
export async function signOut(): Promise<boolean> {
  try {
    return (await post('/api/admin/logout')).ok;
  } catch {
    return false;
  }
}

// Where to go after signing in. Anything but a page of this admin leads home,
// so a prepared link cannot send someone to another site with this one's name
// on the sign-in page.
export function adminDestination(next: unknown): string {
  if (typeof next !== 'string') return ADMIN_HOME;
  let url: URL;
  try {
    url = new URL(next, window.location.origin);
  } catch {
    return ADMIN_HOME;
  }
  const stays =
    url.origin === window.location.origin &&
    url.pathname.startsWith(ADMIN_HOME) &&
    !url.pathname.startsWith(SIGN_IN_PAGE);
  return stays ? url.pathname + url.search : ADMIN_HOME;
}
