import { site } from '@/lib/site';

const file = (path: string) => `${site.repo}/blob/develop/${path}`;

const facts = [
  { name: 'MIT license', note: 'Read it in the repository', href: file('LICENSE') },
  { name: 'Linux and macOS', note: 'Or run the container', href: file('README.md#run-it') },
  {
    name: 'OBS and others',
    note: 'Anything that sends RTMP',
    href: file('docs/guide.md#going-live'),
  },
  {
    name: 'Several qualities',
    note: 'Players pick one that fits',
    href: file('docs/guide.md#video'),
  },
  {
    name: 'Many channels',
    note: 'Live at once, up to your limit',
    href: file('docs/guide.md#running-a-platform'),
  },
  { name: 'The Fediverse', note: 'Followable from Mastodon', href: file('FEDERATION.md') },
];

export const Facts = () => (
  <section aria-label="Facts, each with its source" className="shell pt-16 md:pt-24">
    <ul className="grid grid-cols-2 border-y sm:grid-cols-3 xl:grid-cols-6">
      {facts.map(({ name, note, href }) => (
        <li
          key={name}
          className="border-line max-sm:[&:nth-child(n+3)]:border-t sm:max-xl:[&:nth-child(n+4)]:border-t"
        >
          <a href={href} className="group block h-full py-5 pr-4 -outline-offset-2 md:py-6">
            <span className="block text-[0.9375rem] font-medium underline decoration-line-strong underline-offset-4 transition-colors duration-150 group-hover:decoration-text">
              {name}
            </span>
            <span className="mt-1 block text-[0.8125rem] leading-snug text-text-3">{note}</span>
          </a>
        </li>
      ))}
    </ul>
  </section>
);
