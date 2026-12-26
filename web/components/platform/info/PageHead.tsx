import { FC } from 'react';
import Head from 'next/head';
import { usePlatformInfo } from '../session';

export type PageHeadProps = {
  // What the page is about, without the name of the site. The start page has
  // none.
  title?: string;
  description?: string;
  // The address of a picture for previews of a link to the page.
  image?: string;
  // Keeps the page out of search engines, for what only its visitor should see.
  isPrivate?: boolean;
};

// The title of a page and what other sites show for a link to it. Sites that
// don't run scripts get the same from webserver/handlers/pageMetadata.go.
export const PageHead: FC<PageHeadProps> = ({ title, description, image, isPrivate = false }) => {
  const site = usePlatformInfo()?.name || 'DJL Stream';
  const fullTitle = title ? `${title} - ${site}` : site;
  return (
    <Head>
      <title key="title">{fullTitle}</title>
      <meta
        key="viewport"
        name="viewport"
        content="width=device-width, initial-scale=1, viewport-fit=cover"
      />
      <link key="icon" rel="icon" href="/favicon.ico" />
      <link key="touch-icon" rel="apple-touch-icon" href="/img/favicon/apple-icon-180x180.png" />
      <link key="manifest" rel="manifest" href="/manifest.json" />
      {description && <meta key="description" name="description" content={description} />}
      {isPrivate && <meta key="robots" name="robots" content="noindex" />}
      <meta key="og:type" property="og:type" content="website" />
      <meta key="og:site_name" property="og:site_name" content={site} />
      <meta key="og:title" property="og:title" content={title ?? site} />
      {description && <meta key="og:description" property="og:description" content={description} />}
      {image && <meta key="og:image" property="og:image" content={image} />}
      <meta
        key="twitter:card"
        name="twitter:card"
        content={image ? 'summary_large_image' : 'summary'}
      />
    </Head>
  );
};
