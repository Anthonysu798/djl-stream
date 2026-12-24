import cn from 'classnames';
import { FC } from 'react';
import { Logo } from '../../ui/Logo/Logo';
import { LinkedText } from '../../ui/LinkedText/LinkedText';
import { SocialLinks } from '../../ui/SocialLinks/SocialLinks';
import { SocialLink } from '../../../interfaces/social-link.model';
import styles from './ContentHeader.module.scss';

export type ContentHeaderProps = {
  name: string;
  summary: string;
  tags: string[];
  links: SocialLink[];
  logo: string;
};

export const ContentHeader: FC<ContentHeaderProps> = ({ name, summary, logo, tags, links }) => (
  <div className={styles.root}>
    <div className={styles.logoTitleSection}>
      <div className={styles.logo}>
        <Logo src={logo} />
      </div>
      <div className={styles.titleSection}>
        <h2 className={cn(styles.title, 'header-title')}>{name}</h2>
        <h3 className={cn(styles.subtitle, 'header-subtitle')}>
          <LinkedText>{summary}</LinkedText>
        </h3>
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
    </div>
  </div>
);
