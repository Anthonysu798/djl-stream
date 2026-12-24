import Image from 'next/image';
import Link from 'next/link';
import { asset, releases, site } from '@/lib/site';

const file = (path: string) => `${site.repo}/blob/develop/${path}`;

const columns = [
  {
    title: 'Get started',
    links: [
      { label: 'Install', href: '/docs/install/' },
      { label: 'Go live from OBS', href: '/docs/obs/' },
      { label: 'Stream in private', href: '/docs/private-stream/' },
      { label: 'Set up HTTPS', href: '/docs/https/' },
      { label: 'Troubleshooting', href: '/docs/troubleshooting/' },
    ],
  },
  {
    title: 'Build on it',
    links: [
      { label: 'Plugins and API', href: '/docs/integrations/' },
      { label: 'Embed on a website', href: '/docs/embed/' },
      { label: 'API description', href: file('openapi.yaml') },
      { label: 'llms.txt', href: asset('/llms.txt') },
    ],
  },
  {
    title: 'Project',
    links: [
      { label: 'Source code', href: site.repo },
      { label: 'Releases', href: `${site.repo}/releases` },
      { label: 'Report a problem', href: `${site.repo}/issues` },
      { label: 'Contribute', href: file('CONTRIBUTING.md') },
      { label: 'Security policy', href: file('docs/SECURITY.md') },
    ],
  },
];

const item =
  'inline-flex min-h-11 items-center text-[0.9375rem] text-text-2 underline decoration-transparent underline-offset-4 transition-colors duration-150 hover:text-text hover:decoration-line-strong md:min-h-8';

const FooterLink = ({ label, href }: { label: string; href: string }) =>
  // next/link is for pages. A file or another site gets a plain tag.
  href.startsWith('/docs') ? (
    <Link href={href} className={item}>
      {label}
    </Link>
  ) : (
    <a href={href} className={item}>
      {label}
    </a>
  );

export const Footer = () => (
  <footer className="border-t">
    <div className="shell pt-14 pb-10 md:pt-20">
      <div className="grid gap-x-10 gap-y-12 lg:grid-cols-[minmax(0,5fr)_minmax(0,8fr)]">
        <div>
          <Link href="/" className="inline-flex items-center gap-3 rounded-control">
            <Image
              src={asset('/img/mark.png')}
              width={40}
              height={40}
              alt=""
              className="size-10 object-contain"
            />
            <span className="text-lg font-semibold tracking-[-0.01em]">{site.name}</span>
          </Link>
          <p className="mt-4 max-w-xs text-text-2">
            A live streaming server you run yourself. Your page, your chat, your rules.
          </p>
        </div>
        <div className="grid grid-cols-2 gap-x-6 gap-y-10 sm:grid-cols-3">
          {columns.map(({ title, links }) => (
            <nav key={title} aria-label={title}>
              <p className="mb-1.5 text-[0.9375rem] font-medium">{title}</p>
              <ul>
                {links.map(link => (
                  <li key={link.label}>
                    <FooterLink {...link} />
                  </li>
                ))}
              </ul>
            </nav>
          ))}
        </div>
      </div>
      <div className="mt-14 flex flex-wrap items-center justify-between gap-x-10 border-t pt-5 text-[0.9375rem] text-text-2">
        <p className="max-md:py-2">
          Version{' '}
          <a
            href={releases}
            className="tabular-nums underline decoration-line-strong underline-offset-4 transition-colors duration-150 hover:text-text hover:decoration-text"
          >
            {site.version}
          </a>
        </p>
        <ul className="flex flex-wrap gap-x-6">
          <li>
            <FooterLink label="MIT license" href={file('LICENSE')} />
          </li>
          <li>
            <FooterLink label="Credits and notices" href={file('THIRD-PARTY-NOTICES.md')} />
          </li>
        </ul>
      </div>
    </div>
  </footer>
);
