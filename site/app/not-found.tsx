import type { Metadata } from 'next';
import Link from 'next/link';
import { SearchButton } from '@/components/docs/search';
import { ButtonLink } from '@/components/ui/button';
import { groups } from '@/lib/docs/map';

export const metadata: Metadata = {
  title: 'Page not found',
  description: 'This address has no page. Go to the start page or search the documentation.',
};

const NotFound = () => (
  <div className="shell pt-32 pb-24 md:pt-40">
    <h1 className="max-w-2xl text-[clamp(2.25rem,1.6rem+3vw,3.75rem)] leading-[1.05] tracking-[-0.035em]">
      There is no page at this address
    </h1>
    <p className="mt-5 max-w-xl text-lg text-text-2">
      The address may be mistyped, or the page has moved. Search the docs, or pick up from one of
      these.
    </p>
    <div className="mt-8 flex flex-wrap items-center gap-3">
      <ButtonLink href="/">Go to the start page</ButtonLink>
      <SearchButton className="h-11 rounded-full pr-5 md:h-10" />
    </div>
    <nav
      aria-label="Documentation"
      className="mt-16 grid gap-x-10 gap-y-8 sm:grid-cols-2 lg:grid-cols-4"
    >
      {groups.map(({ title, pages }) => (
        <div key={title}>
          <h2 className="text-[0.9375rem]">{title}</h2>
          <ul className="mt-2">
            {pages.map(({ slug, label }) => (
              <li key={slug}>
                <Link
                  href={`/docs/${slug}/`}
                  className="inline-flex min-h-11 items-center text-text-2 underline decoration-transparent underline-offset-4 transition-colors duration-150 hover:text-text hover:decoration-text-3 md:min-h-9"
                >
                  {label}
                </Link>
              </li>
            ))}
          </ul>
        </div>
      ))}
    </nav>
  </div>
);

export default NotFound;
