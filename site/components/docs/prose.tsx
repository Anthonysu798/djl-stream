import { Link01Icon } from '@hugeicons/core-free-icons';
import type { Element, ElementContent } from 'hast';
import { toJsxRuntime, type Components, type ExtraProps } from 'hast-util-to-jsx-runtime';
import Link from 'next/link';
import type { ComponentProps } from 'react';
import { Fragment, jsx, jsxs } from 'react/jsx-runtime';
import { Icon } from '@/components/ui/icon';
import { textOf, toHast } from '@/lib/docs/content';
import { CodeBlock } from './code-block';
import './prose.css';

const Anchor = ({ href = '', children }: ComponentProps<'a'>) =>
  href.startsWith('/') ? <Link href={href}>{children}</Link> : <a href={href}>{children}</a>;

const heading = (Tag: 'h2' | 'h3') => {
  const Heading = ({ id, children, node }: ComponentProps<'h2'> & ExtraProps) => (
    <div className="prose-heading group">
      <Tag id={id}>{children}</Tag>
      <a
        href={`#${id}`}
        aria-label={`Link to “${node ? textOf(node).trim() : 'this section'}”`}
        className="grid size-8 shrink-0 place-items-center rounded-chip text-text-3 opacity-0 transition-opacity duration-150 group-hover:opacity-100 hover:text-text focus-visible:opacity-100 pointer-coarse:opacity-100"
      >
        <Icon icon={Link01Icon} size={16} />
      </a>
    </div>
  );
  return Heading;
};

const isElement = (node: ElementContent): node is Element => node.type === 'element';

const Pre = ({ node }: ExtraProps) => {
  const code = node?.children.find(isElement);
  const names = code?.properties.className;
  const lang = Array.isArray(names) ? String(names[0]).replace('language-', '') : undefined;
  return <CodeBlock code={code ? textOf(code) : ''} lang={lang} />;
};

const Table = ({ children, node }: ComponentProps<'table'> & ExtraProps) => {
  const head = node?.children.filter(isElement).find(({ tagName }) => tagName === 'thead');
  const row = head?.children.filter(isElement)[0];
  const columns = row?.children.filter(isElement).map(cell => textOf(cell).trim()) ?? [];
  return (
    <div
      role="group"
      tabIndex={0}
      aria-label={`Table: ${columns.join(', ')}`}
      className="prose-table"
    >
      <table>{children}</table>
    </div>
  );
};

// Short code stays on one line, so that `-rtmpport` doesn't break at its dash.
const Code = ({ children, node }: ComponentProps<'code'> & ExtraProps) => (
  <code className={node && textOf(node).length < 24 ? 'whitespace-nowrap' : undefined}>
    {children}
  </code>
);

const components: Partial<Components> = {
  code: Code,
  a: Anchor,
  h2: heading('h2'),
  h3: heading('h3'),
  pre: Pre,
  table: Table,
};

export const Prose = ({ children }: { children: string }) => (
  <div className="prose">
    {toJsxRuntime(toHast(children), {
      Fragment,
      jsx,
      jsxs,
      components,
      passNode: true,
      ignoreInvalidStyle: true,
    })}
  </div>
);
