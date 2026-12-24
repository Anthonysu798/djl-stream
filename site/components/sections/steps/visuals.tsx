import Image from 'next/image';
import type { ReactNode } from 'react';
import { CopyButton } from '@/components/ui/copy-button';
import { asset } from '@/lib/site';

const typed = ['unzip djl-stream-*.zip -d djl-stream', 'cd djl-stream', './djl-stream'];

// What v0.4.0 prints on a first start, without the times.
const printed = [
  'DJL Stream v0.4.0-linux-64bit',
  'RTMP is accepting inbound streams on port 1935.',
  'plugins: 0 discovered',
  'Web server is listening on port 8080.',
  'Configure this server by visiting /admin.',
];

export const Terminal = () => (
  <figure className="tray">
    <div className="bg-bg p-5 font-mono text-[0.8125rem] leading-[1.9] md:p-7 md:text-sm md:leading-[1.95]">
      {typed.map(line => (
        <p key={line} className="break-words">
          <span className="text-text-3 select-none">$ </span>
          {line}
        </p>
      ))}
      <div className="mt-4 text-text-2">
        {printed.map(line => (
          <p key={line} className="grid grid-cols-[auto_minmax(0,1fr)] gap-3">
            <span className="text-text-3">INFO</span>
            <span className="break-words">{line}</span>
          </p>
        ))}
      </div>
      <span aria-hidden="true" className="mt-2 block h-[1.1em] w-[0.55em] bg-text-2" />
    </div>
    <figcaption className="px-3 pt-2.5 pb-1 text-[0.8125rem] text-text-3">
      Output of a first start, with the times left out
    </figcaption>
  </figure>
);

const Field = ({ name, children }: { name: string; children: ReactNode }) => (
  <div className="grid gap-x-5 gap-y-1.5 sm:grid-cols-[7.5rem_minmax(0,1fr)] sm:items-center">
    <dt className="text-[0.9375rem] text-text-2 sm:text-right">{name}</dt>
    <dd className="flex min-h-11 items-center justify-between gap-2 rounded-control bg-raised pl-4 text-[0.9375rem] shadow-[inset_0_0_0_1px_var(--color-line)]">
      {children}
    </dd>
  </div>
);

const settings = [
  ['Video', 'H.264'],
  ['Audio', 'AAC'],
  ['Rate control', 'CBR'],
  ['Keyframe interval', '2 s'],
];

export const Obs = () => (
  <figure className="tray">
    <div className="bg-bg p-5 md:p-7">
      <p className="mb-5 font-medium">Settings, Stream</p>
      <dl className="grid gap-4">
        <Field name="Service">Custom</Field>
        <Field name="Server">
          <span className="min-w-0 truncate font-mono text-[0.8125rem] md:text-sm">
            rtmp://your-server:1935/live
          </span>
          <CopyButton text="rtmp://your-server:1935/live" label="Copy the server address" />
        </Field>
        <Field name="Stream key">
          <span className="tracking-[0.2em]" aria-label="Hidden">
            ••••••••••••
          </span>
          <span className="pr-4 text-[0.8125rem] text-text-3">From your admin</span>
        </Field>
      </dl>
      <dl className="mt-7 grid grid-cols-2 gap-x-6 gap-y-3 border-t pt-5 sm:grid-cols-4">
        {settings.map(([name, value]) => (
          <div key={name}>
            <dt className="text-[0.8125rem] text-text-3">{name}</dt>
            <dd className="font-medium">{value}</dd>
          </div>
        ))}
      </dl>
    </div>
    <figcaption className="px-3 pt-2.5 pb-1 text-[0.8125rem] text-text-3">
      The fields to fill in, and the output settings that work best
    </figcaption>
  </figure>
);

export const Page = () => (
  <figure className="tray">
    <Image
      src={asset('/shots/viewer.webp')}
      width={1920}
      height={1200}
      alt="A public page while live: the picture, a Live badge and the title below it, and a chat beside it."
      className="h-auto w-full max-sm:hidden"
    />
    <Image
      src={asset('/shots/phone.webp')}
      width={780}
      height={1688}
      alt="A public page on a phone while live: the picture at the top, with the title and a Live badge below it."
      className="aspect-[4/5] w-full object-cover object-top sm:hidden"
    />
    <figcaption className="px-3 pt-2.5 pb-1 text-[0.8125rem] text-text-3">
      Your page, seconds after you start streaming
    </figcaption>
  </figure>
);
