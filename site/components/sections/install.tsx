import { Download04Icon, Key01Icon, LockPasswordIcon } from '@hugeicons/core-free-icons';
import { ButtonLink } from '@/components/ui/button';
import { Icon } from '@/components/ui/icon';
import { dockerCommand, releases, site } from '@/lib/site';
import { Code } from './developers/code';
import { Tabs } from './developers/tabs';

const List = ({ head, rows }: { head: [string, string]; rows: [string, string][] }) => (
  <dl className="border-t px-5 pt-4 pb-5">
    <div className="mb-2 flex justify-between gap-4 text-[0.8125rem] text-text-3">
      <dt>{head[0]}</dt>
      <dd>{head[1]}</dd>
    </div>
    {rows.map(([name, value]) => (
      <div
        key={value}
        className="flex flex-wrap items-baseline justify-between gap-x-4 py-1.5 text-[0.9375rem]"
      >
        <dt>{name}</dt>
        <dd className="font-mono text-[0.8125rem] text-text-2">{value}</dd>
      </div>
    ))}
  </dl>
);

const unpack = `unzip djl-stream-*.zip -d djl-stream
cd djl-stream`;

const tabs = [
  {
    id: 'container',
    label: 'Container',
    panel: (
      <>
        <Code code={dockerCommand} label="The command to run the container" copy wrap />
        <p className="border-t px-5 py-4 text-[0.9375rem] text-text-2">
          The image includes ffmpeg. Everything the server stores goes into the volume{' '}
          <code className="font-mono text-[0.8125rem] text-text">djl-stream-data</code>.
        </p>
        <List
          head={['Once it runs', 'Address']}
          rows={[
            ['Your page', 'http://localhost:8080'],
            ['The admin', 'http://localhost:8080/admin'],
            ['The server for OBS', 'rtmp://localhost:1935/live'],
          ]}
        />
      </>
    ),
  },
  {
    id: 'linux',
    label: 'Linux',
    panel: (
      <>
        <Code
          code={`${unpack}\n./djl-stream`}
          label="The commands to start it on Linux"
          copy
          wrap
        />
        <List
          head={['System', 'File ends in']}
          rows={[
            ['Most servers and PCs', 'linux-64bit.zip'],
            ['64-bit ARM, Raspberry Pi', 'linux-arm64.zip'],
            ['32-bit ARM', 'linux-arm7.zip'],
            ['32-bit PCs', 'linux-32bit.zip'],
          ]}
        />
      </>
    ),
  },
  {
    id: 'macos',
    label: 'macOS',
    panel: (
      <>
        <Code
          code={`${unpack}\nxattr -d com.apple.quarantine djl-stream\n./djl-stream`}
          label="The commands to start it on macOS"
          copy
          wrap
        />
        <List
          head={['System', 'File ends in']}
          rows={[
            ['Apple silicon', 'macOS-arm64.zip'],
            ['Intel', 'macOS-64bit.zip'],
          ]}
        />
        <p className="px-5 pb-5 text-[0.9375rem] text-text-2">
          The files are not signed by Apple. The line with{' '}
          <code className="font-mono text-[0.8125rem] text-text">xattr</code> allows the program
          once, and a browser download needs it.
        </p>
      </>
    ),
  },
];

const first = [
  {
    icon: LockPasswordIcon,
    name: 'Admin password',
    where: 'Configure, Server, on the General tab',
  },
  {
    icon: Key01Icon,
    name: 'Stream key',
    where: 'Configure, Server, on the Stream keys tab',
  },
];

const link =
  'text-text underline decoration-line-strong underline-offset-4 transition-colors duration-150 hover:decoration-text';

export const Install = () => (
  <section
    id="install"
    aria-labelledby="install-title"
    className="shell pt-8 pb-20 md:pt-12 md:pb-32"
  >
    <div className="panel grid grid-cols-[minmax(0,1fr)] gap-x-14 gap-y-10 p-5 md:p-10 lg:grid-cols-[minmax(0,6fr)_minmax(0,7fr)] lg:p-14">
      <div className="flex flex-col">
        <h2
          id="install-title"
          className="max-w-[9em] text-[clamp(2.25rem,1.4rem+3.4vw,4rem)] leading-[1.02] tracking-[-0.04em]"
        >
          Go live from your own server
        </h2>
        <p className="mt-5 max-w-md text-[1.0625rem] text-text-2 md:text-lg">
          Free, open source and yours to change. Version {site.version} runs on Linux and macOS, or
          in a container.
        </p>
        <div className="mt-7 flex flex-wrap gap-3">
          <ButtonLink href={releases} size="lg">
            <Icon icon={Download04Icon} size={20} />
            Download {site.version}
          </ButtonLink>
          <ButtonLink href="/docs/install/" size="lg" variant="secondary">
            Read the install guide
          </ButtonLink>
        </div>
        <div className="mt-10 lg:mt-auto lg:pt-12">
          <h3 className="font-medium">Change these two before anyone else can reach it</h3>
          <ul className="mt-3 divide-y border-y">
            {first.map(({ icon, name, where }) => (
              <li key={name} className="flex items-center gap-4 py-3.5">
                <Icon icon={icon} size={22} className="shrink-0 text-text-2" />
                <div className="min-w-0 flex-1 leading-snug">
                  <p className="font-medium">{name}</p>
                  <p className="text-[0.875rem] text-text-2">{where}</p>
                </div>
                <p className="text-right text-[0.8125rem] text-text-2">
                  At first{' '}
                  <code className="ml-1 rounded-chip bg-raised px-2 py-1 font-mono text-text">
                    abc123
                  </code>
                </p>
              </li>
            ))}
          </ul>
        </div>
      </div>
      <div className="flex min-w-0 flex-col">
        <Tabs
          label="Ways to install"
          tabs={tabs}
          listClassName="mb-3"
          className="[&_[data-tab-panel]]:self-start [&_[data-tab-panel]]:rounded-control [&_[data-tab-panel]]:bg-bg"
        />
        <p className="mt-5 text-[0.9375rem] text-text-2 lg:mt-auto lg:pt-6">
          The downloads need{' '}
          <a href="https://ffmpeg.org/download.html" className={link}>
            ffmpeg
          </a>{' '}
          on your system. On Windows,{' '}
          <a href={`${site.repo}/blob/develop/contrib/djl-stream-for-windows.md`} className={link}>
            run it under WSL2
          </a>
          .
        </p>
      </div>
    </div>
  </section>
);
