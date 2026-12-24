import { ArrowUpRight01Icon } from '@hugeicons/core-free-icons';
import type { ReactNode } from 'react';
import { Guard } from '@/components/ui/guard';
import { Icon } from '@/components/ui/icon';
import { Section } from '@/components/ui/section';
import { asset, site } from '@/lib/site';
import { Illustration } from './agents/illustration';

const File = ({ href, children }: { href: string; children: ReactNode }) => (
  <a
    href={href}
    className="-my-2 inline-flex items-center gap-1 py-2 font-medium whitespace-nowrap text-text underline decoration-line-strong underline-offset-4 transition-colors duration-150 hover:decoration-text"
  >
    {children}
    <Icon icon={ArrowUpRight01Icon} size={16} />
  </a>
);

export const Agents = () => (
  <Section
    id="assistants"
    title="Let an assistant lend a hand"
    lead={
      <>
        DJL Stream has no AI inside. It has a documented API, so an assistant or a script can do the
        small jobs while you stream. You decide what it may do. Give it{' '}
        <File href={`${site.repo}/blob/develop/openapi.yaml`}>openapi.yaml</File> for the requests
        and <File href={asset('/llms.txt')}>llms.txt</File> for the docs.
      </>
    }
  >
    <Guard>
      <Illustration />
    </Guard>
  </Section>
);
