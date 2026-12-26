import { FC, ReactNode } from 'react';
import styles from './LegalTable.module.scss';

export type LegalTableProps = {
  head: string[];
  // The first cell of a row says what the row is about.
  rows: ReactNode[][];
};

// A small table within a legal document. On a narrow page each row becomes a
// block of its own.
export const LegalTable: FC<LegalTableProps> = ({ head, rows }) => (
  <table className={styles.table}>
    <thead>
      <tr>
        {head.map(name => (
          <th key={name} scope="col">
            {name}
          </th>
        ))}
      </tr>
    </thead>
    <tbody>
      {rows.map(([about, ...cells], row) => (
        // The rows of a document never change places.
        // eslint-disable-next-line react/no-array-index-key
        <tr key={row}>
          <th scope="row">{about}</th>
          {cells.map((cell, column) => (
            // eslint-disable-next-line react/no-array-index-key
            <td key={column} data-head={head[column + 1]}>
              {cell}
            </td>
          ))}
        </tr>
      ))}
    </tbody>
  </table>
);
