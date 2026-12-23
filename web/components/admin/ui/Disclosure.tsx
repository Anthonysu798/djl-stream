import { FC, ReactNode, useId, useState } from 'react';
import cn from 'classnames';
import { ArrowDown01Icon } from '@hugeicons/core-free-icons';
import { Icon } from '../../ui/Icon/Icon';
import { Reveal } from './Reveal';
import styles from './Disclosure.module.scss';

export type DisclosureProps = {
  title: ReactNode;
  description?: ReactNode;
  defaultOpen?: boolean;
  // Without its own frame, for use inside a panel or dialog.
  plain?: boolean;
  children: ReactNode;
};

// Settings most people never need, one click away.
export const Disclosure: FC<DisclosureProps> = ({
  title,
  description,
  defaultOpen = false,
  plain = false,
  children,
}) => {
  const [open, setOpen] = useState(defaultOpen);
  const id = useId();

  return (
    <section className={cn(styles.disclosure, plain && styles.plain)}>
      <button
        type="button"
        className={styles.trigger}
        aria-expanded={open}
        aria-controls={id}
        onClick={() => setOpen(!open)}
      >
        <span>
          <span className={styles.title}>{title}</span>
          {description && <span className={styles.description}>{description}</span>}
        </span>
        <Icon icon={ArrowDown01Icon} size={18} className={cn(styles.arrow, open && styles.open)} />
      </button>
      <Reveal open={open} id={id}>
        <div className={styles.content}>{children}</div>
      </Reveal>
    </section>
  );
};
