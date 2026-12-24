import { allPages, getPage } from '@/lib/docs/content';

export const dynamic = 'force-static';
export const dynamicParams = false;

export const generateStaticParams = () => allPages().map(({ slug }) => ({ slug }));

// A Markdown copy of the page, for assistants and other programs.
export const GET = async (_: Request, { params }: { params: Promise<{ slug: string }> }) =>
  new Response(getPage((await params).slug)?.page.markdown, {
    headers: { 'Content-Type': 'text/markdown; charset=utf-8' },
  });
