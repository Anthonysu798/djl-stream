'use client';

import { ArrowDown01Icon, BotIcon, Megaphone01Icon, Tick02Icon } from '@hugeicons/core-free-icons';
import { AnimatePresence, motion } from 'motion/react';
import { Fragment, useState, type ReactNode } from 'react';
import { CopyButton } from '@/components/ui/copy-button';
import { Icon } from '@/components/ui/icon';
import { cn } from '@/lib/cn';
import { Wrapped } from '../developers/code';
import {
  curl,
  run,
  scenarios,
  scopes,
  type Call,
  type Line,
  type Outcome,
  type Scenario,
  type Scope,
} from './scenarios';

const ease = [0.22, 1, 0.36, 1] as const;
const choice =
  'relative flex cursor-pointer gap-3 rounded-control px-3 py-2.5 transition-colors duration-150 hover:bg-wash has-[:focus-visible]:outline-2 has-[:focus-visible]:outline-text';

const nameOf = (scope: Scope) => scopes.find(({ value }) => value === scope)!.name;

const outcomes: Record<Outcome, { label: string; look: string }> = {
  ok: { label: '200 OK', look: 'text-ok' },
  refused: { label: '401 Refused', look: 'text-error' },
  skipped: { label: 'Not sent', look: 'text-text-3' },
};

const Code = ({
  label,
  action,
  children,
}: {
  label: string;
  action?: ReactNode;
  children: string;
}) => (
  <div>
    <div className="flex min-h-9 items-center justify-between gap-3">
      <p className="text-[0.8125rem] text-text-2">{label}</p>
      {action}
    </div>
    <pre className="rounded-control bg-bg px-3.5 py-3 font-mono text-[0.8125rem] leading-5 whitespace-pre-wrap text-text-2">
      <Wrapped code={children} />
    </pre>
  </div>
);

type FoldProps = {
  title: string;
  code: string;
  result?: Outcome;
  children: ReactNode;
};

const Fold = ({ title, code, result, children }: FoldProps) => (
  <details className="group border-t">
    <summary className="grid list-none grid-cols-[minmax(0,1fr)_auto] items-center gap-x-3 px-4 py-3 -outline-offset-2 transition-colors duration-150 hover:bg-wash sm:px-5 [&::-webkit-details-marker]:hidden">
      <span className="flex flex-wrap items-baseline justify-between gap-x-4">
        <span className="font-medium">{title}</span>
        {result && (
          <span className={cn('text-[0.8125rem] tabular-nums', outcomes[result].look)}>
            {outcomes[result].label}
          </span>
        )}
      </span>
      <Icon
        icon={ArrowDown01Icon}
        className="row-span-2 text-text-3 transition-transform duration-200 ease-enter group-open:rotate-180"
      />
      <span className="mt-0.5 font-mono text-[0.8125rem] wrap-anywhere text-text-2">
        {code.split(/(?=\/)/).map(part => (
          <Fragment key={part}>
            <wbr />
            {part}
          </Fragment>
        ))}
      </span>
    </summary>
    <div className="space-y-1 px-4 pb-5 sm:px-5">{children}</div>
  </details>
);

const CallFold = ({ call, result }: { call: Call; result: Outcome }) => {
  const request = [
    `${call.method} ${call.path}`,
    'Authorization: Bearer $DJL_STREAM_TOKEN',
    ...(call.body ? ['Content-Type: application/json', '', call.body] : []),
  ].join('\n');
  return (
    <Fold title={call.does} code={`${call.method} ${call.path}`} result={result}>
      <Code
        label="Request"
        action={
          <CopyButton
            text={curl(call)}
            label={`Copy as a curl command: ${call.does}`}
            className="-mr-1.5"
          />
        }
      >
        {request}
      </Code>
      {result === 'ok' && (
        <Code label={call.shortened ? 'Response, shortened' : 'Response'}>{call.answer}</Code>
      )}
      {result === 'refused' && <Code label="Response">unauthorized</Code>}
      <p className="pt-2 text-[0.8125rem] text-text-2">
        {result === 'ok' && `Allowed by the permission “${nameOf(call.scope)}”.`}
        {result === 'refused' &&
          `The token lacks the permission “${nameOf(call.scope)}”, so the server refuses.`}
        {result === 'skipped' && 'It needs the answer to the call before it.'}
      </p>
    </Fold>
  );
};

const ChatLine = ({ line }: { line: Line }) => {
  if (line.kind === 'action')
    return (
      <p className="flex items-center gap-3 py-1 text-center text-[0.8125rem] leading-5 text-text-2 before:h-px before:min-w-3 before:flex-1 before:bg-line after:h-px after:min-w-3 after:flex-1 after:bg-line">
        <span className="min-w-0">
          {line.text}{' '}
          {line.strong && <strong className="font-semibold text-text">{line.strong}</strong>}
        </span>
      </p>
    );
  if (line.kind === 'system')
    return (
      <div className="rounded-control bg-raised px-3 pt-2 pb-2.5 text-[0.9375rem] leading-[1.45]">
        <p className="flex items-center gap-1.5 text-[0.8125rem] font-semibold text-text-2">
          <Icon icon={Megaphone01Icon} size={15} />
          Lamplight Radio
        </p>
        <p>{line.text}</p>
      </div>
    );
  return (
    <div className="text-[0.9375rem] leading-[1.45]">
      <p className="flex items-center gap-1.5 text-sm font-semibold" style={{ color: line.color }}>
        {line.author}
        {line.bot && (
          <>
            <Icon icon={BotIcon} size={15} />
            <span className="sr-only">(bot)</span>
          </>
        )}
      </p>
      <p>{line.text}</p>
    </div>
  );
};

const summary = (results: Outcome[]) => {
  if (results.every(result => result === 'ok')) return 'Both calls went through.';
  if (results.some(result => result === 'ok')) return 'One call went through, one was refused.';
  if (results.includes('skipped')) return 'The first call was refused, so nothing changed.';
  return 'Both calls were refused, so nothing changed.';
};

const Exchange = ({ scenario, allowed }: { scenario: Scenario; allowed: Scope[] }) => {
  const { ask, calls, chat, hook } = scenario;
  const results = run(calls, allowed);
  const ok = results.map(result => result === 'ok');

  return (
    <motion.div
      initial={{ opacity: 0, y: 8 }}
      animate={{ opacity: 1, y: 0 }}
      transition={{ duration: 0.24, ease }}
    >
      <div className="px-4 pt-4 pb-5 sm:px-5 sm:pt-5">
        <h3 className="text-[0.8125rem] font-normal text-text-2">You ask your assistant</h3>
        <p className="mt-1 text-xl leading-snug font-semibold tracking-[-0.02em]">{ask}</p>
      </div>
      {calls.map((call, index) => (
        <CallFold key={call.id} call={call} result={results[index]} />
      ))}
      {hook && ok[hook.after] && (
        <Fold title="Your server reports back" code={`Webhook ${hook.event}`}>
          <Code label="Sent to the address you set, shortened">
            {`POST /your-script\ndjl-stream-signature: t=1798081200.s=6b1f0c…\nContent-Type: application/json\n\n${hook.body}`}
          </Code>
          <p className="pt-2 text-[0.8125rem] text-text-2">
            Only if you added a webhook. The signature is an HMAC with SHA-256 of the time and the
            body, made with the secret of that webhook.
          </p>
        </Fold>
      )}
      <div className="border-t px-4 pt-4 pb-5 sm:px-5">
        <h3 className="text-[0.8125rem] font-normal text-text-2">What viewers see in chat</h3>
        <ul className="mt-3 min-h-40 space-y-2">
          <AnimatePresence initial={false} mode="popLayout">
            {chat(ok).map(line => (
              <motion.li
                key={line.text}
                layout="position"
                initial={{ opacity: 0 }}
                animate={{ opacity: 1 }}
                exit={{ opacity: 0 }}
                transition={{ duration: 0.18, ease }}
              >
                <ChatLine line={line} />
              </motion.li>
            ))}
          </AnimatePresence>
        </ul>
      </div>
    </motion.div>
  );
};

export const Illustration = () => {
  const [picked, setPicked] = useState(scenarios[0].id);
  const [allowed, setAllowed] = useState<Scope[]>(scopes.map(({ value }) => value));
  const scenario = scenarios.find(({ id }) => id === picked) ?? scenarios[0];

  const toggle = (scope: Scope) =>
    setAllowed(now => (now.includes(scope) ? now.filter(one => one !== scope) : [...now, scope]));

  return (
    <div className="grid items-start gap-x-10 gap-y-8 lg:grid-cols-[minmax(0,5fr)_minmax(0,7fr)]">
      <div className="space-y-8 lg:sticky lg:top-28">
        <fieldset data-idle>
          <legend className="mb-2 font-semibold">Pick a request</legend>
          <div className="space-y-0.5">
            {scenarios.map(({ id, ask }) => (
              <label key={id} className={cn(choice, picked === id ? 'text-text' : 'text-text-2')}>
                {picked === id && (
                  <motion.span
                    layoutId="assistants-picked"
                    transition={{ duration: 0.24, ease }}
                    className="absolute inset-0 rounded-control bg-surface shadow-[inset_0_0_0_1px_var(--color-line-strong)] forced-colors:border-2 forced-colors:border-[Highlight]"
                  />
                )}
                <input
                  type="radio"
                  name="assistants-request"
                  value={id}
                  checked={picked === id}
                  onChange={() => setPicked(id)}
                  className="relative mt-[0.1875rem] size-[1.125rem] shrink-0 appearance-none rounded-full outline-none shadow-[inset_0_0_0_1.5px_var(--color-text-3)] transition-shadow duration-150 checked:shadow-[inset_0_0_0_5px_var(--color-text)] forced-colors:appearance-auto"
                />
                <span className="relative">{ask}</span>
              </label>
            ))}
          </div>
        </fieldset>

        <fieldset data-idle>
          <legend className="font-semibold">What its access token may do</legend>
          <p className="mt-0.5 mb-2 text-[0.9375rem] text-text-2">
            Take a permission away and see what the server refuses.
          </p>
          <div className="space-y-0.5">
            {scopes.map(({ value, name, hint }) => (
              <label key={value} className={choice}>
                <span className="relative mt-0.5 grid size-5 shrink-0 place-items-center">
                  <input
                    type="checkbox"
                    checked={allowed.includes(value)}
                    onChange={() => toggle(value)}
                    aria-describedby={`assistants-${value}`}
                    className="peer col-start-1 row-start-1 size-5 appearance-none rounded-md outline-none shadow-[inset_0_0_0_1.5px_var(--color-text-3)] transition-[background-color,box-shadow] duration-150 checked:bg-text checked:shadow-none forced-colors:appearance-auto"
                  />
                  <Icon
                    icon={Tick02Icon}
                    size={16}
                    className="pointer-events-none col-start-1 row-start-1 scale-50 text-bg opacity-0 transition-[opacity,scale] duration-150 peer-checked:scale-100 peer-checked:opacity-100 forced-colors:hidden"
                  />
                </span>
                <span>
                  <span className="block font-medium">{name}</span>
                  <span
                    id={`assistants-${value}`}
                    className="block text-[0.9375rem] leading-snug text-text-2"
                  >
                    {hint}
                  </span>
                </span>
              </label>
            ))}
          </div>
          <p role="status" className="mt-3 border-t pt-3 text-[0.9375rem]">
            {summary(run(scenario.calls, allowed))}
          </p>
        </fieldset>
      </div>

      <div>
        <div className="panel overflow-hidden">
          <Exchange key={scenario.id} scenario={scenario} allowed={allowed} />
        </div>
        <p className="mt-3 text-[0.8125rem] text-text-2">
          An illustration. No assistant runs here and no request is sent.
        </p>
      </div>
    </div>
  );
};
