'use client';

import {
  ArrowLeft01Icon,
  ArrowRight01Icon,
  Cancel01Icon,
  Maximize02Icon,
} from '@hugeicons/core-free-icons';
import Image from 'next/image';
import { useEffect, useRef, useState, type KeyboardEvent } from 'react';
import { Icon } from '@/components/ui/icon';
import { cn } from '@/lib/cn';
import { asset } from '@/lib/site';
import { shots, type Shot } from './shots';

const round =
  'grid size-11 shrink-0 place-items-center rounded-full bg-raised text-text shadow-[inset_0_0_0_1px_var(--color-line),var(--shadow-edge)] transition-[background-color,transform,opacity] duration-150 ease-enter hover:bg-[#312f29] active:scale-[0.94] aria-disabled:cursor-default aria-disabled:opacity-40 aria-disabled:hover:bg-raised aria-disabled:active:scale-100';

const Arrows = ({ at, onMove }: { at: number; onMove: (to: number) => void }) => (
  <div className="flex gap-2">
    <button
      type="button"
      aria-label="Previous screenshot"
      aria-disabled={at === 0}
      onClick={() => at > 0 && onMove(at - 1)}
      className={round}
    >
      <Icon icon={ArrowLeft01Icon} size={20} />
    </button>
    <button
      type="button"
      aria-label="Next screenshot"
      aria-disabled={at === shots.length - 1}
      onClick={() => at < shots.length - 1 && onMove(at + 1)}
      className={round}
    >
      <Icon icon={ArrowRight01Icon} size={20} />
    </button>
  </div>
);

const Count = ({ at }: { at: number }) => (
  <p className="text-[0.9375rem] text-text-2 tabular-nums">
    <span className="sr-only">Screenshot </span>
    {at + 1} of {shots.length}
  </p>
);

const isTall = ({ width, height }: Shot) => height > width;

const arrowTarget = (key: string, at: number) =>
  ({
    ArrowRight: Math.min(at + 1, shots.length - 1),
    ArrowLeft: Math.max(at - 1, 0),
    Home: 0,
    End: shots.length - 1,
  })[key];

export const Carousel = () => {
  const [at, setAt] = useState(0);
  const [large, setLarge] = useState<number | null>(null);
  const track = useRef<HTMLUListElement>(null);
  const dialog = useRef<HTMLDialogElement>(null);

  // Scrolling is the browser's, so swiping, wheels and trackpads all work. The
  // slide nearest the left edge is the current one.
  useEffect(() => {
    const list = track.current;
    if (!list) return undefined;
    let frame = 0;
    const read = () => {
      frame = 0;
      const atEnd = list.scrollLeft >= list.scrollWidth - list.clientWidth - 2;
      const inset = parseFloat(getComputedStyle(list).scrollPaddingLeft) || 0;
      const distances = [...list.children].map(slide =>
        Math.abs((slide as HTMLElement).offsetLeft - inset - list.scrollLeft),
      );
      setAt(atEnd ? shots.length - 1 : distances.indexOf(Math.min(...distances)));
    };
    const onScroll = () => {
      frame ||= requestAnimationFrame(read);
    };
    list.addEventListener('scroll', onScroll, { passive: true });
    return () => {
      list.removeEventListener('scroll', onScroll);
      cancelAnimationFrame(frame);
    };
  }, []);

  const moveTo = (index: number, instant = false) => {
    const list = track.current;
    const slide = list?.children[index] as HTMLElement | undefined;
    if (!list || !slide) return;
    const still = instant || matchMedia('(prefers-reduced-motion: reduce)').matches;
    const inset = parseFloat(getComputedStyle(list).scrollPaddingLeft) || 0;
    list.scrollTo({ left: slide.offsetLeft - inset, behavior: still ? 'instant' : 'smooth' });
  };

  const onKeyDown = (event: KeyboardEvent) => {
    const to = arrowTarget(event.key, at);
    if (to === undefined) return;
    event.preventDefault();
    moveTo(to);
  };

  const open = (index: number) => {
    setLarge(index);
    dialog.current?.showModal();
  };

  const onDialogKeyDown = (event: KeyboardEvent) => {
    const to = large === null ? undefined : arrowTarget(event.key, large);
    if (to === undefined) return;
    event.preventDefault();
    setLarge(to);
  };

  const shown = large === null ? null : shots[large];

  return (
    <div role="group" aria-roledescription="carousel" aria-label="Screenshots">
      <ul
        ref={track}
        onKeyDown={onKeyDown}
        // Wide enough to reach the edges of the window, with the first slide
        // under the heading.
        className="relative -mx-[max(clamp(1.25rem,4vw,2.5rem),calc((100vw-76rem)/2+2.5rem))] flex snap-x snap-mandatory [scrollbar-width:none] gap-4 overflow-x-auto overscroll-x-contain px-[max(clamp(1.25rem,4vw,2.5rem),calc((100vw-76rem)/2+2.5rem))] scroll-px-[max(clamp(1.25rem,4vw,2.5rem),calc((100vw-76rem)/2+2.5rem))] pb-2 md:gap-6 [&::-webkit-scrollbar]:hidden"
      >
        {shots.map((shot, i) => {
          const { file, width, height, title, text, alt } = shot;
          return (
            <li
              key={file}
              className={cn(
                'shrink-0 snap-start',
                isTall(shot)
                  ? 'w-[82vw] sm:w-[20rem] lg:w-[24rem]'
                  : 'w-[82vw] md:w-[42rem] lg:w-[56rem]',
              )}
            >
              <figure>
                <button
                  type="button"
                  onClick={() => open(i)}
                  aria-label={`${title}, see it larger`}
                  className="tray group relative block w-full"
                >
                  <span
                    className={cn(
                      'relative block overflow-hidden bg-bg',
                      isTall(shot)
                        ? 'dots aspect-[16/10] sm:aspect-auto sm:h-[25.5rem] lg:h-[34.25rem]'
                        : 'aspect-[16/10]',
                    )}
                  >
                    <Image
                      src={asset(`/shots/${file}`)}
                      width={width}
                      height={height}
                      alt={alt}
                      loading={i === 0 ? 'eager' : 'lazy'}
                      className={
                        isTall(shot)
                          ? 'mx-auto mt-6 h-auto w-[62%] rounded-t-[1.25rem] shadow-[0_0_0_1px_var(--color-line-strong)] sm:mt-8 sm:w-[74%]'
                          : 'size-full object-cover object-top'
                      }
                    />
                  </span>
                  <span
                    aria-hidden="true"
                    className="absolute right-5 bottom-5 grid size-10 place-items-center rounded-full! bg-raised text-text opacity-0 shadow-[inset_0_0_0_1px_var(--color-line-strong)] transition-opacity duration-150 group-hover:opacity-100 group-focus-visible:opacity-100"
                  >
                    <Icon icon={Maximize02Icon} />
                  </span>
                </button>
                <figcaption className="mt-4 px-2">
                  <span className="font-medium">{title}</span>
                  <span className="mt-0.5 block max-w-lg text-[0.9375rem] text-text-2">{text}</span>
                </figcaption>
              </figure>
            </li>
          );
        })}
      </ul>
      <div className="mt-6 flex items-center justify-between gap-6 px-2 md:mt-8">
        <Count at={at} />
        <Arrows at={at} onMove={moveTo} />
      </div>

      <dialog
        ref={dialog}
        aria-label={shown ? shown.title : 'Screenshot'}
        onKeyDown={onDialogKeyDown}
        onClick={event => {
          if (event.target === event.currentTarget) dialog.current?.close();
        }}
        onClose={() => {
          if (large !== null) moveTo(large, true);
          setLarge(null);
        }}
        className="m-auto h-dvh max-h-none w-screen max-w-none bg-transparent p-3 text-text backdrop:bg-[rgb(8_7_6/95%)] open:flex open:flex-col md:p-6"
      >
        {shown && large !== null && (
          <>
            <div className="flex items-center justify-between gap-4 pb-3 md:pb-4">
              <p className="font-medium">{shown.title}</p>
              <button
                type="button"
                aria-label="Close"
                onClick={() => dialog.current?.close()}
                className={round}
              >
                <Icon icon={Cancel01Icon} size={20} />
              </button>
            </div>
            {/* A wide picture is taller than the phone is wide, so it can be moved. */}
            <div className="flex min-h-0 flex-1 overflow-auto overscroll-contain">
              <Image
                key={shown.file}
                src={asset(`/shots/${shown.file}`)}
                width={shown.width}
                height={shown.height}
                alt={shown.alt}
                className={cn(
                  'm-auto size-auto max-h-full rounded-control shadow-[inset_0_0_0_1px_var(--color-line-strong)]',
                  isTall(shown)
                    ? 'max-w-full'
                    : 'max-w-full max-md:portrait:h-[62dvh] max-md:portrait:max-w-none',
                )}
              />
            </div>
            <div className="flex items-center justify-between gap-6 pt-3 md:pt-4">
              <Count at={large} />
              <Arrows at={large} onMove={setLarge} />
            </div>
          </>
        )}
      </dialog>
    </div>
  );
};
