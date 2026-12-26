import {
  createContext,
  FC,
  FocusEvent,
  KeyboardEvent,
  MouseEvent,
  ReactNode,
  RefObject,
  useContext,
  useEffect,
  useId,
  useLayoutEffect,
  useRef,
  useState,
} from 'react';
import { createPortal } from 'react-dom';
import { useRouter } from 'next/router';
import { AnimatePresence, motion, useReducedMotion } from 'motion/react';
import { useBackToClose } from '../../../../utils/useBackToClose';
import styles from './DropPanel.module.scss';

export type DropPanelTrigger = {
  ref: RefObject<HTMLButtonElement>;
  'aria-expanded': boolean;
  'aria-haspopup': 'dialog';
  'aria-controls'?: string;
  onClick: (event: MouseEvent) => void;
  onKeyDown: (event: KeyboardEvent) => void;
};

export type DropPanelProps = {
  // Names the panel for screen readers.
  label: string;
  trigger: (props: DropPanelTrigger) => ReactNode;
  children: ReactNode;
};

type Panel = {
  // Closes it and gives the focus back to the button.
  close: () => void;
  // Whether it covers the whole phone.
  isSheet: boolean;
};

const PanelContext = createContext<Panel>({ close: () => undefined, isSheet: false });

// For what is in a panel.
export const useDropPanel = () => useContext(PanelContext);

const PHONE = '(width <= 600px)';
const GAP = 12;
const CONTROLS = 'a[href], button:not(:disabled), input:not(:disabled)';

const controlsOf = (panel: HTMLElement) =>
  Array.from(panel.querySelectorAll<HTMLElement>(CONTROLS)).filter(
    control => control.tabIndex >= 0,
  );

// Moves the focus with the arrow keys. A field needs them for itself.
const moveFocus = (panel: HTMLElement, event: KeyboardEvent) => {
  if ((event.target as HTMLElement).tagName === 'INPUT') return;
  const controls = controlsOf(panel);
  const at = controls.indexOf(document.activeElement as HTMLElement);
  const next = {
    ArrowDown: at + 1,
    ArrowUp: at < 0 ? controls.length - 1 : at - 1 + controls.length,
    Home: 0,
    End: controls.length - 1,
  }[event.key];
  if (next === undefined || !controls.length) return;
  event.preventDefault();
  controls[next % controls.length].focus();
};

// Keeps Tab within a panel that covers everything else.
const keepFocus = (panel: HTMLElement, event: KeyboardEvent) => {
  if (event.key !== 'Tab') return;
  const controls = controlsOf(panel);
  const edge = event.shiftKey ? controls[0] : controls[controls.length - 1];
  const isOutside = !controls.includes(document.activeElement as HTMLElement);
  if (document.activeElement !== edge && !isOutside) return;
  event.preventDefault();
  (event.shiftKey ? controls[controls.length - 1] : controls[0])?.focus();
};

// A panel that opens from a button, and covers the whole screen of a phone.
export const DropPanel: FC<DropPanelProps> = ({ label, trigger, children }) => {
  const id = useId();
  const root = useRef<HTMLDivElement>(null);
  const button = useRef<HTMLButtonElement>(null);
  const panel = useRef<HTMLDivElement>(null);
  const byKeyboard = useRef(false);
  const [isOpen, setIsOpen] = useState(false);
  const [isSheet, setIsSheet] = useState(false);
  const [place, setPlace] = useState({ above: false, room: 0 });
  const { asPath } = useRouter();
  const reduced = useReducedMotion();

  const open = (withKeyboard: boolean) => {
    byKeyboard.current = withKeyboard;
    const { top, bottom } = button.current.getBoundingClientRect();
    const below = window.innerHeight - bottom;
    const above = below < 320 && top > below;
    setPlace({ above, room: (above ? top : below) - GAP * 2 });
    setIsSheet(window.matchMedia(PHONE).matches);
    setIsOpen(true);
  };

  const close = () => setIsOpen(false);

  const closeAndReturn = () => {
    close();
    button.current?.focus();
  };

  // The page behind it is another one now.
  useEffect(() => setIsOpen(false), [asPath]);

  useLayoutEffect(() => {
    if (!isOpen) return;
    const first =
      panel.current.querySelector<HTMLElement>('[data-autofocus]') ??
      (byKeyboard.current && controlsOf(panel.current)[0]);
    (first || panel.current).focus({ preventScroll: true });
  }, [isOpen]);

  useEffect(() => {
    if (!isOpen || isSheet) return undefined;
    const onPointerDown = (event: PointerEvent) => {
      if (!root.current?.contains(event.target as Node)) close();
    };
    document.addEventListener('pointerdown', onPointerDown);
    return () => document.removeEventListener('pointerdown', onPointerDown);
  }, [isOpen, isSheet]);

  // The page behind a sheet stays where it is.
  useEffect(() => {
    if (!isOpen || !isSheet) return undefined;
    document.body.style.overflow = 'hidden';
    return () => {
      document.body.style.overflow = '';
    };
  }, [isOpen, isSheet]);

  useBackToClose(isOpen && isSheet, closeAndReturn);

  const onKeyDown = (event: KeyboardEvent) => {
    // Escape ends the composing of a character first.
    if (event.nativeEvent.isComposing) return;
    if (event.key === 'Escape' && !event.defaultPrevented) {
      event.preventDefault();
      closeAndReturn();
      return;
    }
    if (isSheet) keepFocus(panel.current, event);
    moveFocus(panel.current, event);
  };

  const onBlur = (event: FocusEvent) => {
    // Without a related target nothing else was focused, like on a click.
    if (isSheet || !event.relatedTarget) return;
    if (!root.current?.contains(event.relatedTarget as Node)) close();
  };

  const isAbove = place.above;
  const offset = reduced ? 0 : isAbove ? GAP : -GAP;
  const content = (
    <AnimatePresence>
      {isOpen && (
        <motion.div
          ref={panel}
          id={id}
          role="dialog"
          aria-label={label}
          aria-modal={isSheet || undefined}
          tabIndex={-1}
          className={styles.panel}
          data-sheet={isSheet || undefined}
          data-above={isAbove || undefined}
          style={isSheet ? undefined : { maxHeight: place.room }}
          initial={{ opacity: 0, y: isSheet && !reduced ? 48 : offset }}
          animate={{ opacity: 1, y: 0, transition: { duration: 0.18, ease: [0.22, 1, 0.36, 1] } }}
          exit={{ opacity: 0, transition: { duration: 0.12 } }}
          onKeyDown={onKeyDown}
          onClick={event => {
            // Also for a link to the page that is open already.
            if ((event.target as HTMLElement).closest('a')) close();
          }}
        >
          <PanelContext.Provider value={{ close: closeAndReturn, isSheet }}>
            {children}
          </PanelContext.Provider>
        </motion.div>
      )}
    </AnimatePresence>
  );

  return (
    <div ref={root} className={styles.root} onBlur={onBlur}>
      {trigger({
        ref: button,
        'aria-expanded': isOpen,
        'aria-haspopup': 'dialog',
        'aria-controls': isOpen ? id : undefined,
        // A click without a pointer comes from Enter or Space.
        onClick: event => (isOpen ? close() : open(event.detail === 0)),
        onKeyDown: event => {
          if (event.key !== 'ArrowDown' || isOpen) return;
          event.preventDefault();
          open(true);
        },
      })}
      {isSheet ? createPortal(content, document.body) : content}
    </div>
  );
};
