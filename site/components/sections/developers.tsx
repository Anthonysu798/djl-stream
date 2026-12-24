import type { ReactNode } from 'react';
import { Section } from '@/components/ui/section';
import { site } from '@/lib/site';
import { Code } from './developers/code';
import { Plugins } from './developers/plugins';
import { Tabs } from './developers/tabs';

const call = `curl https://your-server/api/integrations/chat/send \\
  -H "Authorization: Bearer $TOKEN" \\
  -H "Content-Type: application/json" \\
  -d '{"body": "Now playing: side B"}'`;

const answer = '{"message":"sent","success":true}';

const read = `curl https://your-server/api/integrations/status \\
  -H "Authorization: Bearer $TOKEN"`;

const status = `{
  "online": true,
  "viewerCount": 11,
  "streamTitle": "Side B: two hours of dub and tape loops",
  "lastConnectTime": "2026-12-24T03:34:10-05:00",
  "versionNumber": "0.4.0",
  …
}`;

const check = `import { createHmac, timingSafeEqual } from 'node:crypto';

// body is the raw text of the request, before any parsing.
export const isFromMyServer = (body, header, secret) => {
  const [, time, sent] =
    header?.match(/^t=(\\d+)\\.s=([0-9a-f]{64})$/) ?? [];
  if (!sent || Math.abs(Date.now() / 1000 - time) > 300) return false;

  const made = createHmac('sha256', secret)
    .update(\`\${time}.\${body}\`)
    .digest();
  return timingSafeEqual(made, Buffer.from(sent, 'hex'));
};`;

const request = `djl-stream-signature: t=1798103019.s=62b481928bcf…

{
  "type": "STREAM_STARTED",
  "eventData": {
    "name": "Lamplight Radio",
    "streamTitle": "Side B: two hours of dub and tape loops",
    "timestamp": "2026-12-24T04:03:39.480135-05:00",
    …
  }
}`;

const Below = ({ title, children }: { title: string; children: ReactNode }) => (
  <div className="border-t">
    <p className="px-4 pt-4 text-[0.8125rem] text-text-2 sm:px-5">{title}</p>
    {children}
  </div>
);

const tabs = [
  {
    id: 'api',
    label: 'API',
    panel: (
      <>
        <Code code={call} label="A request that sends a chat message" copy wrap />
        <Below title="Response, 200">
          <Code code={answer} label="The answer" wrap className="-mt-2" />
        </Below>
        <div className="max-md:hidden">
          <div className="border-t">
            <Code code={read} label="A request that asks how the stream is doing" copy wrap />
          </div>
          <Below title="Response, shortened">
            <Code code={status} label="The answer about the stream" wrap className="-mt-2" />
          </Below>
        </div>
        <p className="border-t px-4 py-4 sm:px-5 text-[0.9375rem] text-text-2">
          Make the token in the admin under Integrations, Access tokens. It may only do what you
          tick, such as chat as itself or manage the server.
        </p>
      </>
    ),
  },
  {
    id: 'webhook',
    label: 'Webhook',
    panel: (
      <>
        <Code code={check} label="A function that checks the signature of a webhook" copy />
        <Below title="What your server sends, shortened">
          <Code code={request} label="A webhook request" wrap className="-mt-2" />
        </Below>
      </>
    ),
  },
];

export const Developers = () => (
  <Section
    id="developers"
    title="Connect it to the rest of your setup"
    lead={
      <>
        An API with access tokens, and signed webhooks that tell your scripts what happens. The{' '}
        <a
          href={`${site.repo}/blob/develop/openapi.yaml`}
          className="text-text underline decoration-line-strong underline-offset-4 transition-colors duration-150 hover:decoration-text"
        >
          OpenAPI file
        </a>{' '}
        describes every path.
      </>
    }
  >
    <div className="grid grid-cols-[minmax(0,1fr)] gap-x-14 gap-y-16 lg:grid-cols-[minmax(0,8fr)_minmax(0,5fr)]">
      <Tabs
        label="Examples"
        tabs={tabs}
        listClassName="mb-3"
        className="[&_[data-tab-panel]]:self-start [&_[data-tab-panel]]:rounded-panel [&_[data-tab-panel]]:bg-tray [&_[data-tab-panel]]:shadow-[inset_0_0_0_1px_var(--color-line)]"
      />
      <Plugins />
    </div>
  </Section>
);
