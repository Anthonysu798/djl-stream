// Facts used across the site. The address and its prefix come from the build,
// so the same source works on GitHub Pages, a custom domain and localhost.
export const basePath = process.env.SITE_BASE_PATH || '';
const origin = process.env.SITE_ORIGIN || 'https://anthonysu798.github.io';

export const site = {
  name: 'DJL Stream',
  title: 'DJL Stream: the live streaming platform you own',
  description:
    'Open source live streaming platform for your own server. People sign up, get a channel with a chat and stream from OBS. One program, MIT licensed.',
  version: '0.7.0',
  repo: 'https://github.com/Anthonysu798/djl-stream',
  image: 'ghcr.io/anthonysu798/djl-stream',
} as const;

export const releases = `${site.repo}/releases/latest`;

// An absolute address for search engines and link previews.
export const absolute = (path = '/') => `${origin}${basePath}${path}`;

// A file from public/. next/link adds the prefix itself; plain tags do not.
export const asset = (path: string) => `${basePath}${path}`;

export const dockerCommand = `docker run -d --name djl-stream -p 8080:8080 -p 1935:1935 -v djl-stream-data:/app/data ${site.image}:latest`;

export const nav = [
  { label: 'How it works', href: '/#how' },
  { label: 'Features', href: '/#features' },
  { label: 'Developers', href: '/#developers' },
  { label: 'Compare', href: '/#compare' },
  { label: 'Docs', href: '/docs/' },
] as const;
