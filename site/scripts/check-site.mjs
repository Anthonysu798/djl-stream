// Reads the finished site in out/ and fails when something a visitor, a search
// engine or an assistant would trip over is wrong. Run it after a build, with
// the same SITE_BASE_PATH and SITE_ORIGIN: node scripts/check-site.mjs [folder]
import { existsSync, readdirSync, readFileSync, statSync } from 'node:fs';
import { dirname, join, relative, resolve } from 'node:path';
import { fileURLToPath } from 'node:url';

const siteDir = resolve(dirname(fileURLToPath(import.meta.url)), '..');
const repoDir = resolve(siteDir, '..');
const out = resolve(process.argv[2] ?? join(siteDir, 'out'));
const base = process.env.SITE_BASE_PATH || '';
const origin = process.env.SITE_ORIGIN || 'https://anthonysu798.github.io';
const home = `${origin}${base}/`;

// Which files have each problem. A bad link in the footer is one problem, not
// one for every page.
const problems = new Map();
const problem = (file, message) =>
  problems.set(message, (problems.get(message) ?? new Set()).add(file));

const stop = message => {
  console.error(message);
  process.exit(1);
};

if (!existsSync(join(out, 'index.html'))) stop(`${out} has no index.html. Run the build first.`);

const files = readdirSync(out, { recursive: true, withFileTypes: true })
  .filter(entry => entry.isFile())
  .map(entry => relative(out, join(entry.parentPath, entry.name)));
const read = file => readFileSync(join(out, file), 'utf8');
const repo = file => readFileSync(join(repoDir, file), 'utf8');

// ---------------------------------------------------------------- HTML

const entities = { amp: '&', lt: '<', gt: '>', quot: '"', apos: "'", nbsp: '\u00a0' };
const decode = text =>
  text.replace(/&(#x[0-9a-f]+|#\d+|[a-z]+);/gi, (whole, name) => {
    if (name[0] !== '#') return entities[name] ?? whole;
    const code = name[1].toLowerCase() === 'x' ? parseInt(name.slice(2), 16) : +name.slice(1);
    return String.fromCodePoint(code);
  });

const attributesOf = source => {
  const attributes = {};
  for (const [, name, quoted, single, bare] of source.matchAll(
    /([^\s=>"'/]+)(?:\s*=\s*(?:"([^"]*)"|'([^']*)'|([^\s"'>]+)))?/g,
  )) {
    attributes[name.toLowerCase()] = decode(quoted ?? single ?? bare ?? '');
  }
  return attributes;
};

const strip = html =>
  decode(html.replace(/<(script|style)\b[\s\S]*?<\/\1>/gi, '').replace(/<[^>]*>/g, ' '))
    .replace(/\s+/g, ' ')
    .trim();

const contents = (html, tag) =>
  [...html.matchAll(new RegExp(`<${tag}\\b[^>]*>([\\s\\S]*?)</${tag}>`, 'gi'))].map(
    match => match[1],
  );

const parse = html => {
  const scripts = [];
  // Scripts, styles and comments can hold text that looks like tags.
  const markup = html.replace(
    /<!--[\s\S]*?-->|<(script|style)\b([^>]*)>([\s\S]*?)<\/\1>/gi,
    (whole, tag, attributes, body) => {
      if (tag?.toLowerCase() === 'script') scripts.push({ ...attributesOf(attributes), body });
      return tag ? `<${tag}${attributes}></${tag}>` : '';
    },
  );
  const tags = [...markup.matchAll(/<([a-z][\w-]*)((?:"[^"]*"|'[^']*'|[^>"'])*)>/gi)].map(
    ([, tag, attributes]) => ({ ...attributesOf(attributes), tag: tag.toLowerCase() }),
  );
  return { markup, tags, scripts };
};

const pages = new Map(
  files.filter(file => file.endsWith('.html')).map(file => [file, parse(read(file))]),
);
const isMissingPage = file => /^(404|_not-found)(\.html|\/)/.test(file);
const ids = new Map(
  [...pages].map(([file, page]) => [file, new Set(page.tags.map(tag => tag.id))]),
);
const addressOf = file => home + file.replace(/(^|\/)index\.html$/, '$1');

// ---------------------------------------------------------------- addresses

const canonicalOf = page =>
  page.tags.filter(tag => tag.tag === 'link' && tag.rel === 'canonical').map(tag => tag.href);
const builtFor = canonicalOf(pages.get('index.html'))[0];
if (builtFor && builtFor !== home) {
  stop(
    `The start page says it lives at ${builtFor}, but SITE_ORIGIN and SITE_BASE_PATH say ${home}. Build and check with the same values.`,
  );
}

const fileAt = path => {
  const file = decodeURIComponent(path).replace(/^\//, '');
  if (existsSync(join(out, file)) && statSync(join(out, file)).isFile()) return file;
  const folder = join(file, 'index.html');
  return existsSync(join(out, folder)) ? folder : undefined;
};

const githubFile = new RegExp(
  '^https://(?:github\\.com/Anthonysu798/djl-stream/(?:blob|tree|edit|raw)|raw\\.githubusercontent\\.com/Anthonysu798/djl-stream)/develop/([^#?]+)',
  'i',
);

// Checks one address as found on the page `from`.
const checkAddress = (from, value, what = 'link') => {
  if (/^(data|blob|mailto|tel):/i.test(value)) return;
  const inRepository = githubFile.exec(value);
  if (inRepository) {
    if (!existsSync(join(repoDir, decodeURIComponent(inRepository[1])))) {
      problem(from, `${what} to ${value}, which is not in the repository`);
    }
    return;
  }
  let url;
  try {
    url = new URL(value, addressOf(from));
  } catch {
    problem(from, `${what} "${value}" is not an address`);
    return;
  }
  if (url.origin !== new URL(origin).origin) return;
  if (!`${url.pathname}/`.startsWith(`${base}/`)) {
    // Another site can live on the same domain, but only a full address means it.
    if (!/^https?:/i.test(value)) problem(from, `${what} to ${value} lacks the prefix ${base}`);
    return;
  }
  const path = url.pathname.slice(base.length);
  const target = fileAt(path);
  if (!target) {
    problem(from, `${what} to ${value}, which doesn't exist`);
    return;
  }
  if (target.endsWith('index.html') && !path.endsWith('/') && !path.endsWith('index.html')) {
    problem(from, `${what} to ${value} needs a slash at the end`);
  }
  const anchor = decodeURIComponent(url.hash.slice(1));
  if (anchor && ids.has(target) && !ids.get(target).has(anchor)) {
    problem(from, `${what} to ${value}, but that page has no #${anchor}`);
  }
};

// ---------------------------------------------------------------- pages

const seen = { title: new Map(), description: new Map(), H1: new Map(), canonical: new Map() };
const unique = (file, kind, values) => {
  if (values.length !== 1 || !values[0]) {
    problem(file, values.length > 1 ? `has more than one ${kind}` : `has no ${kind}`);
    return;
  }
  const other = seen[kind].get(values[0]);
  if (other) problem(file, `has the same ${kind} as ${other}: "${values[0]}"`);
  else seen[kind].set(values[0], file);
};

const checkData = (file, value) => {
  if (Array.isArray(value)) value.forEach(item => checkData(file, item));
  else if (value && typeof value === 'object') {
    Object.entries(value).forEach(([key, item]) => {
      if (/^(aggregateRating|review|reviews)$/i.test(key)) problem(file, `JSON-LD has "${key}"`);
      if (
        key === '@type' &&
        [item].flat().some(type => /^(FAQPage|Review|AggregateRating)$/.test(type))
      )
        problem(file, `JSON-LD has the type ${item}`);
      checkData(file, item);
    });
  } else if (typeof value === 'string' && value.startsWith(origin)) {
    checkAddress(file, value, 'JSON-LD link');
  }
};

const canonicals = new Set();

pages.forEach((page, file) => {
  const meta = (key, name) =>
    page.tags.filter(tag => tag.tag === 'meta' && tag[key] === name).map(tag => tag.content);
  const missing = isMissingPage(file);

  if (!missing) {
    const head = page.markup.slice(0, page.markup.indexOf('</head>'));
    unique(file, 'title', contents(head, 'title').map(strip));
    unique(file, 'description', meta('name', 'description'));
    unique(file, 'H1', contents(page.markup, 'h1').map(strip));
    const canonical = canonicalOf(page);
    unique(file, 'canonical', canonical);
    canonicals.add(canonical[0]);
    if (canonical[0] && canonical[0] !== addressOf(file)) {
      problem(file, `canonical is ${canonical[0]}, but the page is at ${addressOf(file)}`);
    }
    const [ogUrl] = meta('property', 'og:url');
    if (ogUrl !== canonical[0]) problem(file, `og:url ${ogUrl} differs from ${canonical[0]}`);
    if (!meta('property', 'og:image').length) problem(file, 'has no og:image');
    if ([...meta('name', 'robots'), ...meta('name', 'googlebot')].some(v => /noindex/i.test(v))) {
      problem(file, 'is marked noindex');
    }
  } else if (!meta('name', 'robots').some(value => /noindex/i.test(value))) {
    problem(file, 'should be marked noindex');
  }

  const repeated = new Set();
  page.tags.forEach(({ id }) => {
    if (id && repeated.has(id)) problem(file, `uses the id "${id}" twice`);
    repeated.add(id);
  });

  page.tags.forEach(tag => {
    ['href', 'src', 'poster'].forEach(name => {
      if (tag[name] === undefined) return;
      if (tag.tag === 'a' && !tag[name]) problem(file, 'has a link without an address');
      else checkAddress(file, tag[name], tag.tag === 'a' ? 'link' : tag.tag);
    });
    [tag.srcset, tag.imagesrcset]
      .filter(Boolean)
      .forEach(set =>
        set.split(/,\s+/).forEach(item => checkAddress(file, item.trim().split(/\s+/)[0], tag.tag)),
      );
    const label = tag.property ?? tag.name;
    if (tag.tag === 'meta' && /^(og|twitter):(image|url|video)$/.test(label)) {
      checkAddress(file, tag.content, label);
    }
    [...(tag.style ?? '').matchAll(/url\((['"]?)([^)'"]+)\1\)/g)].forEach(match =>
      checkAddress(file, match[2], 'style'),
    );
  });

  page.scripts.forEach(script => {
    if (script.src) checkAddress(file, script.src, 'script');
    if (script.type !== 'application/ld+json') return;
    try {
      const data = JSON.parse(script.body);
      const roots = [data].flat();
      if (roots.some(root => !/^https?:\/\/schema\.org\/?$/.test(root['@context']))) {
        problem(file, 'JSON-LD has no schema.org @context');
      }
      if (roots.some(root => !root['@type'] && !root['@graph'])) {
        problem(file, 'JSON-LD has no @type');
      }
      checkData(file, data);
    } catch (error) {
      problem(file, `JSON-LD can't be read: ${error.message}`);
    }
  });
});

if (!pages.has('404.html')) problem('404.html', 'is missing');

files
  .filter(file => file.endsWith('.css'))
  .forEach(file =>
    [...read(file).matchAll(/url\((['"]?)([^)'"]+)\1\)/g)].forEach(match =>
      checkAddress(file, match[2], 'url()'),
    ),
  );

// ---------------------------------------------------------------- sitemap, robots, assistants

if (files.includes('sitemap.xml')) {
  const listed = [...read('sitemap.xml').matchAll(/<loc>([^<]*)<\/loc>/g)].map(m => decode(m[1]));
  listed.forEach(url => {
    if (!canonicals.has(url)) problem('sitemap.xml', `lists ${url}, which is no page's canonical`);
  });
  canonicals.forEach(url => {
    if (url && !listed.includes(url)) problem('sitemap.xml', `lacks ${url}`);
  });
  if (new Set(listed).size !== listed.length) problem('sitemap.xml', 'lists an address twice');
  [...read('sitemap.xml').matchAll(/<lastmod>([^<]*)<\/lastmod>/g)].forEach(([, date]) => {
    if (!(Date.parse(date) <= Date.now())) problem('sitemap.xml', `has the date ${date}`);
  });
} else problem('sitemap.xml', 'is missing');

files
  .filter(file => /(^|\/)robots\.txt$/.test(file))
  .forEach(file => problem(file, 'has no effect below the root of a domain, so remove it'));

if (!files.includes('llms.txt')) problem('llms.txt', 'is missing');
files
  .filter(file => file === 'llms.txt' || file.endsWith('.md'))
  .forEach(file => {
    const text = read(file).replace(/^```[\s\S]*?^```/gm, '');
    if (!text.startsWith('# ')) problem(file, "doesn't start with a title");
    [...text.matchAll(/\]\(([^)\s]+)\)|(?<!\]\()(https?:\/\/[^\s)`]+)/g)].forEach(match =>
      checkAddress(file, match[1] ?? match[2]),
    );
  });

// ---------------------------------------------------------------- picture for link previews

if (files.includes('og.png')) {
  const png = readFileSync(join(out, 'og.png'));
  const size = [png.readUInt32BE(16), png.readUInt32BE(20)].join('x');
  if (png.toString('latin1', 1, 4) !== 'PNG' || size !== '1200x630') {
    problem('og.png', `is ${size}, not 1200x630`);
  }
} else problem('og.png', 'is missing');

// ---------------------------------------------------------------- facts

files
  .filter(file => /\.(html|js|css|json|txt|md|xml|svg|map)$/.test(file))
  .forEach(file => {
    if (/owncast/i.test(read(file))) problem(file, 'contains the word Owncast');
  });

const siteFacts = readFileSync(join(siteDir, 'lib/site.ts'), 'utf8');
const readme = repo('README.md');
const guide = repo('docs/guide.md');
const first = (text, pattern) => pattern.exec(text)?.[1];

const version = first(siteFacts, /version: '([^']+)'/);
[
  ['config/constants.go', /StaticVersionNumber = "([^"]+)"/],
  ['openapi.yaml', /^ {2}version: ['"]?([^'"\s]+)/m],
].forEach(([file, pattern]) => {
  const other = first(repo(file), pattern);
  if (!version || version !== other) {
    problem('lib/site.ts', `says version ${version}, but ${file} says ${other}`);
  }
});

const docker = first(siteFacts, /dockerCommand = [`'"]([^`'"]+)[`'"]/)?.replace(
  '${site.image}',
  first(siteFacts, /image: '([^']+)'/),
);
if (!docker || !readme.includes(docker)) {
  problem('lib/site.ts', 'dockerCommand differs from the README');
}

// The commands, addresses, ports and paths on these pages have to be the ones
// in the README and the guide, with none missing.
const section = (text, heading) => {
  const [, after] = text.split(new RegExp(`^## ${heading}$`, 'm'));
  return after?.split(/^## /m)[0] ?? '';
};
const squash = text => text.replace(/\s+/g, ' ').trim();
const codeIn = markdown => [
  ...[...markdown.matchAll(/^```\w*\n([\s\S]*?)^```/gm)].map(match => squash(match[1])),
  ...[...markdown.replace(/^```[\s\S]*?^```/gm, '').matchAll(/`([^`\n]+)`/g)].map(m =>
    squash(m[1]),
  ),
];
const known = new Set([...codeIn(readme), ...codeIn(guide)]);
const numbers = text => new Set(text.match(/\b\d{4,5}\b/g));
const knownNumbers = numbers(readme + guide);

[
  ['docs/install/index.html', section(readme, 'Run it') + section(guide, 'Quick start')],
  ['docs/obs/index.html', section(guide, 'Going live')],
].forEach(([file, source]) => {
  const page = pages.get(file);
  if (!page) {
    problem(file, 'is missing');
    return;
  }
  if (!source.trim()) problem(file, 'has no source section in the README or the guide');
  const [article = ''] = contents(page.markup, 'article');
  const shown = contents(article, 'code').map(code => squash(decode(code.replace(/<[^>]*>/g, ''))));
  shown
    .filter(code => !known.has(code))
    .forEach(code => problem(file, `shows "${code}", which is not in the README or the guide`));
  codeIn(source)
    .filter(code => !shown.includes(code))
    .forEach(code => problem(file, `lacks "${code}" from the README or the guide`));
  numbers(strip(article)).forEach(number => {
    if (!knownNumbers.has(number)) {
      problem(file, `mentions ${number}, which is not in the README or the guide`);
    }
  });
});

if (files.includes('llms.txt')) {
  numbers(read('llms.txt')).forEach(number => {
    if (!knownNumbers.has(number)) {
      problem('llms.txt', `mentions ${number}, which is not in the README or the guide`);
    }
  });
}

// ---------------------------------------------------------------- result

if (problems.size) {
  problems.forEach((where, message) => {
    const [file, ...others] = where;
    const more = others.length ? ` (and ${others.length} more)` : '';
    console.error(`  ${file}${more}: ${message}`);
  });
  stop(`\n${problems.size} ${problems.size === 1 ? 'problem' : 'problems'} in ${out}`);
}
console.log(`${pages.size} pages for ${home} are in order.`);
