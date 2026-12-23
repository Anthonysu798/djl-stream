import { FC, ReactNode, useLayoutEffect, useRef, useState } from 'react';
import styles from './Popover.module.scss';

export type PopoverProps = {
  open: boolean;
  title: ReactNode;
  content: ReactNode;
  children?: ReactNode;
};

/// Replace Popover from antd with a custom popover implementation.
///
/// The popover is positioned relative to its parent (unlike antd's popover,
/// which uses absolute positioning on the page), so it scrolls with it.
/// It opens below its trigger, clear of the player and the stream's title or
/// offline message, and above it where the window ends first. It is aligned to
/// the trigger's right edge.
export const Popover: FC<PopoverProps> = ({ open, title, content, children }) => {
  const popover = useRef<HTMLDivElement>(null);
  const [above, setAbove] = useState(false);

  useLayoutEffect(() => {
    if (!open) return;
    const trigger = popover.current.parentElement.getBoundingClientRect();
    setAbove(trigger.bottom + popover.current.offsetHeight + 24 > window.innerHeight);
  }, [open]);

  return (
    <div className={styles.root}>
      {open && (
        <div ref={popover} className={styles.popover} data-above={above || undefined}>
          <div className={styles.title}>{title}</div>
          <div className={styles.content}>{content}</div>
        </div>
      )}
      {children}
    </div>
  );
};
