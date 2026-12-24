'use client';

import { CheckmarkCircle02Icon } from '@hugeicons/core-free-icons';
import { AnimatePresence, motion } from 'motion/react';
import Link from 'next/link';
import { useState } from 'react';
import { Button } from '@/components/ui/button';
import { Icon } from '@/components/ui/icon';
import { Segments } from '../features/controls';
import { TryIt } from '../features/try-it';

type Permission = { id: string; name: string; text: string; hosts?: string[] };

// Names and descriptions as the admin shows them. The plugins are examples.
const plugins = {
  bot: {
    label: 'A chat bot',
    name: 'Setlist',
    permissions: [
      {
        id: 'chat.send',
        name: 'Send chat messages',
        text: 'Post chat messages as the plugin’s own bot identity.',
      },
      {
        id: 'storage.kv',
        name: 'Store data',
        text: 'Read and write a per-plugin key-value store that persists across reloads.',
      },
    ],
  },
  overlay: {
    label: 'An overlay',
    name: 'Chat on screen',
    permissions: [
      { id: 'chat.history', name: 'Read chat history', text: 'Read recent chat messages.' },
      {
        id: 'http.serve',
        name: 'Serve HTTP',
        text: 'Serve HTTP requests at /plugins/<name>/ (static assets and a dynamic handler).',
      },
      {
        id: 'http.sse',
        name: 'Push realtime updates',
        text: 'Push Server-Sent-Events to subscribed browser clients.',
      },
    ],
  },
  login: {
    label: 'A login page',
    name: 'Members only',
    permissions: [
      {
        id: 'auth.gate',
        name: 'Gate viewer access',
        text: 'Act as a viewer-authentication gate, signing viewers in and controlling their access to the site.',
      },
      {
        id: 'users.register',
        name: 'Sign in viewers',
        text: 'Create and sign in DJL Stream users for an external identity (such as an OAuth or social account).',
      },
      {
        id: 'network.fetch',
        name: 'Make outbound HTTP requests',
        text: 'Make outbound HTTP requests to other services.',
        hosts: ['id.example.com'],
      },
    ],
  },
} satisfies Record<string, { label: string; name: string; permissions: Permission[] }>;

type Kind = keyof typeof plugins;
const kinds = Object.keys(plugins) as Kind[];

export const Plugins = () => {
  const [kind, setKind] = useState<Kind>('bot');
  const [on, setOn] = useState<Kind[]>([]);
  const { name, permissions } = plugins[kind] as { name: string; permissions: Permission[] };
  const enabled = on.includes(kind);

  return (
    <div className="flex flex-col">
      <h3 className="text-2xl tracking-[-0.02em]">Plugins have to ask</h3>
      <p className="mt-2 text-text-2">
        A plugin lists what it needs, and nothing runs until you approve it. These three are
        examples of what you would see.
      </p>
      <TryIt about="see what a plugin asks for" className="max-md:-mt-1">
        <Segments
          label="Example plugin"
          value={kind}
          options={kinds.map(value => ({ value, label: plugins[value].label }))}
          onChange={setKind}
          className="mt-2 md:mt-5"
        />
        <div className="mt-6 flex flex-1 flex-col border-t pt-5">
          <p className="text-lg font-semibold">{enabled ? `${name} is on` : `Enable ${name}?`}</p>
          <p className="mt-0.5 text-[0.9375rem] text-text-2">While it is on, this plugin can:</p>
          <AnimatePresence mode="wait" initial={false}>
            <motion.ul
              key={kind}
              initial={{ opacity: 0, y: 6 }}
              animate={{ opacity: 1, y: 0 }}
              exit={{ opacity: 0, transition: { duration: 0.1 } }}
              transition={{ duration: 0.22, ease: [0.22, 1, 0.36, 1] }}
              className="mt-3 divide-y"
            >
              {permissions.map(permission => (
                <li key={permission.id} className="py-3.5">
                  <p className="flex flex-wrap items-baseline justify-between gap-x-4 gap-y-0.5">
                    <span className="font-medium">{permission.name}</span>
                    <code className="font-mono text-[0.8125rem] text-text-3">{permission.id}</code>
                  </p>
                  <p className="mt-0.5 text-[0.875rem] text-text-2">{permission.text}</p>
                  {permission.hosts && (
                    <p className="mt-1 text-[0.875rem] text-text-2">
                      Only at{' '}
                      <code className="font-mono text-[0.8125rem] text-text">
                        {permission.hosts.join(', ')}
                      </code>
                    </p>
                  )}
                </li>
              ))}
            </motion.ul>
          </AnimatePresence>
          <div className="mt-4 flex min-h-11 flex-wrap items-center gap-3">
            <Button
              data-script
              variant={enabled ? 'secondary' : 'primary'}
              onClick={() =>
                setOn(now => (enabled ? now.filter(item => item !== kind) : [...now, kind]))
              }
            >
              {enabled ? 'Turn it off' : 'Enable plugin'}
            </Button>
            <p role="status" className="flex items-center gap-1.5 text-[0.9375rem] text-text-2">
              {enabled && (
                <>
                  <Icon icon={CheckmarkCircle02Icon} className="text-ok" />
                  It may do this and nothing else
                </>
              )}
            </p>
          </div>
          <p className="mt-6 text-[0.9375rem] text-text-2">
            Install plugins from the catalog in the admin, or upload a file of your own.{' '}
            <Link
              href="/docs/integrations/"
              className="text-text underline decoration-line-strong underline-offset-4 transition-colors duration-150 hover:decoration-text"
            >
              Read about plugins
            </Link>
          </p>
        </div>
      </TryIt>
    </div>
  );
};
