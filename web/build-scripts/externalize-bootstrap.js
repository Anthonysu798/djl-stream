/* eslint-disable no-console, @typescript-eslint/no-require-imports */
// Next.js writes the code that starts each page into the page itself. The
// server's Content-Security-Policy only runs scripts from files, so the page
// would never start. This moves that code into files, run by `npm run build`
// after `next build`.
//
// It also fails the build when a page holds any other script the policy would
// block. The browser would only say so in its console.

const crypto = require('crypto');
const fs = require('fs');
const path = require('path');
const glob = require('glob');

const CHUNKS = '_next/static/chunks';
// As loose as a browser is about case and about what follows the closing name.
const SCRIPT = /<script\b([^>]*)>([\s\S]*?)<\/script\b[^>]*>/gi;
const BOOTSTRAP = /^\s*\(globalThis\["TURBOPACK"\]/;

const isBlocked = attributes =>
  !/\ssrc\s*=/i.test(attributes) &&
  !/\snonce="{{\.Nonce}}"/.test(attributes) &&
  !/\stype="application\/(ld\+)?json"/.test(attributes);

function externalize(html, save) {
  const result = html.replace(SCRIPT, (tag, attributes, code) =>
    isBlocked(attributes) && BOOTSTRAP.test(code)
      ? `<script${attributes} src="${save(code)}" async=""></script>`
      : tag,
  );
  const blocked = [...result.matchAll(SCRIPT)].filter(([, attributes]) => isBlocked(attributes));
  if (blocked.length > 0) {
    throw new Error(`a script the server's policy blocks: ${blocked[0][0].slice(0, 160)}`);
  }
  return result;
}

function run(outDir) {
  const files = new Set();
  const save = code => {
    const hash = crypto.createHash('sha256').update(code).digest('hex').slice(0, 16);
    const file = `${CHUNKS}/bootstrap-${hash}.js`;
    fs.writeFileSync(path.join(outDir, file), code);
    files.add(file);
    return `/${file}`;
  };
  const pages = glob.sync('**/*.html', { cwd: outDir });
  pages.forEach(page => {
    const file = path.join(outDir, page);
    try {
      fs.writeFileSync(file, externalize(fs.readFileSync(file, 'utf8'), save));
    } catch (error) {
      throw new Error(`[externalize-bootstrap] ${page} holds ${error.message}`);
    }
  });
  console.log(`[externalize-bootstrap] ${files.size} files for ${pages.length} pages`);
}

module.exports = { externalize };

if (require.main === module) {
  run(path.join(__dirname, '..', 'out'));
}
