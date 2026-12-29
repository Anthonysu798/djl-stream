"use client";

import { useEffect, useId, useLayoutEffect, useRef, useState, type KeyboardEvent, type ReactNode } from "react";
import { LayoutGroup, motion, useReducedMotion, type Transition } from "motion/react";
import { motionTokensV2 as motionTokens } from "../lib/motion-tokens";
import styles from "./segmented-control.module.css";

export interface Segment { value: string; label: string; /** Optional content after the label, such as a badge. */ accessory?: ReactNode; }
export interface SegmentedControlProps {
  options: Segment[];
  value: string;
  onValueChange: (value: string) => void;
  label?: string;
  /** Called when the pointer or focus reaches an option, before it is chosen. Use it to start loading what that option shows. */
  onOptionIntent?: (value: string) => void;
  /** Stretch to the container's width and share it equally between the segments, like an iOS segmented control on a phone. */
  fullWidth?: boolean;
  className?: string;
  indicatorTransition?: Transition;
}

export default function SegmentedControl({ options, value, onValueChange, label, onOptionIntent, fullWidth, className, indicatorTransition }: SegmentedControlProps) {
  const id = useId();
  const reduced = useReducedMotion();
  const [keyboard, setKeyboard] = useState(false);
  const track = useRef<HTMLDivElement>(null);

  // When the options are wider than the container, the track scrolls inside itself. Edges fade only on the side with more to see.
  useLayoutEffect(() => {
    const node = track.current;
    if (!node) return;
    const edges = () => {
      // On a mirrored page it starts at the right, and what was scrolled is negative.
      const scrolled = Math.abs(node.scrollLeft), rest = node.scrollWidth - node.clientWidth - scrolled;
      const mirrored = getComputedStyle(node).direction === "rtl";
      node.toggleAttribute("data-fade-start", (mirrored ? rest : scrolled) > 1);
      node.toggleAttribute("data-fade-end", (mirrored ? scrolled : rest) > 1);
    };
    edges();
    node.addEventListener("scroll", edges, { passive: true });
    const observer = typeof ResizeObserver === "undefined" ? null : new ResizeObserver(edges);
    observer?.observe(node);
    return () => { node.removeEventListener("scroll", edges); observer?.disconnect(); };
  }, [options.length]);

  // The selected option is always scrolled fully into view, with a little room so it clears the fade.
  const first = useRef(true);
  useEffect(() => {
    const node = track.current;
    const button = node?.querySelector<HTMLElement>('[aria-pressed="true"]');
    if (!node || !button || node.scrollWidth <= node.clientWidth) { first.current = false; return; }
    // Measured on the screen, because scrollLeft is negative on a mirrored page.
    const room = 20, shown = button.getBoundingClientRect(), frame = node.getBoundingClientRect();
    const before = shown.left - room - frame.left, after = shown.right + room - frame.right;
    const left = before < 0 ? before : after > 0 ? after : 0;
    if (left) node.scrollBy({ left, behavior: first.current || reduced || keyboard ? "auto" : "smooth" });
    first.current = false;
  }, [value, reduced, keyboard]);

  // Arrow keys, Home and End move the selection like a tab list; only the selected option is a tab stop.
  const selectedIndex = Math.max(0, options.findIndex(option => option.value === value));
  const onKeyDown = (event: KeyboardEvent<HTMLButtonElement>) => {
    const last = options.length - 1;
    const mirrored = getComputedStyle(event.currentTarget).direction === "rtl";
    const forward = mirrored ? "ArrowLeft" : "ArrowRight", back = mirrored ? "ArrowRight" : "ArrowLeft";
    const target = event.key === forward || event.key === "ArrowDown" ? (selectedIndex === last ? 0 : selectedIndex + 1)
      : event.key === back || event.key === "ArrowUp" ? (selectedIndex === 0 ? last : selectedIndex - 1)
        : event.key === "Home" ? 0 : event.key === "End" ? last : -1;
    if (target < 0 || !options[target]) return;
    event.preventDefault();
    setKeyboard(true);
    onValueChange(options[target].value);
    track.current?.querySelector<HTMLElement>(`[data-value="${CSS.escape(options[target].value)}"]`)?.focus({ preventScroll: true });
  };

  return <div className={`${styles.root} ${className ?? ""}`} role="group" aria-label={label} data-full-width={fullWidth || undefined}>
    <LayoutGroup id={id}><motion.div ref={track} layoutScroll className={styles.track}>
      {options.map((option, index) => <button key={option.value} id={`${id}-${option.value}`} className={styles.button} type="button" data-value={option.value} aria-pressed={value === option.value} tabIndex={index === selectedIndex ? 0 : -1} onClick={event => { setKeyboard(event.detail === 0); onValueChange(option.value); }} onKeyDown={onKeyDown} onPointerEnter={onOptionIntent ? () => onOptionIntent(option.value) : undefined} onFocus={onOptionIntent ? () => onOptionIntent(option.value) : undefined}>
        {value === option.value && <motion.span className={styles.selection} layoutId={indicatorTransition?.duration === 0 ? undefined : "selection"} layoutDependency={value} transition={reduced || keyboard ? { duration: 0 } : indicatorTransition ?? motionTokens.spring.morph} aria-hidden="true" />}
        <span className={styles.label}>{option.label}{option.accessory}</span>
      </button>)}
    </motion.div></LayoutGroup>
  </div>;
}
