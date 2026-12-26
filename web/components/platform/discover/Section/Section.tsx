import { FC, ReactNode, useId } from 'react';
import Link from 'next/link';
import type { LinkProps } from 'next/link';
import { ArrowRight01Icon } from '@hugeicons/core-free-icons';
import { Localization } from '../../../../types/localization';
import { useTranslation } from '../../../../utils/useTranslation';
import { Icon } from '../../../ui/Icon/Icon';
import styles from './Section.module.scss';

export type SectionProps = {
  title: string;
  // The page with all of it.
  href?: LinkProps['href'];
  children: ReactNode;
};

export const Section: FC<SectionProps> = ({ title, href, children }) => {
  const { t } = useTranslation();
  const id = useId();
  return (
    <section className={styles.section} aria-labelledby={id}>
      <div className={styles.head}>
        <h2 id={id}>{title}</h2>
        {href && (
          <Link href={href} aria-describedby={id}>
            {t(Localization.Platform.Discover.showAll)}
            <Icon icon={ArrowRight01Icon} size={16} />
          </Link>
        )}
      </div>
      {children}
    </section>
  );
};
