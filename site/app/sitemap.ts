import { join } from 'node:path';
import type { MetadataRoute } from 'next';
import { allPages } from '@/lib/docs/content';
import { lastCommit } from '@/lib/docs/lastmod';
import { absolute } from '@/lib/site';

export const dynamic = 'force-static';

const latest = (dates: (Date | undefined)[]) =>
  dates.every(date => date !== undefined) ? new Date(Math.max(...dates.map(Number))) : undefined;

const sitemap = (): MetadataRoute.Sitemap => {
  const pages = allPages();
  const root = join(/* turbopackIgnore: true */ process.cwd(), '..');
  return [
    {
      url: absolute('/'),
      lastModified: lastCommit(root, 'site/app/page.tsx', 'site/components', 'site/lib/site.ts'),
    },
    { url: absolute('/docs/'), lastModified: latest(pages.map(page => page.modified)) },
    ...pages.map(page => ({ url: absolute(page.path), lastModified: page.modified })),
  ];
};

export default sitemap;
