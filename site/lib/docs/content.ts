import { existsSync, readFileSync, statSync } from 'node:fs';
import { join, posix } from 'node:path';
import type { Element, Nodes, Root } from 'hast';
import type { Nodes as MdNodes } from 'mdast';
import rehypeRaw from 'rehype-raw';
import rehypeSlug from 'rehype-slug';
import remarkGfm from 'remark-gfm';
import remarkParse from 'remark-parse';
import remarkRehype from 'remark-rehype';
import { unified } from 'unified';
import { absolute, site } from '@/lib/site';
import { lastChange } from './lastmod';
import { groups, index, type PageEntry, type Part } from './map';

export type Heading = { id: string; text: string; depth: number };
export type SearchEntry = {
  page: string;
  heading: string;
  url: string;
  text: string;
  keywords?: string;
};
export type DocsPage = Omit<PageEntry, 'h1'> & {
  h1: string;
  group: string;
  path: string;
  body: string;
  markdown: string;
  headings: Heading[];
  editUrl: string;
  modified?: Date;
};

const root = join(/* turbopackIgnore: true */ process.cwd(), '..');
const guideFile = 'docs/guide.md';

const fail = (message: string): never => {
  throw new Error(`Documentation: ${message}`);
};

const markdown = unified().use(remarkParse).use(remarkGfm);
const html = unified()
  .use(remarkParse)
  .use(remarkGfm)
  .use(remarkRehype, { allowDangerousHtml: true })
  .use(rehypeRaw)
  .use(rehypeSlug);

export const toHast = (text: string): Root => html.runSync(html.parse(text)) as Root;

const walk = <T extends Nodes | MdNodes>(node: T, visit: (node: T) => void) => {
  visit(node);
  if ('children' in node) node.children.forEach(child => walk(child as T, visit));
};

const blocks = new Set(['p', 'li', 'td', 'th', 'tr', 'pre', 'h2', 'h3']);

export const textOf = (node: Nodes): string => {
  if (node.type === 'text') return node.value;
  if (!('children' in node)) return '';
  const text = node.children.map(textOf).join('');
  return node.type === 'element' && blocks.has(node.tagName) ? `${text} ` : text;
};

const plain = (node: Nodes) => textOf(node).replace(/\s+/g, ' ').trim();

const headingsOf = (text: string) => {
  const found: (Heading & { start: number })[] = [];
  walk<Nodes>(toHast(text), node => {
    if (node.type !== 'element' || !/^h[1-6]$/.test(node.tagName)) return;
    found.push({
      id: String(node.properties.id),
      text: plain(node),
      depth: Number(node.tagName[1]),
      start: node.position?.start.offset ?? 0,
    });
  });
  return found;
};

type Edit = [start: number, end: number, text: string];

const applyEdits = (text: string, edits: Edit[]) =>
  [...edits]
    .sort((a, b) => b[0] - a[0])
    .reduce((out, [start, end, value]) => out.slice(0, start) + value + out.slice(end), text);

const read = (file: string) => {
  const text = readFileSync(join(root, file), 'utf8');
  return { text, headings: headingsOf(text) };
};

type Files = Record<Part['file'], ReturnType<typeof read>>;

// Cuts one section out of its file and moves its headings to the level they
// need on the page.
const cut = (files: Files, slug: string, part: Part) => {
  const { text, headings } = files[part.file];
  const matches = headings.filter(heading => heading.text === part.heading);
  if (matches.length !== 1) {
    fail(
      `${part.file} has ${matches.length ? 'more than one heading' : 'no heading'} "${part.heading}", which the page "${slug}" is made from. Update lib/docs/map.ts to match.`,
    );
  }
  const own = matches[0];
  const after = headings.slice(headings.indexOf(own) + 1);
  const next = after.find(heading => heading.depth <= own.depth);
  const end = next?.start ?? text.length;
  const inner = after.filter(heading => heading.start < end);
  const line = text.indexOf('\n', own.start);
  const shift = 2 - own.depth - (part.bare ? 1 : 0);

  let body = applyEdits(
    text.slice(line, end),
    inner.map(heading => {
      const at = heading.start - line;
      return [at, at + heading.depth, '#'.repeat(heading.depth + shift)];
    }),
  ).trim();

  if (part.only) {
    const { only } = part;
    body = markdown
      .parse(body)
      .children.map(node => body.slice(node.position?.start.offset, node.position?.end.offset))
      .filter(block => block.includes(only))
      .join('\n\n');
    if (!body) {
      fail(`no paragraph under "${part.heading}" in ${part.file} contains "${only}".`);
    }
  }
  if (part.replace) {
    const [from, to] = part.replace;
    if (!body.includes(from)) fail(`"${from}" is no longer under "${part.heading}".`);
    body = body.replace(from, () => to);
  }
  if (part.leads) body = body.replace(/^\*\*(.+?)\.\*\* /gm, '## $1\n\n');

  const lines = (offset: number) => text.slice(0, offset).split('\n').length;
  return {
    file: part.file,
    body: part.bare ? body : `## ${part.title ?? part.heading}\n\n${body}`,
    // Where each heading of the section came from, in order.
    origins:
      part.only || part.leads ? [] : [...(part.bare ? [] : [own.id]), ...inner.map(h => h.id)],
    own: part.only ? undefined : own.id,
    bare: part.bare,
    lines: [lines(own.start), lines(end) - 1] as const,
  };
};

// Points links at the new pages, and everything else in the repository at
// GitHub.
const relink = (
  files: Files,
  text: string,
  from: Part['file'],
  targets: Map<string, string>,
  format: (path: string) => string,
) => {
  const resolve = (url: string, image: boolean) => {
    if (/^[a-z][a-z+.-]*:/i.test(url)) return url;
    const [path, hash = ''] = url.split('#');
    const file = path ? posix.normalize(posix.join(posix.dirname(from), path)) : from;
    if (!existsSync(join(root, file))) fail(`${from} links to ${url}, which doesn't exist.`);
    if (hash && file in files) {
      if (!files[file as Part['file']].headings.some(heading => heading.id === hash)) {
        fail(`${from} links to ${url}, but ${file} has no such heading.`);
      }
      const target = targets.get(`${file}#${hash}`);
      if (target) return format(target);
    }
    if (file === guideFile) return format('/docs/');
    if (image)
      return `https://raw.githubusercontent.com/${new URL(site.repo).pathname.slice(1)}/develop/${file}`;
    const kind = statSync(join(root, file)).isDirectory() ? 'tree' : 'blob';
    return `${site.repo}/${kind}/develop/${file}${hash && `#${hash}`}`;
  };

  const edits: Edit[] = [];
  walk<MdNodes>(markdown.parse(text), node => {
    if (node.type !== 'link' && node.type !== 'image' && node.type !== 'definition') return;
    const start = node.position?.start.offset ?? 0;
    const end = node.position?.end.offset ?? 0;
    const at = text.slice(start, end).lastIndexOf(node.url);
    if (at < 0) return;
    edits.push([
      start + at,
      start + at + node.url.length,
      resolve(node.url, node.type === 'image'),
    ]);
  });
  return applyEdits(text, edits);
};

const build = () => {
  const files: Files = { 'README.md': read('README.md'), [guideFile]: read(guideFile) };
  const entries = groups.flatMap(group =>
    group.pages.map(entry => ({
      entry,
      group: group.title,
      path: `/docs/${entry.slug}/`,
      parts: entry.parts.map(part => cut(files, entry.slug, part)),
    })),
  );

  const used = new Set(entries.flatMap(page => page.parts.map(part => `${part.file}#${part.own}`)));
  files[guideFile].headings
    .filter(heading => heading.depth === 2 && !used.has(`${guideFile}#${heading.id}`))
    .forEach(heading =>
      fail(`"${heading.text}" in ${guideFile} is on no page. Add it to lib/docs/map.ts.`),
    );

  const targets = new Map<string, string>();
  entries.forEach(({ path, parts }) => {
    const ids = headingsOf(parts.map(part => part.body).join('\n\n')).map(heading => heading.id);
    parts.forEach(part => {
      if (part.bare) targets.set(`${part.file}#${part.own}`, path);
      const own = ids.splice(0, headingsOf(part.body).length);
      part.origins.forEach((origin, i) =>
        targets.set(`${part.file}#${origin}`, `${path}#${own[i]}`),
      );
    });
  });

  return entries.map(({ entry, group, path, parts }): DocsPage => {
    const h1 = entry.h1 ?? entry.title;
    const text = (format: (path: string) => string) =>
      parts.map(part => relink(files, part.body, part.file, targets, format)).join('\n\n');
    const body = text(target =>
      target.startsWith(`${path}#`) ? target.slice(path.length) : target,
    );
    const intro = entry.intro ? `${entry.intro}\n\n` : '';
    const dates = parts.map(part => lastChange(root, part.file, part.lines));
    return {
      ...entry,
      h1,
      group,
      path,
      body,
      markdown: `# ${h1}\n\n${intro}${text(absolute)}\n\n---\n\nWeb page: ${absolute(path)}\nAll pages: ${absolute('/llms.txt')}\n`,
      headings: headingsOf(body).map(({ id, text: label, depth }) => ({ id, text: label, depth })),
      editUrl: `${site.repo}/edit/develop/${parts[0].file}`,
      modified: dates.every(date => date !== undefined)
        ? new Date(Math.max(...dates.map(Number)))
        : undefined,
    };
  });
};

let built: DocsPage[] | undefined;

// Read again on every request while developing, so that edits to the guide show.
export const allPages = () => {
  if (process.env.NODE_ENV !== 'production') return build();
  built ??= build();
  return built;
};

export const getPage = (slug: string) => {
  const pages = allPages();
  const at = pages.findIndex(page => page.slug === slug);
  return at < 0 ? undefined : { page: pages[at], previous: pages[at - 1], next: pages[at + 1] };
};

// The first paragraph of the guide opens the documentation.
export const introduction = () => {
  const { text } = read(guideFile);
  const paragraph = markdown.parse(text).children.find(node => node.type === 'paragraph');
  return text.slice(paragraph?.position?.start.offset, paragraph?.position?.end.offset);
};

export const indexMarkdown = () =>
  [
    `# ${site.name} documentation`,
    introduction(),
    ...groups.map(
      ({ title, pages }) =>
        `## ${title}\n\n${pages
          .map(
            page =>
              `- [${page.title}](${absolute(`/docs/${page.slug}/index.md`)}): ${page.description}`,
          )
          .join('\n')}`,
    ),
  ].join('\n\n') + '\n';

export const searchEntries = (): SearchEntry[] =>
  allPages().flatMap(page => {
    const entries: SearchEntry[] = [
      {
        page: page.h1,
        heading: '',
        url: page.path,
        text: page.intro ?? '',
        keywords: page.keywords,
      },
    ];
    toHast(page.body).children.forEach(node => {
      if (node.type === 'element' && /^h[23]$/.test(node.tagName)) {
        entries.push({
          page: page.h1,
          heading: plain(node),
          url: `${page.path}#${(node as Element).properties.id}`,
          text: '',
        });
      } else {
        const last = entries[entries.length - 1];
        last.text = `${last.text} ${plain(node)}`.trim();
      }
    });
    return entries;
  });

export { index };
