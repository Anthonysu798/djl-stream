import { Fragment } from 'react';
import { CopyButton } from '@/components/ui/copy-button';
import { cn } from '@/lib/cn';
import { Scroller } from './scroller';

const parts =
  /(?<comment>(?:^|(?<=\s))(?:\/\/|#).*$)|(?<string>'[^'\n]*'|"[^"\n]*"|`[^`\n]*`)|(?<word>\b(?:import|from|export|const|return|if|curl)\b)|(?<mark>[{}()[\],;:=<>/\\|&!?.]+)/gm;

const tone: Record<string, string> = {
  comment: 'text-text-3',
  string: 'text-text',
  word: 'font-medium text-text',
  mark: 'text-text-3',
};

type Cut = { text: string; look?: string };

// Three shades are enough to read a dozen lines, and none of them is ember.
const shade = (code: string) => {
  const out: Cut[] = [];
  let at = 0;
  for (const match of code.matchAll(parts)) {
    const kind = Object.entries(match.groups ?? {}).find(([, text]) => text !== undefined)?.[0];
    out.push({ text: code.slice(at, match.index) }, { text: match[0], look: kind && tone[kind] });
    at = match.index + match[0].length;
  }
  return [...out, { text: code.slice(at) }].filter(({ text }) => text);
};

const show = (cuts: Cut[]) =>
  cuts.map(({ text, look }, i) => (
    <span key={i} className={look}>
      {text}
    </span>
  ));

// What stays on one line: an option with the start of its value, and the last
// word with the backslash behind it.
const together = /((?<=^| )-{1,2}[a-z][\w-]* (?!-)\S{1,16}(?=[ /]|$)|(?<=^|[ /])\S{1,16} \\$)/;

// Everything else breaks at spaces. A long address that doesn't fit on a line of
// its own breaks after a slash and a long name after a hyphen, but never inside
// "djl-stream". Each word comes as the pieces it may break into.
const words = (line: string): string[][] =>
  line.split(together).flatMap((part, i) => {
    if (i % 2) return [[part]];
    return part.split(/(?<= )(?=[^ ])|(?<=[^ ])(?= )/).map(word => {
      if (word.length <= 24) return [word];
      return word
        .split(/(?<=\/)(?=[^/])/)
        .flatMap(piece =>
          piece.length > 28 ? piece.split(/(?<!djl)(?<=[a-z]-)(?=[a-z])/) : [piece],
        );
    });
  });

// Every line of the code is a block with a hanging indent, so what wraps can't
// be taken for a line of its own.
export const Wrapped = ({ code }: { code: string }) =>
  code.split('\n').map((line, i) => {
    const text = line.trimStart();
    const cuts = shade(text);
    // The next so many characters, in their shades.
    const take = (length: number) => {
      const mine: Cut[] = [];
      for (let left = length; left > 0;) {
        const cut = cuts[0];
        mine.push({ ...cut, text: cut.text.slice(0, left) });
        if (cut.text.length > left) cuts[0] = { ...cut, text: cut.text.slice(left) };
        else cuts.shift();
        left -= cut.text.length;
      }
      return show(mine);
    };
    return (
      <span
        key={i}
        style={{ paddingLeft: `${line.length - text.length + 2}ch`, textIndent: '-2ch' }}
        className="block wrap-anywhere"
      >
        {words(text).map((pieces, j) => (
          <Fragment key={j}>
            {pieces[0].trim() && <wbr />}
            <span className={cn(pieces.length > 1 && 'inline-block max-w-full indent-0 align-top')}>
              {pieces.map((piece, k) => (
                <Fragment key={k}>
                  {k > 0 && <wbr />}
                  <span className={cn(piece.length <= 30 && 'whitespace-nowrap')}>
                    {take(piece.length)}
                  </span>
                </Fragment>
              ))}
            </span>
          </Fragment>
        ))}
        {!text && '\u00a0'}
      </span>
    );
  });

type Props = {
  code: string;
  // Says what the block is, for people who can't see it.
  label: string;
  copy?: boolean;
  // For commands and settings. Programs keep their lines and scroll.
  wrap?: boolean;
  className?: string;
};

export const Code = ({ code, label, copy, wrap, className }: Props) => {
  const look = cn(
    'min-w-0 flex-1 p-4 font-mono text-[0.8125rem] leading-[1.75] text-text-2 sm:p-5',
    copy && 'pr-1 sm:pr-2',
  );
  return (
    <div className={cn('flex items-start', className)}>
      {wrap ? (
        <pre className={cn(look, 'whitespace-pre-wrap')}>
          <code>
            <Wrapped code={code} />
          </code>
        </pre>
      ) : (
        <Scroller label={label} className={look}>
          <code>{show(shade(code))}</code>
        </Scroller>
      )}
      {copy && <CopyButton text={code} label={`Copy: ${label}`} className="m-1 md:m-3" />}
    </div>
  );
};
