'use client';

import { useState } from 'react';
import { CopyButton } from '@/components/ui/copy-button';
import { cn } from '@/lib/cn';
import { Picture } from '../control-room/picture';
import { Wrapped } from '../developers/code';
import { Segments } from './controls';

type Kind = 'video' | 'readwrite' | 'readonly';

const kinds: Record<Kind, { label: string; path: string; size: string; note: string }> = {
  video: {
    label: 'Player',
    path: '/embed/video',
    size: 'width="720" height="405" allowfullscreen',
    note: 'The player on its own.',
  },
  readwrite: {
    label: 'Chat',
    path: '/embed/chat/readwrite',
    size: 'width="360" height="600"',
    note: 'The whole chat, with a place to write.',
  },
  readonly: {
    label: 'Chat, read only',
    path: '/embed/chat/readonly',
    size: 'width="360" height="600"',
    note: 'Messages without a way to write. It suits an overlay in your broadcast.',
  },
};

const lines = [
  ['Marlow', 'text-user-5', 'evening all'],
  ['ines k', 'text-user-2', 'made it in time for side B'],
  ['tapehead', 'text-user-3', 'the low end on this is lovely'],
];

const Text = ({ className }: { className?: string }) => (
  <span className={cn('block h-2 rounded-full bg-raised', className)} />
);

export const Embeds = () => {
  const [kind, setKind] = useState<Kind>('video');
  const { path, size, note } = kinds[kind];
  const code = `<iframe src="https://your-server${path}" ${size}></iframe>`;

  return (
    <div className="flex flex-1 flex-col gap-5">
      <Segments
        label="What to embed"
        value={kind}
        options={(Object.keys(kinds) as Kind[]).map(value => ({
          value,
          label: kinds[value].label,
        }))}
        onChange={setKind}
      />
      {/* A page of someone else's, with the frame in it. */}
      <div
        aria-hidden="true"
        className="grid flex-1 grid-cols-[minmax(0,5fr)_minmax(0,7fr)] content-center gap-x-7 border-t pt-6 max-sm:grid-cols-[minmax(0,1fr)]"
      >
        <div className="grid content-start gap-3 max-sm:hidden">
          <p className="mb-1 text-[0.9375rem] font-medium">Notes from the record shop</p>
          <Text />
          <Text className="w-11/12" />
          <Text className="w-4/5" />
          <Text className="mt-3" />
          <Text className="w-3/4" />
        </div>
        <div className="grid min-h-44">
          <div
            className={cn(
              'relative aspect-video self-center overflow-hidden rounded-chip transition-opacity duration-200 [grid-area:1/1]',
              kind !== 'video' && 'opacity-0',
            )}
          >
            <Picture playing={false} />
          </div>
          <div
            className={cn(
              'flex flex-col justify-end gap-2 rounded-chip bg-bg p-3 text-[0.8125rem] leading-snug shadow-[inset_0_0_0_1px_var(--color-line)] transition-opacity duration-200 [grid-area:1/1]',
              kind === 'video' && 'opacity-0',
            )}
          >
            {lines.map(([name, color, text]) => (
              <p key={name}>
                <span className={cn('block font-semibold', color)}>{name}</span>
                {text}
              </p>
            ))}
            <span
              className={cn(
                'mt-1 flex h-9 items-center rounded-full bg-raised px-3.5 text-text-3',
                kind === 'readonly' && 'hidden',
              )}
            >
              Send a message
            </span>
          </div>
        </div>
      </div>
      <div className="border-t pt-4">
        <p className="text-[0.875rem] text-text-2" aria-live="polite">
          {note}
        </p>
        <div className="mt-1 -mr-2 flex items-start gap-2">
          <code className="min-w-0 flex-1 py-2.5 font-mono text-[0.8125rem] leading-relaxed text-text-2 md:py-1.5">
            <Wrapped code={code} />
          </code>
          <CopyButton text={code} label="Copy the iframe" />
        </div>
      </div>
    </div>
  );
};
