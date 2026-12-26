const BASE = 'https://this.site';

// Pages that only lead somewhere else.
const ENTRANCES = /^\/(signin|signup|forgot|reset)(\/|$)/;

const withoutSlash = (path: string) => path.replace(/\/+$/, '');

// Where to go after signing in. The address asks for it, so it can come from
// anywhere: only a path on this site counts, everything else is the home page.
// Give the page that asks, which is no place to go on to.
export const safeNext = (next: unknown, page = ''): string => {
  if (typeof next !== 'string' || !next.startsWith('/')) return '/';
  let url: URL;
  try {
    // The same reading as the browser's, in which "/\evil.com" is another site.
    url = new URL(next, BASE);
  } catch {
    return '/';
  }
  // "/.//evil.com" stays here, but its path alone would not.
  if (url.origin !== BASE || url.pathname.startsWith('//')) return '/';
  if (ENTRANCES.test(url.pathname) || withoutSlash(url.pathname) === withoutSlash(page)) {
    // From one of these pages to another, the place to go back to stays the same.
    return safeNext(url.searchParams.get('next'), page);
  }
  return url.pathname + url.search + url.hash;
};

// The address of a page for signing in or up that leads back to where somebody is.
export const withNext = (page: string, next: string): string => {
  const safe = safeNext(next, page);
  return safe === '/' ? page : `${page}?next=${encodeURIComponent(safe)}`;
};
