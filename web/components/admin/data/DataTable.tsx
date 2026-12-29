import { ReactNode } from 'react';
import { Table } from 'antd';
import type { TableProps } from 'antd';
import type { ColumnType } from 'antd/es/table';
import cn from 'classnames';
import { Localization } from '../../../types/localization';
import { useTranslation } from '../../../utils/useTranslation';
import styles from './DataTable.module.scss';

export type DataColumn<T> = ColumnType<T> & {
  // Names the value once the table has turned into a list.
  label?: string;
  // Where the cell goes in that list: `lead` opens the entry, `actions` sits
  // opposite it, `block` takes a full line without a label.
  narrow?: 'lead' | 'actions' | 'block' | 'hidden';
};

export type DataTableProps<T> = Omit<TableProps<T>, 'columns' | 'loading' | 'locale'> & {
  columns: DataColumn<T>[];
  loading?: boolean;
  // Shown in place of rows. Usually an EmptyState.
  empty?: ReactNode;
};

const SKELETON_ROWS = ['a', 'b', 'c', 'd', 'e'];

// The admin's table: sticky header, quiet rows, and a list instead of a
// sideways scroll when its container is narrow.
export function DataTable<T extends object>({
  columns,
  loading = false,
  empty,
  className,
  dataSource,
  ...rest
}: DataTableProps<T>) {
  const { t } = useTranslation();
  const isEmpty = !dataSource?.length;
  const waiting = loading && isEmpty;

  const cells = columns.map(({ label, narrow, onCell, ...column }) => ({
    ...column,
    title:
      column.title ??
      ((narrow === 'actions' || column.key === 'actions') && (
        <span className="visually-hidden">{t(Localization.Admin.Shell.actions)}</span>
      )),
    onCell: (record: T, index?: number) => ({
      ...onCell?.(record, index),
      'data-label': label ?? (typeof column.title === 'string' ? column.title : undefined),
      'data-narrow': narrow,
    }),
  }));

  return (
    <div className={styles.wrap} aria-busy={loading || undefined}>
      <Table<T>
        size="small"
        pagination={false}
        {...rest}
        className={cn(styles.table, isEmpty && styles.isEmpty, className)}
        columns={cells}
        dataSource={dataSource}
        loading={loading && !isEmpty ? { spinning: true, delay: 300 } : false}
        locale={{
          emptyText: waiting ? (
            <div className={styles.skeleton}>
              {SKELETON_ROWS.map(row => (
                <span key={row} className={styles.skeletonRow}>
                  <span />
                  <span />
                  <span />
                </span>
              ))}
            </div>
          ) : (
            empty
          ),
        }}
      />
    </div>
  );
}
