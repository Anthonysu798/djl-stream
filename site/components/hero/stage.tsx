'use client';

import { PauseIcon, PlayIcon, StopIcon, ViewIcon } from '@hugeicons/core-free-icons';
import { AnimatePresence, motion, useInView } from 'motion/react';
import { useEffect, useRef, useState } from 'react';
import { useLive } from '@/components/live/live-provider';
import { Uptime } from '@/components/live/uptime';
import { Picture } from '@/components/sections/control-room/picture';
import { Button, ButtonLink } from '@/components/ui/button';
import { CopyButton } from '@/components/ui/copy-button';
import { Icon } from '@/components/ui/icon';
import { LiveBadge } from '@/components/ui/live-badge';
import { dockerCommand } from '@/lib/site';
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

const chip = 'rounded-full bg-[rgb(16_15_13/78%)] px-3 py-1.5 text-[0.8125rem] text-text';

// Takes the keyboard to a button, and the window with it. The page's smooth
// scrolling would be cut short by the change of the picture.
const moveTo = (button: HTMLButtonElement | null) => {
  button?.focus({ preventScroll: true });
  button?.scrollIntoView({ block: 'nearest', behavior: 'instant' });
};

// The player and chat of a server. A sample show runs until the visitor goes
// live, and stands in for the camera when there is none.
export const Stage = () => {
  const { status, source, stream, startedAt, goLive, end } = useLive();
  const live = status === 'live';
  const waiting = status === 'offline' || status === 'asking';
  const [paused, setPaused] = useState(false);
  // Nothing moves while it can't be seen.
  const frame = useRef<HTMLDivElement>(null);
  const inView = useInView(frame);
  const endButton = useRef<HTMLButtonElement>(null);
  const againButton = useRef<HTMLButtonElement>(null);

  // The button that was pressed goes away with its state, so whoever pressed it
  // inside the picture is taken to the one that replaces it.
  const inside = useRef(false);
  useEffect(() => {
    if (!inside.current) return;
    if (status === 'live') moveTo(endButton.current);
    if (status === 'ended') moveTo(againButton.current);
    if (status !== 'asking') inside.current = false;
  }, [status]);

  const start = () => {
    if (status === 'asking') return;
    inside.current = true;
    void goLive();
  };

  return (
    <div className="relative">
      <div ref={frame} className="tray relative">
        {live && inView && <span aria-hidden="true" className="live-beam" />}
        <div className="grid overflow-hidden bg-surface shadow-[inset_0_0_0_1px_var(--color-line)] grid-cols-[minmax(0,1fr)] lg:grid-cols-[minmax(0,1fr)_19rem]">
          <div className="min-w-0">
            <div className="relative aspect-[4/3] overflow-hidden bg-bg sm:aspect-video">
              <Picture playing={inView && !paused && status !== 'ended' && !stream} />
              <AnimatePresence initial={false}>
                {live && stream && (
                  <motion.div key="camera" {...fade} className="absolute inset-0">
                    <Camera stream={stream} />
                  </motion.div>
                )}
                {waiting && (
                  <motion.div
                    key="waiting"
                    {...fade}
                    className="absolute inset-x-0 bottom-0 flex flex-wrap noscript:hidden items-center gap-x-4 gap-y-2 bg-linear-to-t from-[rgb(10_9_8/92%)] to-transparent p-4 pt-20 sm:p-5 sm:pt-24"
                  >
                    <Button onClick={start} aria-disabled={status === 'asking'}>
                      {status === 'asking' ? 'Waiting for your browser' : 'Go live with my camera'}
                    </Button>
                    <p className="text-[0.875rem] text-text">
                      Only you will see it. Nothing is recorded or sent.
                    </p>
                  </motion.div>
                )}
                {status === 'ended' && (
                  <motion.div
                    key="ended"
                    {...fade}
                    className="absolute inset-0 grid grid-cols-[minmax(0,42rem)] place-content-center justify-items-center gap-4 bg-[rgb(16_15_13/88%)] p-4 text-center"
                  >
                    <p className="text-lg font-semibold sm:text-2xl">
                      That was you, live. Now do it on your own server.
                    </p>
                    <div className="flex w-full items-start rounded-control bg-surface pl-4 text-left shadow-[inset_0_0_0_1px_var(--color-line)] max-sm:hidden">
                      <code className="min-w-0 flex-1 py-3 font-mono text-[0.8125rem] leading-relaxed whitespace-pre-wrap text-text-2">
                        {dockerCommand}
                      </code>
                      <CopyButton text={dockerCommand} label="Copy the command" className="m-1" />
                    </div>
                    <div className="flex flex-wrap justify-center gap-2">
                      <ButtonLink href="/docs/install/">Install it</ButtonLink>
                      <Button ref={againButton} variant="secondary" onClick={start}>
                        Go live again
                      </Button>
                    </div>
                  </motion.div>
                )}
              </AnimatePresence>
              {waiting && <p className={`${chip} absolute top-3 left-3`}>Sample show</p>}
              {live && (
                <p className={`${chip} absolute bottom-3 left-3`}>
                  {source === 'camera' ? 'Only you can see this' : 'No camera, so here is a record'}
                </p>
              )}
              {!stream && status !== 'ended' && (
                <button
                  type="button"
                  aria-label={paused ? 'Play the picture' : 'Pause the picture'}
                  onClick={() => setPaused(!paused)}
                  className="absolute top-2 right-2 grid noscript:hidden size-11 place-items-center rounded-full bg-[rgb(16_15_13/78%)] transition-[background-color,transform] duration-150 hover:bg-[rgb(16_15_13/92%)] active:scale-95"
                >
                  <Icon icon={paused ? PlayIcon : PauseIcon} size={18} />
                </button>
              )}
            </div>
            <div className="flex min-h-[4.75rem] items-center justify-between gap-3 px-4 py-3 sm:px-5">
              <div className="min-w-0">
                <p className="truncate text-[1.0625rem] font-semibold">
                  {live ? 'My first stream' : 'Side B: two hours of dub and tape loops'}
                </p>
                <div className="mt-1 flex min-h-[1.625rem] items-center gap-3 text-text-2">
                  {live && startedAt ? (
                    <>
                      <LiveBadge live />
                      <Uptime since={startedAt} />
                      <span className="flex items-center gap-1.5 text-[0.8125rem] whitespace-nowrap">
                        <Icon icon={ViewIcon} size={16} /> 1
                        <span className="max-sm:sr-only">watching</span>
                      </span>
                    </>
                  ) : (
                    <span className="text-[0.875rem]">Lamplight Radio</span>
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
                  End<span className="max-sm:sr-only">stream</span>
                </Button>
              )}
            </div>
          </div>
          <StageChat />
        </div>
      </div>
      <p role="status" className="sr-only">
        {status === 'asking' && 'Your browser is asking whether it may use the camera.'}
        {live &&
          (source === 'camera'
            ? 'You are live on this page. Only you can see it.'
            : 'You are live on this page, with a sample picture instead of a camera.')}
        {status === 'ended' && 'The stream has ended.'}
      </p>
    </div>
  );
};
