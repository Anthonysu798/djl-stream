import { FC, ReactNode } from 'react';
import { Button, Checkbox } from 'antd';
import { useTranslation } from '../../../utils/i18n';
import { Localization } from '../../../types/localization';
import styles from './CheckRows.module.scss';

export type CheckRow = {
  value: string;
  label: ReactNode;
  description?: ReactNode;
  // Flags a choice that hands over real control.
  badge?: ReactNode;
};

export type CheckRowsProps = {
  legend: ReactNode;
  hint?: ReactNode;
  rows: CheckRow[];
  value: string[];
  onChange: (value: string[]) => void;
  error?: ReactNode;
  // Puts label and description on one line, for long lists.
  dense?: boolean;
};

// A set of permissions or events as rows that say what each one means.
export const CheckRows: FC<CheckRowsProps> = ({
  legend,
  hint,
  rows,
  value,
  onChange,
  error,
  dense = false,
}) => {
  const { t } = useTranslation();
  const all = rows.every(row => value.includes(row.value));

  return (
    <fieldset className={styles.set} data-dense={dense || undefined}>
      <legend className={styles.legend}>{legend}</legend>
      <div className={styles.head}>
        {hint && <span className={styles.hint}>{hint}</span>}
        <Button
          type="link"
          size="small"
          className={styles.all}
          onClick={() => onChange(all ? [] : rows.map(row => row.value))}
        >
          {t(all ? Localization.Admin.Data.selectNone : Localization.Admin.Data.selectAll)}
        </Button>
      </div>
      <div className={styles.rows}>
        {rows.map(row => (
          <Checkbox
            key={row.value}
            className={styles.row}
            checked={value.includes(row.value)}
            onChange={event =>
              onChange(
                event.target.checked
                  ? [...value, row.value]
                  : value.filter(item => item !== row.value),
              )
            }
          >
            <span className={styles.label}>
              {row.label}
              {row.badge}
            </span>
            {row.description && <span className={styles.description}>{row.description}</span>}
          </Checkbox>
        ))}
      </div>
      {error && (
        <div className={styles.error} role="alert">
          {error}
        </div>
      )}
    </fieldset>
  );
};
