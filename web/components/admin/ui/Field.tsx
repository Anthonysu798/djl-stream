import { FC, ReactNode, useId } from 'react';
import cn from 'classnames';
import { describeControl } from './describeControl';
import styles from './Field.module.scss';

// The names of some settings are only in English, and kept in one piece where the page
// runs the other way.
const inOnePiece = (text: ReactNode) =>
  typeof text === 'string' &&
  !/\p{Script=Arabic}|\p{Script=Hebrew}|\p{Script=Thaana}/u.test(text) ? (
    <bdi>{text}</bdi>
  ) : (
    text
  );

export type FieldProps = {
  label?: ReactNode;
  // What the setting does, in one sentence.
  tip?: ReactNode;
  htmlFor?: string;
  // Id for the label, for controls that need aria-labelledby.
  labelId?: string;
  required?: boolean;
  // Puts the control under the label at full width: long text, tables, editors.
  stacked?: boolean;
  // Keeps a small control such as a switch beside its label on narrow screens.
  compact?: boolean;
  // Sits under the control: status, save and reset.
  footer?: ReactNode;
  className?: string;
  children: ReactNode;
};

// One setting. Label and explanation on the left, control on the right,
// collapsing to a single column when its container is narrow.
export const Field: FC<FieldProps> = ({
  label,
  tip,
  htmlFor,
  labelId,
  required = false,
  stacked = false,
  compact = false,
  footer,
  className,
  children,
}) => {
  const id = useId();
  const tipId = tip && (htmlFor || labelId) ? `${id}-tip` : undefined;
  return (
    <div className={cn(styles.field, className)}>
      <div
        className={cn(
          styles.grid,
          stacked && styles.stacked,
          compact && styles.compact,
          !label && !tip && styles.bare,
        )}
      >
        {(label || tip) && (
          <div className={styles.text}>
            {label && (
              <label htmlFor={htmlFor} id={labelId} className={styles.label}>
                {inOnePiece(label)}
                {required && (
                  <span className={styles.required} aria-hidden="true">
                    *
                  </span>
                )}
              </label>
            )}
            {tip && (
              <div id={tipId} className={styles.tip}>
                {inOnePiece(tip)}
              </div>
            )}
          </div>
        )}
        <div className={styles.control}>
          {describeControl(children, tipId)}
          {footer}
        </div>
      </div>
    </div>
  );
};

// Shows and hides the save row under a field without the page jumping.
export const FieldFooter: FC<{ open: boolean; children: ReactNode }> = ({ open, children }) => (
  <div className={cn(styles.footer, open && styles.open)} inert={open ? undefined : ('' as never)}>
    <div className={styles.footerClip}>
      <div className={styles.footerRow}>{children}</div>
    </div>
  </div>
);
