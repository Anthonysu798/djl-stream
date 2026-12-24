import { absolute, releases, site } from '@/lib/site';

const JsonLd = ({ data }: { data: Record<string, unknown> }) => (
  <script
    type="application/ld+json"
    dangerouslySetInnerHTML={{
      __html: JSON.stringify({ '@context': 'https://schema.org', ...data }).replace(
        /</g,
        '\\u003c',
      ),
    }}
  />
);

// For the landing page.
export const SoftwareApplicationJsonLd = () => (
  <JsonLd
    data={{
      '@type': 'SoftwareApplication',
      name: site.name,
      description: site.description,
      url: absolute('/'),
      image: absolute('/img/logo.png'),
      applicationCategory: 'MultimediaApplication',
      operatingSystem: 'Linux, macOS',
      softwareVersion: site.version,
      softwareRequirements: 'ffmpeg',
      softwareHelp: { '@type': 'CreativeWork', url: absolute('/docs/') },
      downloadUrl: releases,
      license: `${site.repo}/blob/develop/LICENSE`,
      sameAs: site.repo,
      offers: { '@type': 'Offer', price: 0, priceCurrency: 'USD' },
    }}
  />
);

export type Crumb = { name: string; path: string };

export const BreadcrumbJsonLd = ({ items }: { items: Crumb[] }) => (
  <JsonLd
    data={{
      '@type': 'BreadcrumbList',
      itemListElement: items.map(({ name, path }, i) => ({
        '@type': 'ListItem',
        position: i + 1,
        name,
        item: absolute(path),
      })),
    }}
  />
);
