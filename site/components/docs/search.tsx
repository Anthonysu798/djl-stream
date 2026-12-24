'use client';

import { Cancel01Icon, Search01Icon } from '@hugeicons/core-free-icons';
import Link from 'next/link';
import {
  useDeferredValue,
  useEffect,
  useId,
  useMemo,
  useRef,
  useState,
  useSyncExternalStore,
  type KeyboardEvent,
} from 'react';
import { createPortal } from 'react-dom';
import { Icon } from '@/components/ui/icon';
import { cn } from '@/lib/cn';
import { asset } from '@/lib/site';
import { lock, Modal, showModal } from './modal';
import { excerpt, pieces, search, type Entry } from './search-match';

// A page can have several search buttons, such as one in the navbar and one in
// the docs. They share one dialog, which belongs to the first of them.
let buttons: string[] = [];
const listeners = new Set<() => void>();

const setButtons = (next: string[]) => {
  buttons = next;
  listeners.forEach(listener => listener());
};

const subscribe = (listener: () => void) => {
  listeners.add(listener);
  return () => {
    listeners.delete(listener);
  };
};

let openDialog: ((from?: HTMLElement) => void) | undefined;

// The index is a small file, loaded when somebody first reaches for search.
let index: Promise<Entry[]> | undefined;

const loadIndex = () => {
  index ??= fetch(asset('/docs/search.json')).then(response => {
    if (!response.ok) throw new Error(`Search index: ${response.status}`);
    return response.json();
  });
  index.catch(() => {
    index = undefined;
  });
  return index;
};

const Marked = ({ text, query }: { text: string; query: string }) =>
  pieces(text, query).map((piece, i) =>
    piece.hit ? (
      <mark key={i} className="rounded-[3px] bg-text/20 text-text">
        {piece.text}
      </mark>
    ) : (
      piece.text
    ),
  );

const Dialog = () => {
  const id = useId();
  const dialog = useRef<HTMLDialogElement>(null);
  const input = useRef<HTMLInputElement>(null);
  const list = useRef<HTMLDivElement>(null);
  const opener = useRef<HTMLElement>(null);
  const [entries, setEntries] = useState<Entry[]>([]);
  const [status, setStatus] = useState<'loading' | 'ready' | 'failed'>('loading');
  const [query, setQuery] = useState('');
  const [active, setActive] = useState(0);
  const term = useDeferredValue(query.trim());
  const results = useMemo(() => search(entries, term), [entries, term]);

  useEffect(() => {
    openDialog = from => {
      const focused = document.activeElement;
      opener.current =
        from ?? (focused instanceof HTMLElement && focused !== document.body ? focused : null);
      showModal(dialog.current);
      input.current?.select();
      setStatus('loading');
      loadIndex().then(
        loaded => {
          setEntries(loaded);
          setStatus('ready');
        },
        () => setStatus('failed'),
      );
    };
    const onKeyDown = (event: globalThis.KeyboardEvent) => {
      if (event.key.toLowerCase() !== 'k' || !(event.metaKey || event.ctrlKey)) return;
      if (event.altKey || event.shiftKey) return;
      event.preventDefault();
      if (dialog.current?.open) dialog.current.close();
      else openDialog?.();
    };
    const element = dialog.current;
    window.addEventListener('keydown', onKeyDown);
    return () => {
      openDialog = undefined;
      window.removeEventListener('keydown', onKeyDown);
      // Leaving the page with the search open.
      if (element?.open) lock(false);
    };
  }, []);

  const move = (to: number) => {
    const next = (to + results.length) % results.length;
    setActive(next);
    list.current?.children[next]?.scrollIntoView({ block: 'nearest', behavior: 'instant' });
  };

  const onKeyDown = (event: KeyboardEvent) => {
    if (event.nativeEvent.isComposing || !results.length) return;
    if (event.key === 'ArrowDown') move(active + 1);
    else if (event.key === 'ArrowUp') move(active - 1);
    else if (event.key === 'Enter') {
      list.current?.querySelector<HTMLElement>('[aria-selected="true"]')?.dispatchEvent(
        new MouseEvent('click', {
          bubbles: true,
          cancelable: true,
          metaKey: event.metaKey,
          ctrlKey: event.ctrlKey,
        }),
      );
    } else return;
    event.preventDefault();
  };

  const count =
    results.length === 1 ? '1 result' : `${results.length ? results.length : 'No'} results`;

  return (
    <Modal
      ref={dialog}
      label="Search the documentation"
      onClose={() => opener.current?.focus({ preventScroll: true })}
      className="mx-auto mt-[max(0.75rem,min(12dvh,7rem))] mb-auto w-[min(40rem,calc(100%-1.5rem))] overflow-hidden rounded-panel opacity-0 duration-100 open:opacity-100 starting:open:opacity-0"
    >
      <div className="flex max-h-[min(36rem,calc(100dvh-1.5rem))] flex-col">
        <div className="flex items-center gap-3 border-b border-line pr-2 pl-5">
          <Icon icon={Search01Icon} className="shrink-0 text-text-3" />
          <input
            ref={input}
            type="text"
            role="combobox"
            aria-label="Search the documentation"
            aria-expanded={results.length > 0}
            aria-controls={`${id}-results`}
            aria-activedescendant={results.length ? `${id}-${active}` : undefined}
            aria-autocomplete="list"
            autoComplete="off"
            autoCorrect="off"
            autoCapitalize="none"
            spellCheck={false}
            enterKeyHint="go"
            placeholder="Search the docs"
            value={query}
            onChange={event => {
              setQuery(event.target.value);
              setActive(0);
              list.current?.scrollTo({ top: 0, behavior: 'instant' });
            }}
            onKeyDown={onKeyDown}
            className="h-14 min-w-0 flex-1 bg-transparent text-base outline-none placeholder:text-text-3"
          />
          <button
            type="button"
            aria-label="Close search"
            onClick={() => dialog.current?.close()}
            className="grid size-11 shrink-0 place-items-center rounded-full text-text-2 transition-colors duration-150 hover:bg-wash hover:text-text"
          >
            <Icon icon={Cancel01Icon} />
          </button>
        </div>

        {status === 'ready' && results.length > 0 && !term && (
          <p className="px-5 pt-4 pb-1 text-[0.8125rem] text-text-3">All pages</p>
        )}
        <div
          ref={list}
          id={`${id}-results`}
          role="listbox"
          aria-label="Results"
          className={cn(
            'min-h-0 overflow-y-auto overscroll-contain p-2',
            !results.length && 'hidden',
          )}
        >
          {results.map((entry, i) => (
            <Link
              key={entry.url}
              id={`${id}-${i}`}
              href={entry.url}
              prefetch={false}
              role="option"
              aria-selected={i === active}
              tabIndex={-1}
              onPointerMove={() => setActive(i)}
              onClick={event => {
                if (!event.metaKey && !event.ctrlKey) dialog.current?.close();
              }}
              className={cn(
                'block scroll-my-2 rounded-control px-3 py-2.5',
                i === active &&
                  'bg-raised shadow-[inset_0_0_0_1px_var(--color-line-strong)] forced-colors:outline-2 forced-colors:outline-[Highlight]',
              )}
            >
              <span className="block font-medium">
                <Marked text={entry.heading || entry.page} query={term} />
              </span>
              {entry.heading && (
                <span className="block text-[0.8125rem] text-text-3">
                  <Marked text={entry.page} query={term} />
                </span>
              )}
              {term && entry.text && (
                <span className="mt-0.5 block text-sm wrap-anywhere text-text-2">
                  <Marked text={excerpt(entry.text, term)} query={term} />
                </span>
              )}
            </Link>
          ))}
        </div>

        {status === 'ready' && term && !results.length && (
          <p className="px-5 py-8 text-text-2">
            Nothing in the docs matches “{term}”. Try fewer words, or a single one such as{' '}
            <button
              type="button"
              onClick={() => {
                setQuery('port');
                input.current?.focus();
              }}
              className="font-medium text-text underline underline-offset-4"
            >
              port
            </button>
            .
          </p>
        )}
        {status === 'loading' && !entries.length && (
          <p className="px-5 py-8 text-text-2">Loading</p>
        )}
        {status === 'failed' && !entries.length && (
          <p className="px-5 py-8 text-text-2">
            Search could not be loaded. Check your connection, then close this and try again.
          </p>
        )}
        <p role="status" className="sr-only">
          {status === 'ready' && term && count}
        </p>

        <p
          aria-hidden="true"
          className="hidden gap-5 border-t border-line px-5 py-3 text-[0.8125rem] text-text-3 sm:flex"
        >
          <span>
            <kbd className="font-sans text-text-2">↑ ↓</kbd> to move
          </span>
          <span>
            <kbd className="font-sans text-text-2">Enter</kbd> to open
          </span>
          <span>
            <kbd className="font-sans text-text-2">Esc</kbd> to close
          </span>
        </p>
      </div>
    </Modal>
  );
};

type Props = {
  // `field` looks like a search field, `icon` is a round button.
  look?: 'field' | 'icon';
  className?: string;
};

// Opens the search of the documentation, as does Cmd or Ctrl and K wherever one
// of these is on the page.
export const SearchButton = ({ look = 'field', className }: Props) => {
  const id = useId();
  useEffect(() => {
    setButtons([...buttons, id]);
    return () => setButtons(buttons.filter(button => button !== id));
  }, [id]);
  const first = useSyncExternalStore(
    subscribe,
    () => buttons[0] === id,
    () => false,
  );
  const mac = useSyncExternalStore(
    () => () => {},
    () => /Mac|iPhone|iPad/.test(navigator.platform),
    () => false,
  );

  return (
    <>
      <button
        type="button"
        aria-label="Search the docs"
        aria-haspopup="dialog"
        aria-keyshortcuts="Meta+K Control+K"
        onPointerEnter={() => void loadIndex().catch(() => {})}
        onFocus={() => void loadIndex().catch(() => {})}
        onClick={event => openDialog?.(event.currentTarget)}
        className={cn(
          'inline-flex shrink-0 items-center transition-[background-color,color,transform] duration-150 ease-enter noscript:hidden',
          look === 'icon' &&
            'size-11 justify-center rounded-full text-text-2 hover:bg-wash hover:text-text active:scale-[0.97] md:size-10',
          look === 'field' &&
            'h-11 gap-2.5 rounded-control bg-surface px-3.5 text-[0.9375rem] text-text-2 shadow-[inset_0_0_0_1px_var(--color-line-strong)] hover:bg-raised hover:text-text lg:h-10',
          className,
        )}
      >
        <Icon icon={Search01Icon} className="shrink-0" />
        {look === 'field' && (
          <>
            <span>Search</span>
            <kbd
              aria-hidden="true"
              className="ml-auto hidden font-sans text-[0.8125rem] text-text-3 lg:inline"
            >
              {mac ? '⌘K' : 'Ctrl K'}
            </kbd>
          </>
        )}
      </button>
      {first && createPortal(<Dialog />, document.body)}
    </>
  );
};
