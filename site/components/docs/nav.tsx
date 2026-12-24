'use client';

import { Cancel01Icon, Menu02Icon } from '@hugeicons/core-free-icons';
import Link from 'next/link';
import { usePathname } from 'next/navigation';
import { useRef } from 'react';
import { Icon } from '@/components/ui/icon';
import { cn } from '@/lib/cn';
import { Modal, showModal } from './modal';

export type NavGroup = { title: string; pages: { label: string; href: string }[] };
type Props = { groups: NavGroup[]; onNavigate?: () => void };

const NavList = ({ groups, onNavigate }: Props) => {
  const path = usePathname().replace(/\/?$/, '/');
  return groups.map(group => (
    <div key={group.title} className="mt-7 first:mt-0">
      <p className="px-3 text-[0.8125rem] font-medium text-text-3">{group.title}</p>
      <ul aria-label={group.title} className="mt-1.5">
        {group.pages.map(({ label, href }) => (
          <li key={href}>
            <Link
              href={href}
              prefetch={false}
              aria-current={path === href ? 'page' : undefined}
              onClick={onNavigate}
              className={cn(
                'flex min-h-11 items-center rounded-control px-3 py-1.5 text-[0.9375rem] leading-snug text-text-2 transition-colors duration-150 hover:bg-wash hover:text-text lg:min-h-9',
                path === href && 'bg-raised font-medium text-text hover:bg-raised',
              )}
            >
              {label}
            </Link>
          </li>
        ))}
      </ul>
    </div>
  ));
};

export const DocsSidebar = ({ groups }: Props) => (
  <nav aria-label="Documentation">
    <NavList groups={groups} />
  </nav>
);

// The same list as a sheet, for screens without room for a sidebar.
export const DocsMenu = ({ groups }: Props) => {
  const dialog = useRef<HTMLDialogElement>(null);
  const button = useRef<HTMLButtonElement>(null);
  return (
    <>
      <button
        ref={button}
        type="button"
        aria-haspopup="dialog"
        onClick={() => showModal(dialog.current)}
        className="inline-flex h-11 items-center gap-2.5 rounded-control bg-surface px-3.5 text-[0.9375rem] text-text shadow-[inset_0_0_0_1px_var(--color-line-strong)] transition-colors duration-150 hover:bg-raised noscript:hidden"
      >
        <Icon icon={Menu02Icon} />
        All pages
      </button>
      <Modal
        ref={dialog}
        label="Documentation pages"
        onClose={() => button.current?.focus({ preventScroll: true })}
        className="mr-auto h-dvh max-h-none w-[min(20rem,calc(100%-3rem))] -translate-x-full rounded-r-panel duration-[280ms] open:translate-x-0 starting:open:-translate-x-full"
      >
        <nav aria-label="Documentation" className="h-full overflow-y-auto p-3 pb-10">
          <div className="mb-4 flex items-center justify-between pl-3">
            <p className="font-semibold">Documentation</p>
            <button
              type="button"
              aria-label="Close"
              onClick={() => dialog.current?.close()}
              className="grid size-11 place-items-center rounded-full text-text-2 transition-colors duration-150 hover:bg-wash hover:text-text"
            >
              <Icon icon={Cancel01Icon} />
            </button>
          </div>
          <NavList groups={groups} onNavigate={() => dialog.current?.close()} />
        </nav>
      </Modal>
    </>
  );
};
