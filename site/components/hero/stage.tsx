'use client';

import { StopIcon, ViewIcon } from '@hugeicons/core-free-icons';
import { AnimatePresence, motion } from 'motion/react';
import { useEffect, useRef } from 'react';
import { useLive } from '@/components/live/live-provider';
import { Uptime } from '@/components/live/uptime';
import { Button, ButtonLink } from '@/components/ui/button';
import { CopyButton } from '@/components/ui/copy-button';
import { Icon } from '@/components/ui/icon';
import { LiveBadge } from '@/components/ui/live-badge';
import { asset, dockerCommand } from '@/lib/site';
import { StageLights } from './stage-lights';
import { StageChat } from './stage-chat';

const Camera = ({ stream }: { stream: MediaStream }) => {
  const ref = useRef<HTMLVideoElement>(null);
  useEffect(() => {
    if (ref.current) ref.current.srcObject = stream;
  }, [stream]);
  return (
    <video
      ref={ref}
      autoPlay
      muted
      playsInline
      aria-label="Your camera"
      className="absolute inset-0 size-full -scale-x-100 object-cover"
    />
  );
};

const fade = {
  initial: { opacity: 0 },
  animate: { opacity: 1 },
  exit: { opacity: 0 },
  transition: { duration: 0.28 },
};

export const Stage = () => {
  const { status, source, stream, startedAt, goLive, end } = useLive();
  const live = status === 'live';
  const endButton = useRef<HTMLButtonElement>(null);
  const againButton = useRef<HTMLButtonElement>(null);
  const picture = useRef<HTMLDivElement>(null);

  // The button that was pressed goes away with its state, so whoever pressed it
  // inside the picture is taken to the one that replaces it.
  const inside = useRef(false);
  useEffect(() => {
    if (!inside.current) return;
    if (status === 'live') endButton.current?.focus({ preventScroll: true });
    if (status === 'ended') againButton.current?.focus({ preventScroll: true });
    if (status !== 'asking') inside.current = false;
  }, [status]);

  const start = (wanted: 'camera' | 'sample') => {
    inside.current = true;
    void goLive(wanted);
  };

  return (
    <div className="relative" data-live={live || undefined}>
      <div className="tray relative">
        {live && <span aria-hidden="true" className="live-beam" />}
        <div className="grid overflow-hidden bg-surface shadow-[inset_0_0_0_1px_var(--color-line)] lg:grid-cols-[minmax(0,1fr)_19rem]">
          <div className="min-w-0">
            <div
              ref={picture}
              className="relative aspect-square overflow-hidden bg-[radial-gradient(ellipse_60%_90%_at_50%_0,#2b2620,#14120f_70%)] sm:aspect-video"
            >
              <StageLights on={live} />
              <AnimatePresence initial={false} mode="popLayout">
                {live && stream && (
                  <motion.div key="picture" {...fade} className="absolute inset-0">
                    <Camera stream={stream} />
                  </motion.div>
                )}
                {(status === 'offline' || status === 'asking') && (
                  <motion.div
                    key="offline"
                    {...fade}
                    className="absolute inset-0 grid place-content-center justify-items-center gap-4 p-4 sm:gap-6 text-center"
                  >
                    <img
                      src={asset('/img/mark.png')}
                      alt=""
                      width={96}
                      height={75}
                      className="relative w-24 max-sm:hidden md:w-32"
                    />
                    <div className="relative">
                      <p className="text-lg font-semibold sm:text-xl">Nobody is live yet</p>
                      <p className="mt-1 max-w-sm text-[0.9375rem] text-text-2">
                        You can be. Your camera shows up here for you alone. Nothing is recorded or
                        sent.
                      </p>
                    </div>
                    <div className="relative flex flex-wrap justify-center gap-2">
                      <Button onClick={() => start('camera')} disabled={status === 'asking'}>
                        {status === 'asking'
                          ? 'Waiting for your browser'
                          : 'Go live with my camera'}
                      </Button>
                      <Button variant="secondary" onClick={() => start('sample')}>
                        Use a sample picture
                      </Button>
                    </div>
                  </motion.div>
                )}
                {status === 'ended' && (
                  <motion.div
                    key="ended"
                    {...fade}
                    className="absolute inset-0 grid place-content-center justify-items-center gap-4 bg-[rgb(16_15_13/70%)] p-4 text-center"
                  >
                    <p className="text-lg font-semibold sm:text-2xl">
                      That was you, live. Now do it on your own server.
                    </p>
                    <div className="flex w-full max-w-lg items-center rounded-control bg-surface pl-4 text-left shadow-[inset_0_0_0_1px_var(--color-line)] max-sm:hidden">
                      <code className="min-w-0 flex-1 overflow-x-auto py-3 font-mono text-[0.8125rem] whitespace-nowrap text-text-2">
                        {dockerCommand}
                      </code>
                      <CopyButton text={dockerCommand} label="Copy the command" className="mx-1" />
                    </div>
                    <div className="flex flex-wrap justify-center gap-2">
                      <ButtonLink href="/docs/install/">Install it</ButtonLink>
                      <Button ref={againButton} variant="secondary" onClick={() => start('camera')}>
                        Go live again
                      </Button>
                    </div>
                  </motion.div>
                )}
              </AnimatePresence>
              {live && (
                <p className="absolute bottom-3 left-3 rounded-full bg-[rgb(16_15_13/72%)] px-3 py-1.5 text-[0.8125rem] text-text">
                  {source === 'camera' ? 'Only you can see this' : 'Sample picture'}
                </p>
              )}
            </div>
            <div className="flex min-h-[4.75rem] items-center justify-between gap-3 px-4 py-3 sm:px-5">
              <div className="min-w-0">
                <p className="truncate text-[1.0625rem] font-semibold">
                  {live ? 'My first stream' : 'Your show'}
                </p>
                <div className="mt-1 flex items-center gap-3 text-text-2">
                  <LiveBadge live={live} />
                  {live && startedAt && (
                    <>
                      <Uptime since={startedAt} />
                      <span className="flex items-center gap-1.5 text-[0.8125rem]">
                        <Icon icon={ViewIcon} size={16} /> 1 watching
                      </span>
                    </>
                  )}
                </div>
              </div>
              {live && (
                <Button
                  ref={endButton}
                  variant="secondary"
                  onClick={() => {
                    inside.current = true;
                    end();
                  }}
                >
                  <Icon icon={StopIcon} size={16} />
                  End stream
                </Button>
              )}
            </div>
          </div>
          <StageChat />
        </div>
      </div>
      <p role="status" className="sr-only">
        {live &&
          (source === 'camera'
            ? 'You are live on this page. Only you can see it.'
            : 'The sample stream is on.')}
        {status === 'ended' && 'The stream has ended.'}
      </p>
    </div>
  );
};
