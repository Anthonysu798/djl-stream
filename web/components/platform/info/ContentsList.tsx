import { FC } from 'react';
import styles from './ContentsList.module.scss';

export type ContentsListProps = {
  // Names the list for screen readers.
  label: string;
  sections: { id: string; title: string }[];
  // The id of the section that is being read.
  current?: string;
  onChoose?: () => void;
};

// Links to the sections of a page, with a mark at the one that is being read.
export const ContentsList: FC<ContentsListProps> = ({ label, sections, current, onChoose }) => (
  <nav aria-label={label} className={styles.contents}>
    <ol>
      {sections.map(({ id, title }) => (
        <li key={id}>
          <a
            href={`#${id}`}
            aria-current={id === current ? 'location' : undefined}
            onClick={onChoose}
          >
            {title}
          </a>
        </li>
      ))}
    </ol>
  </nav>
);
