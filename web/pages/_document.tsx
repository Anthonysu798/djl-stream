/* eslint-disable react/no-danger */
import { readFileSync } from 'fs';
import { join } from 'path';
import { DocumentProps, Html, Head, Main, NextScript } from 'next/document';

// A stylesheet from this size on is linked, not inlined. In practice that is
// the pre-extracted Ant Design sheet: every page shares it, so inlining it
// would send it again on every visit instead of once per release.
const LINK_FROM_BYTES = 200 * 1024;

// Inlines the small css chunks into the exported HTML, which saves a request
// for each before the first paint. A large one stays a stylesheet link at its
// place in the order: the cascade does not change and the browser paints
// nothing before it has the sheet. Production-export only: the dev server keeps
// normal <link> tags (Turbopack dev serves css virtually, there is no file on
// disk to read).
class InlineStylesHead extends Head {
  getCssLinks(files: Parameters<Head['getCssLinks']>[0]) {
    if (process.env.NODE_ENV !== 'production') return super.getCssLinks(files);
    const { allFiles } = files;
    const { assetPrefix } = this.context;
    if (!allFiles || allFiles.length === 0) return null;
    return allFiles
      .filter(file => /\.css$/.test(file))
      .map(file => {
        const href = `${assetPrefix}/_next/${file}`;
        // The path is deliberately a static '.next': production builds always
        // emit there (the DJL_STREAM_DEV_DISTDIR override in next.config.js is
        // dev-phase only), and a dynamic path here makes Turbopack's file
        // tracing scan the whole project.
        const css = readFileSync(join(process.cwd(), '.next', file), 'utf-8');
        if (css.length >= LINK_FROM_BYTES) {
          // data-n-g is Next's mark for a sheet that stays across pages.
          return (
            <link key={file} rel="stylesheet" href={href} nonce={this.props.nonce} data-n-g="" />
          );
        }
        return (
          <style
            key={file}
            nonce={this.props.nonce}
            data-href={href}
            dangerouslySetInnerHTML={{
              // Rebase relative url() refs (fonts) against the css chunk's
              // real directory: inlined into the document they would resolve
              // from / and 404, silently dropping the web fonts.
              __html: css.replace(/url\((["']?)\.\.\//g, 'url($1/_next/static/'),
            }}
          />
        );
      });
  }
}

export default function Document({ __NEXT_DATA__: { page } }: DocumentProps) {
  // Embeds and the password page of a private stream are always dark.
  const hasChoices = !page.startsWith('/embed') && page !== '/private';
  return (
    <Html lang="en" suppressHydrationWarning>
      <InlineStylesHead />
      <body>
        {/* Blocking on purpose: it sets the theme before first paint. */}
        {/* eslint-disable-next-line @next/next/no-sync-scripts */}
        {hasChoices && <script src="/ui-boot.js" />}
        <Main />
        <NextScript />
      </body>
    </Html>
  );
}
