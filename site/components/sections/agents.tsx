import { ArrowUpRight01Icon } from '@hugeicons/core-free-icons';
import type { ReactNode } from 'react';
import { Icon } from '@/components/ui/icon';
import { Section } from '@/components/ui/section';
import { asset, site } from '@/lib/site';
import { Illustration } from './agents/illustration';

const File = ({ href, children }: { href: string; children: ReactNode }) => (
  <a
    href={href}
    className="-my-2 inline-flex items-center gap-1 py-2 font-medium text-text underline decoration-line-strong underline-offset-4 transition-colors duration-150 hover:decoration-text"
  >
    {children}
    <Icon icon={ArrowUpRight01Icon} size={16} />
  </a>
);

const facts: { term: string; text: string; link?: ReactNode }[] = [
  {
    term: 'The API is written down',
    text: 'One OpenAPI file describes the paths, what they take and what they answer. Give it to your assistant and it can write the calls.',
    link: <File href={`${site.repo}/blob/develop/openapi.yaml`}>openapi.yaml</File>,
  },
  {
    term: 'So are the docs',
    text: 'A plain text index of this site, made for language models to read.',
    link: <File href={asset('/llms.txt')}>llms.txt</File>,
  },
  {
    term: 'Your server can call back',
    text: 'Webhooks report a new chat message, a new title or the start of a stream. Each one is signed, so your script can check that it came from your server.',
  },
];

export const Agents = () => (
  <Section
    id="assistants"
    title="Let an assistant lend a hand"
    lead="DJL Stream has no AI inside. It has a documented API, so an assistant or a script that can send HTTP requests can do the small jobs while you stream. You decide what it may do."
  >
    <Illustration />
    <dl className="mt-14 border-t md:mt-20">
      {facts.map(({ term, text, link }) => (
        <div
          key={term}
          className="grid gap-x-10 gap-y-1.5 border-b py-5 md:grid-cols-[minmax(0,5fr)_minmax(0,7fr)] md:py-6"
        >
          <dt className="text-[1.0625rem] font-semibold">{term}</dt>
          <dd className="max-w-[38rem] text-text-2">
            {text} {link}
          </dd>
        </div>
      ))}
    </dl>
  </Section>
);
