import { useCallback, useEffect, useRef, useState } from 'react';
import { VirtuosoHandle } from 'react-virtuoso';

const AT_BOTTOM = 70;
const SMOOTH_SCROLL_TIME = 360;
// A scroll upwards only counts as leaving when the viewer caused it. Row
// measurement and resizing move the list as well.
const INPUT_WINDOW = 1500;

const prefersReducedMotion = () =>
  window.matchMedia?.('(prefers-reduced-motion: reduce)').matches ?? false;

// Keeps the newest message in view until the viewer scrolls up to read, and
// picks it up again when they come back down.
export function useStickToBottom() {
  const list = useRef<VirtuosoHandle>(null);
  const scroller = useRef<HTMLElement>(null);
  const following = useRef(true);
  const lastInput = useRef(0);
  const smoothUntil = useRef(0);
  const settleTimer = useRef<ReturnType<typeof setTimeout>>(null);
  const detach = useRef<() => void>(null);
  const [isFollowing, setIsFollowing] = useState(true);

  const setFollowing = (next: boolean) => {
    following.current = next;
    setIsFollowing(next);
  };

  const settle = useCallback(() => {
    clearTimeout(settleTimer.current);
    const wait = Math.max(0, smoothUntil.current - performance.now());
    settleTimer.current = setTimeout(() => {
      const element = scroller.current;
      if (element && following.current) element.scrollTop = element.scrollHeight;
    }, wait);
  }, []);

  // When rows leave, the browser moves the list up at once but only tells it on
  // the next frame. Until then it would show nothing, so tell it right away.
  const holdAtBottom = useCallback(() => {
    queueMicrotask(() => {
      const element = scroller.current;
      if (!element || !following.current) return;
      element.scrollTop = element.scrollHeight;
      element.dispatchEvent(new Event('scroll'));
    });
  }, []);

  const jumpToLatest = useCallback(() => {
    setFollowing(true);
    smoothUntil.current = 0;
    list.current?.scrollToIndex({ index: 'LAST', align: 'end' });
    settle();
  }, []);

  const scrollerRef = useCallback((element: HTMLElement | null) => {
    detach.current?.();
    scroller.current = element;
    if (!element) return;

    let last = element.scrollTop;
    const onInput = () => {
      lastInput.current = performance.now();
    };
    const onScroll = () => {
      const { scrollTop, scrollHeight, clientHeight } = element;
      const distance = scrollHeight - clientHeight - scrollTop;
      if (distance < AT_BOTTOM) {
        if (!following.current) setFollowing(true);
      } else if (
        following.current &&
        scrollTop < last - 1 &&
        performance.now() - lastInput.current < INPUT_WINDOW
      ) {
        setFollowing(false);
      }
      last = scrollTop;
    };

    const inputs = ['wheel', 'touchmove', 'mousedown', 'keydown'];
    inputs.forEach(name => element.addEventListener(name, onInput, { passive: true }));
    element.addEventListener('scroll', onScroll, { passive: true });
    const observer = typeof ResizeObserver === 'undefined' ? null : new ResizeObserver(settle);
    observer?.observe(element);

    detach.current = () => {
      inputs.forEach(name => element.removeEventListener(name, onInput));
      element.removeEventListener('scroll', onScroll);
      observer?.disconnect();
    };
  }, []);

  useEffect(
    () => () => {
      clearTimeout(settleTimer.current);
      detach.current?.();
    },
    [],
  );

  // One or two new messages glide in; a burst or the history lands at once.
  const followOutput = useCallback((added: number) => {
    if (!following.current) return false;
    if (added > 2 || document.hidden || prefersReducedMotion()) return 'auto';
    smoothUntil.current = performance.now() + SMOOTH_SCROLL_TIME;
    return 'smooth';
  }, []);

  return {
    list,
    scrollerRef,
    following,
    isFollowing,
    followOutput,
    settle,
    holdAtBottom,
    jumpToLatest,
  };
}
