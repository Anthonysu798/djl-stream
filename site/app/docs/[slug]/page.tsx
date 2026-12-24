import { ArrowLeft02Icon, ArrowRight02Icon, PencilEdit02Icon } from '@hugeicons/core-free-icons';
import type { Metadata } from 'next';
import Link from 'next/link';
import { notFound } from 'next/navigation';
import { Breadcrumbs } from '@/components/docs/breadcrumbs';
import { Prose } from '@/components/docs/prose';
import { Toc, TocDisclosure } from '@/components/docs/toc';
import { pageMetadata } from '@/components/seo/metadata';
import { Icon } from '@/components/ui/icon';
import { cn } from '@/lib/cn';
import { allPages, getPage, type DocsPage } from '@/lib/docs/content';

type Props = { params: Promise<{ slug: string }> };

export const dynamicParams = false;

export const generateStaticParams = () => allPages().map(({ slug }) => ({ slug }));

export const generateMetadata = async ({ params }: Props): Promise<Metadata> => {
  const found = getPage((await params).slug);
  if (!found) return {};
  const { path, title, description } = found.page;
  return pageMetadata({ path, title, description, markdown: `${path}index.md` });
};

const Step = ({ page, back }: { page: DocsPage; back?: boolean }) => (
  <Link
    href={page.path}
    rel={back ? 'prev' : 'next'}
    className={cn(
      'panel flex items-center gap-4 px-5 py-4 transition-colors duration-150 hover:bg-raised',
      back ? 'sm:col-start-1' : 'justify-end text-right sm:col-start-2',
    )}
  >
    {back && <Icon icon={ArrowLeft02Icon} className="shrink-0 text-text-3" />}
    <span className="min-w-0">
      <span className="block text-[0.8125rem] text-text-3">{back ? 'Previous' : 'Next'}</span>
      <span className="block font-medium">{page.label}</span>
    </span>
    {!back && <Icon icon={ArrowRight02Icon} className="shrink-0 text-text-3" />}
  </Link>
);

const Page = async ({ params }: Props) => {
  const found = getPage((await params).slug);
  if (!found) notFound();
  const { page, previous, next } = found;
  const hasContents = page.headings.length > 1;

  return (
    <div className="grid min-w-0 gap-x-12 xl:grid-cols-[minmax(0,1fr)_12.5rem]">
      <article className="max-w-[43rem] min-w-0">
        <Breadcrumbs
          items={[
            { name: 'Home', path: '/' },
            { name: 'Docs', path: '/docs/' },
            { name: page.label, path: page.path },
          ]}
        />
        <h1 className="mt-4 text-[clamp(2rem,1.5rem+2vw,2.75rem)] leading-[1.1] tracking-[-0.03em]">
          {page.h1}
        </h1>
        {page.intro && <p className="mt-5 text-lg text-text-2 md:text-xl">{page.intro}</p>}
        {hasContents && (
          <div className="xl:hidden">
            <TocDisclosure key={page.slug} headings={page.headings} />
          </div>
        )}
        <div className="mt-8">
          <Prose>{page.body}</Prose>
        </div>
        <a
          href={page.editUrl}
          className="mt-14 inline-flex min-h-11 items-center gap-2 text-[0.9375rem] text-text-2 underline decoration-text-3 underline-offset-4 transition-colors duration-150 hover:text-text"
        >
          <Icon icon={PencilEdit02Icon} />
          Edit this page on GitHub
        </a>
        <nav aria-label="Previous and next page" className="mt-6 grid gap-3 sm:grid-cols-2">
          {previous && <Step page={previous} back />}
          {next && <Step page={next} />}
        </nav>
      </article>
      {hasContents && (
        <div className="hidden xl:block">
          <div className="sticky top-24 max-h-[calc(100dvh-6rem)] overflow-y-auto p-1 pb-8">
            <Toc key={page.slug} headings={page.headings} />
          </div>
        </div>
      )}
    </div>
  );
};

export default Page;
