import Image from 'next/image';
import { Fragment, type ReactNode } from 'react';
import { CopyButton } from '@/components/ui/copy-button';
import { asset } from '@/lib/site';
import { Wrapped } from '../developers/code';

const typed = ['unzip djl-stream-*.zip -d djl-stream', 'cd djl-stream', './djl-stream'];

// What a new server prints on its first start, without the times. The password
// and the key were made up by a test server that is gone.
const rule = '-'.repeat(60);
const made = [
  ['Admin password:', 'UORFARAWA6RKDLNZYOHCI3OM6G'],
  ['Stream key:', 'SIYPMNC2642JK27R4VFMRTWDQV'],
];
const printed = [
  'Made an admin password for this new server and printed it once. To set another one, start with -adminpassword.',
  'RTMP is accepting inbound streams on port 1935.',
  'plugins: 0 discovered',
  'Web server is listening on port 8080.',
  'Configure this server by visiting /admin.',
];

const Info = ({ children }: { children: ReactNode }) => (
  <p className="grid grid-cols-[auto_minmax(0,1fr)] gap-3">
    <span className="text-text-3">INFO</span>
    <span>{children}</span>
  </p>
);

const Rule = () => (
  <p aria-hidden="true" className="overflow-hidden whitespace-nowrap text-text-3">
    {rule}
  </p>
);

export const Terminal = () => (
  <figure className="tray">
    <div className="bg-bg p-4 font-mono text-[0.75rem] leading-[1.7] sm:p-5 sm:text-[0.8125rem] md:px-7">
      {typed.map(line => (
        <p key={line} className="flex gap-2">
          <span className="text-text-3 select-none">$</span>
          <span className="min-w-0">
            <Wrapped code={line} />
          </span>
        </p>
      ))}
      <div className="mt-3 text-text-2">
        <Info>DJL Stream v0.4.0-linux-64bit</Info>
        <div className="my-3">
          <Rule />
          <p>This is a new server. Save these now, they are shown once:</p>
          <dl className="my-3 grid gap-x-3 gap-y-1 pl-[2ch] text-text sm:grid-cols-[auto_minmax(0,1fr)]">
            {made.map(([name, value]) => (
              <Fragment key={name}>
                <dt>{name}</dt>
                <dd className="font-medium">{value}</dd>
              </Fragment>
            ))}
          </dl>
          <p>You can change them in the admin, under Configure, Server.</p>
          <Rule />
        </div>
        {printed.map(line => (
          <Info key={line}>{line}</Info>
        ))}
      </div>
    </div>
    <figcaption className="px-4 pt-2.5 pb-1 text-[0.8125rem] text-text-3 sm:px-5 md:px-7">
      Output of a first start, with the times and the commit left out
    </figcaption>
  </figure>
);

const Field = ({ name, children }: { name: string; children: ReactNode }) => (
  <div className="grid grid-cols-[minmax(0,1fr)] gap-x-5 gap-y-1.5 sm:grid-cols-[7.5rem_minmax(0,1fr)] sm:items-center">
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
    <div className="bg-bg p-4 sm:p-5 md:p-7">
      <p className="mb-5 font-medium">Settings, Stream</p>
      <dl className="grid grid-cols-[minmax(0,1fr)] gap-4">
        <Field name="Service">Custom</Field>
        <Field name="Server">
          <span className="min-w-0 flex-1 py-2 font-mono text-[0.8125rem] leading-snug md:text-sm">
            <Wrapped code="rtmp://your-server:1935/live" />
          </span>
          <CopyButton text="rtmp://your-server:1935/live" label="Copy the server address" />
        </Field>
        <Field name="Stream key">
          <span aria-hidden="true" className="overflow-hidden tracking-[0.2em]">
            ••••••••
          </span>
          <span className="sr-only">Hidden.</span>
          <span className="shrink-0 pr-4 text-[0.8125rem] text-text-3">From the first start</span>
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
    <figcaption className="px-4 pt-2.5 pb-1 text-[0.8125rem] text-text-3 sm:px-5 md:px-7">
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
      className="aspect-square w-full object-cover object-top sm:hidden"
    />
    <figcaption className="pt-2.5 pb-1 text-[0.8125rem] text-text-3">
      Your page, seconds after you start streaming
    </figcaption>
  </figure>
);
