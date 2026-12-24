import Link from 'next/link';
import type { ReactNode } from 'react';
import { DocsMenu, DocsSidebar, type NavGroup } from '@/components/docs/nav';
import { SearchButton } from '@/components/docs/search';
import { groups } from '@/lib/docs/map';

const nav: NavGroup[] = groups.map(({ title, pages }) => ({
  title,
  pages: pages.map(({ slug, label }) => ({ label, href: `/docs/${slug}/` })),
}));

const DocsLayout = ({ children }: { children: ReactNode }) => (
  <div
    data-docs
    className="shell grid gap-x-12 pt-24 pb-20 md:pt-28 lg:grid-cols-[14.5rem_minmax(0,1fr)]"
  >
    <div className="hidden lg:block">
      <div className="sticky top-24 -ml-3 max-h-[calc(100dvh-6rem)] overflow-y-auto py-1 pr-1 pb-8 pl-1">
        <SearchButton className="mb-7 w-full" />
        <DocsSidebar groups={nav} />
      </div>
    </div>
    <div className="mb-8 flex flex-wrap items-center gap-2 lg:hidden">
      <DocsMenu groups={nav} />
      <SearchButton className="flex-1" />
      <Link
        href="/docs/"
        className="hidden min-h-11 items-center font-medium underline underline-offset-4 noscript:inline-flex"
      >
        All pages
      </Link>
    </div>
    {children}
  </div>
);

export default DocsLayout;
