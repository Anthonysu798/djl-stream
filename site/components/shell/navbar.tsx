'use client';

import { Cancel01Icon, Menu01Icon } from '@hugeicons/core-free-icons';
import { motion } from 'motion/react';
import Link from 'next/link';
import { usePathname } from 'next/navigation';
import { useEffect, useRef, useState, type Ref } from 'react';
import { lock, showModal } from '@/components/docs/modal';
import { SearchButton } from '@/components/docs/search';
import { useLive } from '@/components/live/live-provider';
import { Uptime } from '@/components/live/uptime';
import { ButtonLink } from '@/components/ui/button';
import { Icon } from '@/components/ui/icon';
import { LiveBadge } from '@/components/ui/live-badge';
import { SectionLink } from '@/components/ui/section-link';
import { cn } from '@/lib/cn';
import { asset, nav, site } from '@/lib/site';

// The part of the page being read, or the docs.
const useCurrent = () => {
  const pathname = usePathname();
  const [section, setSection] = useState('');
  useEffect(() => {
    if (pathname !== '/') return undefined;
    const ids = nav.filter(item => item.href.startsWith('/#')).map(item => item.href.slice(2));
    let frame = 0;
    const update = () => {
      frame = 0;
      const line = window.innerHeight * 0.35;
      const passed = ids.filter(id => {
        const box = document.getElementById(id)?.getBoundingClientRect();
        return box && box.top <= line && box.bottom > line;
      });
      setSection(passed.at(-1) ?? '');
    };
    const onScroll = () => {
      frame ||= requestAnimationFrame(update);
    };
    update();
    window.addEventListener('scroll', onScroll, { passive: true });
    return () => {
      window.removeEventListener('scroll', onScroll);
      cancelAnimationFrame(frame);
    };
  }, [pathname]);
  // A missing page is made without knowing its address, so the docs count only
  // once the page is running.
  const [running, setRunning] = useState(false);
  useEffect(() => setRunning(true), []);
  if (pathname === '/') return section && `/#${section}`;
  return running && pathname.startsWith('/docs') ? '/docs/' : '';
};

const Brand = ({ ref }: { ref: Ref<HTMLAnchorElement> }) => (
  <Link
    ref={ref}
    href="/"
    className="flex h-11 items-center gap-2.5 rounded-full pr-2 font-semibold"
    aria-label="DJL Stream, home"
  >
    <img src={asset('/img/mark.png')} alt="" width={36} height={28} className="w-9" />
    <span className="max-[22rem]:hidden">Stream</span>
  </Link>
);

export const Navbar = () => {
  const current = useCurrent();
  const { status, startedAt, end } = useLive();
  const [floating, setFloating] = useState(false);
  const [past, setPast] = useState(false);
  const sheet = useRef<HTMLDialogElement>(null);
  const brand = useRef<HTMLAnchorElement>(null);
  const live = status === 'live' && startedAt;

  useEffect(() => {
    const onScroll = () => {
      setFloating(window.scrollY > 12);
      setPast(window.scrollY > window.innerHeight * 0.6);
    };
    onScroll();
    window.addEventListener('scroll', onScroll, { passive: true });
    return () => window.removeEventListener('scroll', onScroll);
  }, []);

  // A search from the menu ends on another page.
  const pathname = usePathname();
  useEffect(() => sheet.current?.close(), [pathname]);

  // Growing the window past the phone layout would leave the sheet behind.
  useEffect(() => {
    const wide = window.matchMedia('(min-width: 64rem)');
    const close = () => wide.matches && sheet.current?.close();
    wide.addEventListener('change', close);
    return () => wide.removeEventListener('change', close);
  }, []);

  return (
    <header className="fixed inset-x-0 top-0 z-50 px-3 pt-3">
      <div
        className={cn(
          'relative mx-auto flex h-14 max-w-[74rem] items-center justify-between gap-4 rounded-full pr-2 pl-6 max-sm:pl-4',
          'before:absolute before:inset-0 before:-z-10 before:rounded-full before:bg-[rgb(24_23_20/88%)] before:shadow-[inset_0_0_0_1px_var(--color-line),var(--shadow-panel)] before:backdrop-blur-xl before:transition-opacity before:duration-200',
          floating ? 'before:opacity-100' : 'before:opacity-0',
        )}
      >
        <Brand ref={brand} />
        <nav
          aria-label="Main"
          className="absolute left-1/2 hidden -translate-x-1/2 items-center lg:flex"
        >
          {nav.map(item => {
            const active = current === item.href;
            return (
              <SectionLink
                key={item.href}
                href={item.href}
                aria-current={active ? (item.href === '/docs/' ? 'page' : 'location') : undefined}
                className={cn(
                  'relative flex h-10 items-center rounded-full px-4 text-[0.9375rem] transition-colors duration-150 hover:text-text',
                  active ? 'text-text' : 'text-text-2',
                )}
              >
                {active && (
                  <motion.span
                    layoutId="nav-active"
                    transition={{ type: 'spring', stiffness: 500, damping: 45 }}
                    className="absolute inset-0 -z-10 rounded-full bg-white/8"
                  />
                )}
                {item.label}
              </SectionLink>
            );
          })}
        </nav>
        <div className="flex items-center gap-1">
          {live && (
            <button
              type="button"
              onClick={() => {
                end();
                // This button goes away with the stream.
                brand.current?.focus({ preventScroll: true });
              }}
              className="flex h-11 items-center gap-2 rounded-full px-2 text-text-2 transition-colors hover:bg-wash hover:text-text"
            >
              <LiveBadge live />
              <Uptime since={startedAt} />
              <span className="text-[0.8125rem] font-medium max-sm:sr-only">
                End<span className="sr-only"> stream</span>
              </span>
            </button>
          )}
          {/* The docs have a search field of their own. */}
          <SearchButton look="icon" className="max-sm:hidden in-[body:has([data-docs])]:hidden" />
          <ButtonLink href={site.repo} variant="quiet" className="max-xl:hidden">
            GitHub
          </ButtonLink>
          {/* On a phone it joins once the buttons of the first screen are gone. */}
          <ButtonLink
            href="/#install"
            className={cn('max-sm:h-10 max-sm:px-4', (live || !past) && 'max-sm:hidden')}
          >
            Install
          </ButtonLink>
          <button
            type="button"
            aria-label="Open the menu"
            aria-haspopup="dialog"
            onClick={() => showModal(sheet.current)}
            className="grid size-11 place-items-center rounded-full transition-colors hover:bg-wash lg:hidden noscript:hidden"
          >
            <Icon icon={Menu01Icon} size={22} />
          </button>
          {/* The menu needs scripts, the documentation does not. */}
          <Link
            href="/docs/"
            className="hidden h-11 items-center rounded-full px-4 lg:noscript:hidden noscript:flex"
          >
            Docs
          </Link>
        </div>
      </div>

      <dialog
        ref={sheet}
        aria-label="Menu"
        onClose={() => lock(false)}
        onClick={event => event.target === event.currentTarget && sheet.current?.close()}
        className="nav-sheet"
      >
        <div className="p-3 pb-[max(0.75rem,env(safe-area-inset-bottom))]">
          <div className="flex items-center justify-between pl-3">
            <span className="font-semibold">DJL Stream</span>
            <button
              type="button"
              aria-label="Close the menu"
              onClick={() => sheet.current?.close()}
              className="grid size-11 place-items-center rounded-full transition-colors hover:bg-wash"
            >
              <Icon icon={Cancel01Icon} size={22} />
            </button>
          </div>
          <SearchButton look="field" className="mt-2 w-full" />
          <nav aria-label="Menu" className="mt-2 grid">
            {[...nav, { label: 'GitHub', href: site.repo }].map(item => (
              <SectionLink
                key={item.href}
                href={item.href}
                onClick={() => sheet.current?.close()}
                className="flex h-13 items-center rounded-control px-3 text-lg transition-colors active:bg-wash"
              >
                {item.label}
              </SectionLink>
            ))}
          </nav>
          <div className="mt-3 grid" onClick={() => sheet.current?.close()}>
            <ButtonLink href="/#install" size="lg">
              Install
            </ButtonLink>
          </div>
        </div>
      </dialog>
    </header>
  );
};
