import { Fragment, type ReactNode } from 'react';
import { CopyButton } from '@/components/ui/copy-button';
import { cn } from '@/lib/cn';

const parts =
  /(?<comment>(?:^|(?<=\s))(?:\/\/|#).*$)|(?<string>'[^'\n]*'|"[^"\n]*"|`[^`\n]*`)|(?<word>\b(?:import|from|export|const|return|if|curl)\b)|(?<mark>[{}()[\],;:=<>/\\|&!?.]+)/gm;

const tone: Record<string, string> = {
  comment: 'text-text-3',
  string: 'text-text',
  word: 'font-medium text-text',
  mark: 'text-text-3',
};

// Three shades are enough to read a dozen lines, and none of them is ember.
const shade = (code: string) => {
  const out: ReactNode[] = [];
  let at = 0;
  for (const match of code.matchAll(parts)) {
    if (match.index > at) out.push(code.slice(at, match.index));
    const kind = Object.entries(match.groups ?? {}).find(([, text]) => text !== undefined)?.[0];
    out.push(
      <span key={match.index} className={kind && tone[kind]}>
        {match[0]}
      </span>,
    );
    at = match.index + match[0].length;
  }
  out.push(code.slice(at));
  return out;
};

// Keeps an option and its value on one line when a command wraps.
const option = /(-{1,2}[a-z][\w-]* (?!-)\S+)/g;
const command = (code: string) =>
  code.split(option).map((part, i) =>
    i % 2 ? (
      <span key={i} className="inline-block max-w-full">
        {shade(part)}
      </span>
    ) : (
      <Fragment key={i}>{shade(part)}</Fragment>
    ),
  );

type Props = {
  code: string;
  // Says what the block is, for people who can't see it.
  label: string;
  copy?: boolean;
  wrap?: boolean;
  className?: string;
};

export const Code = ({ code, label, copy, wrap, className }: Props) => (
  <div className={cn('flex items-start', className)}>
    <pre
      role="region"
      aria-label={label}
      tabIndex={0}
      className={cn(
        'min-w-0 flex-1 overflow-x-auto p-5 font-mono text-[0.8125rem] leading-[1.75] text-text-2 -outline-offset-2 [scrollbar-width:thin]',
        copy && 'pr-2',
        wrap && 'break-words whitespace-pre-wrap',
      )}
    >
      <code>{wrap ? command(code) : shade(code)}</code>
    </pre>
    {copy && <CopyButton text={code} label={`Copy: ${label}`} className="m-1.5 md:m-3" />}
  </div>
);
