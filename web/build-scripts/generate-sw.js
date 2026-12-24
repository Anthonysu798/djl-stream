/* eslint-disable no-console, @typescript-eslint/no-require-imports */
// Generates the site's one service worker over the static export in out/, run
// by `npm run build` after `next build`. This replaces next-pwa, which was
// unmaintained and webpack-only (the build now uses Turbopack).
//
// The worker precaches the files the viewer and embed pages start with and
// shows push notifications. Everything else is fetched when it is needed and
// then kept by the browser, since the server marks hashed files as immutable.

const fs = require('fs');
const path = require('path');
const glob = require('glob');
const { generateSW } = require('workbox-build');

const outDir = path.join(__dirname, '..', 'out');
const VIEWER_PAGES = ['index.html', 'embed/**/index.html'];
const ADMIN_PAGES = ['admin/**/*.html'];
// The pages start with about 3 MB. More than this means that something heavy,
// such as admin code, reached the viewer.
const MAX_PRECACHE_BYTES = 5 * 1024 * 1024;

// The hashed files a page links to. The build names chunks after their content
// only, so the pages are the one place that says who uses what.
function linkedFiles(html) {
  return [...html.matchAll(/\s(?:src|href)="\/(_next\/static\/[^"?#]+)"/g)].map(([, file]) => file);
}

// Throws when the precache holds a file that only admin pages link to.
function assertNoAdminFiles(precachedUrls, viewerFiles, adminFiles) {
  const viewer = new Set(viewerFiles);
  const adminOnly = new Set(adminFiles.filter(file => !viewer.has(file)));
  if (adminOnly.size === 0) {
    throw new Error('found no admin files to check the precache against');
  }
  const leaked = precachedUrls.filter(url => adminOnly.has(url.slice(1)) || /admin/i.test(url));
  if (leaked.length > 0) {
    throw new Error(`admin files in the precache: ${leaked.slice(0, 5).join(', ')}`);
  }
}

function filesOf(patterns) {
  const pages = glob.sync(patterns, { cwd: outDir });
  const files = pages.flatMap(page =>
    linkedFiles(fs.readFileSync(path.join(outDir, page), 'utf8')),
  );
  return [...new Set(files)];
}

async function run() {
  if (!fs.existsSync(path.join(outDir, 'index.html'))) {
    throw new Error(`no static export found at ${outDir}, run next build first`);
  }

  const viewerFiles = filesOf(VIEWER_PAGES);
  let precachedUrls = [];
  const { count, size, warnings } = await generateSW({
    globDirectory: outDir,
    globPatterns: viewerFiles,
    swDest: path.join(outDir, 'sw.js'),
    // The push handlers. They were a worker of their own once, but a scope has
    // room for only one, so the two kept replacing each other. The file keeps
    // its name for browsers that still have that worker.
    importScripts: ['/serviceWorker.js'],
    skipWaiting: true,
    clientsClaim: true,
    // Manifest URLs are generated relative to out/, make them absolute.
    modifyURLPrefix: { '': '/' },
    // _next/static files are already content-hashed, no revision busting.
    dontCacheBustURLsMatching: /^\/_next\/static\//,
    manifestTransforms: [
      manifest => {
        precachedUrls = manifest.map(entry => entry.url);
        return { manifest };
      },
    ],
  });

  warnings.forEach(w => console.warn('[generate-sw]', w));

  // Fail the build loudly rather than ship a broken or leaky manifest.
  if (count !== viewerFiles.length || count < 10) {
    throw new Error(`precached ${count} of the ${viewerFiles.length} files the viewer links to`);
  }
  assertNoAdminFiles(precachedUrls, viewerFiles, filesOf(ADMIN_PAGES));
  if (size > MAX_PRECACHE_BYTES) {
    throw new Error(`the precache grew to ${size} bytes, find out what reached the viewer pages`);
  }
  console.log(`[generate-sw] precached ${count} files, ${(size / 1024 / 1024).toFixed(1)} MB`);
}

module.exports = { linkedFiles, assertNoAdminFiles };

if (require.main === module) {
  run().catch(err => {
    console.error('[generate-sw]', err);
    process.exit(1);
  });
}
