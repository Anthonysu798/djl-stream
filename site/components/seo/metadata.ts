import type { Metadata } from 'next';
import { absolute, site } from '@/lib/site';

type Page = {
  // Address below the site's root, such as `/docs/obs/`.
  path: string;
  title: string;
  description: string;
  // Address of a Markdown copy of the page.
  markdown?: string;
  // Use the title as it is, without the name of the site behind it.
  bare?: boolean;
};

// Next replaces `openGraph` as a whole, so a page that sets only its title would
// lose the picture. This fills in all of it.
export const pageMetadata = ({ path, title, description, markdown, bare }: Page): Metadata => ({
  title: bare ? { absolute: title } : title,
  description,
  alternates: {
    canonical: absolute(path),
    ...(markdown && { types: { 'text/markdown': absolute(markdown) } }),
  },
  openGraph: {
    type: 'website',
    siteName: site.name,
    locale: 'en_US',
    url: absolute(path),
    title,
    description,
    images: [
      {
        url: absolute('/og.png'),
        width: 1200,
        height: 630,
        alt: 'DJL Stream, the live streaming platform you own, with the address and stream key to enter in OBS',
      },
    ],
  },
});
