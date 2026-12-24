import Link from 'next/link';
import { Breadcrumbs } from '@/components/docs/breadcrumbs';
import { Prose } from '@/components/docs/prose';
import { pageMetadata } from '@/components/seo/metadata';
import { introduction } from '@/lib/docs/content';
import { groups, index } from '@/lib/docs/map';

export const metadata = pageMetadata({
  path: '/docs/',
  title: index.title,
  description: index.description,
  markdown: '/docs/index.md',
});

const Docs = () => (
  <div className="min-w-0">
    <Breadcrumbs
      items={[
        { name: 'Home', path: '/' },
        { name: 'Docs', path: '/docs/' },
      ]}
    />
    <h1 className="mt-4 text-[clamp(2rem,1.5rem+2vw,2.75rem)] leading-[1.1] tracking-[-0.03em]">
      {index.h1}
    </h1>
    <div className="mt-4">
      <Prose>{introduction()}</Prose>
    </div>
    {groups.map(({ title, pages }) => (
      <section key={title} aria-label={title} className="mt-12">
        <h2 className="text-xl tracking-[-0.02em]">{title}</h2>
        <ul className="mt-3 grid gap-x-10 gap-y-7 border-t border-line pt-5 md:grid-cols-2">
          {pages.map(({ slug, title: name, description }) => (
            <li key={slug} className="relative">
              <Link
                href={`/docs/${slug}/`}
                className="font-medium underline decoration-transparent underline-offset-4 transition-[text-decoration-color] duration-150 after:absolute after:inset-0 hover:decoration-current"
              >
                {name}
              </Link>
              <p className="mt-1 text-[0.9375rem] text-text-2">{description}</p>
            </li>
          ))}
        </ul>
      </section>
    ))}
  </div>
);

export default Docs;
