import { indexMarkdown } from '@/lib/docs/content';

export const dynamic = 'force-static';

export const GET = () =>
  new Response(indexMarkdown(), { headers: { 'Content-Type': 'text/markdown; charset=utf-8' } });
