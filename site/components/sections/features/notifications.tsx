'use client';

import Image from 'next/image';
import { useState, type ReactNode } from 'react';
import { cn } from '@/lib/cn';
import { asset } from '@/lib/site';
import { Segments } from './controls';

type Channel = 'fediverse' | 'browser' | 'discord';

const TITLE = 'Side B: two hours of dub and tape loops';
const ADDRESS = 'https://stream.example.com';

const Address = () => (
  <p className="truncate text-text-2 underline decoration-line-strong underline-offset-4">
    {ADDRESS}
  </p>
);

// The parts of each message, in the order the server writes them.
const channels: Record<Channel, { label: string; from: string; note: string; body: ReactNode }> = {
  fediverse: {
    label: 'Mastodon',
    from: '@lamplight@stream.example.com',
    note: 'A post to everyone who follows your server. Needs HTTPS on port 443.',
    body: (
      <>
        <p>I’ve gone live!</p>
        <p>{TITLE}</p>
        <p className="text-text-2">#music #vinyl #ambient</p>
        <Address />
      </>
    ),
  },
  browser: {
    label: 'Browser',
    from: 'Browser notification',
    note: 'Visitors turn it on from your channel. Needs HTTPS.',
    body: <p>On air, come and listen</p>,
  },
  discord: {
    label: 'Discord',
    from: 'Message in your channel',
    note: 'Paste the address of a webhook from your Discord channel.',
    body: (
      <>
        <p>On air, come and listen</p>
        <p>{TITLE}</p>
        <Address />
      </>
    ),
  },
};

const order = Object.keys(channels) as Channel[];

export const Notifications = () => {
  const [picked, setPicked] = useState<Channel>('fediverse');
  return (
    <div className="flex flex-1 flex-col gap-5">
      <Segments
        label="Way to tell people"
        value={picked}
        options={order.map(value => ({ value, label: channels[value].label }))}
        onChange={setPicked}
      />
      <div className="grid flex-1 grid-cols-[minmax(0,1fr)]" aria-live="polite">
        {order.map(channel => {
          const { from, note, body } = channels[channel];
          return (
            <div
              key={channel}
              className={cn(
                'flex flex-col justify-between gap-5 transition-opacity duration-200 [grid-area:1/1]',
                channel === picked ? 'opacity-100' : 'invisible opacity-0',
              )}
            >
              <div className="rounded-control bg-raised p-4 text-[0.9375rem]">
                <div className="mb-3 flex items-center gap-3 leading-snug">
                  <Image
                    src={asset('/img/logo.png')}
                    width={40}
                    height={40}
                    alt=""
                    className="size-10 shrink-0 rounded-chip object-contain"
                  />
                  <div className="min-w-0">
                    <p className="font-medium">Lamplight Radio</p>
                    <p className="truncate text-[0.8125rem] text-text-2">{from}</p>
                  </div>
                </div>
                <div className="grid gap-1">{body}</div>
              </div>
              <p className="text-[0.875rem] text-text-2">{note}</p>
            </div>
          );
        })}
      </div>
    </div>
  );
};
