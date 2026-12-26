import cn from 'classnames';
import { FC } from 'react';
import { LinkedText } from '../../ui/LinkedText/LinkedText';
import { SocialLinks } from '../../ui/SocialLinks/SocialLinks';
import { SocialLink } from '../../../interfaces/social-link.model';
import styles from './ContentHeader.module.scss';

export type ContentHeaderProps = {
  name: string;
  summary: string;
  tags: string[];
  links: SocialLink[];
};

// What the owner says about the server. The name is in the row under the video,
// so here it is only for screen readers.
export const ContentHeader: FC<ContentHeaderProps> = ({ name, summary, tags, links }) => (
  <div className={styles.root}>
    <h2 className="header-title visually-hidden">{name}</h2>
    {summary && (
      <p className={cn(styles.subtitle, 'header-subtitle')}>
        <LinkedText>{summary}</LinkedText>
      </p>
    )}
    <div className={styles.meta}>
      {tags.length > 0 && (
        <div className={styles.tagList}>
          {tags.map(tag => (
            <span key={tag}>#{tag}</span>
          ))}
        </div>
      )}
      <SocialLinks links={links} />
    </div>
  </div>
);
