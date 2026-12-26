import { FC, ReactNode } from 'react';
import { Localization } from '../../../../types/localization';
import { useTranslation } from '../../../../utils/useTranslation';
import { Button } from '../../Button/Button';
import { errorKey } from '../../errors';
import { CategoryCover } from '../CategoryCover/CategoryCover';
import styles from './Notice.module.scss';

export type NoticeProps = {
  // The heading of the page where the notice is all there is.
  as?: 'h1' | 'h2' | 'h3';
  title: string;
  children?: ReactNode;
  // What to do next, the best way first.
  actions?: ReactNode;
  // The slug of a category whose picture belongs here.
  picture?: string;
};

// Says why there is nothing here and what to do about it.
export const Notice: FC<NoticeProps> = ({
  as: Heading = 'h2',
  title,
  children,
  actions,
  picture,
}) => (
  <div className={styles.notice}>
    {picture && <CategoryCover slug={picture} className={styles.picture} />}
    <div className={styles.words}>
      <Heading>{title}</Heading>
      {children && <p>{children}</p>}
      {actions && <div className={styles.actions}>{actions}</div>}
    </div>
  </div>
);

export const LoadFailed: FC<{ error: unknown; retry: () => void }> = ({ error, retry }) => {
  const { t } = useTranslation();
  const { Discover } = Localization.Platform;
  return (
    <div role="alert">
      <Notice
        title={t(Discover.loadFailed)}
        actions={<Button onClick={retry}>{t(Discover.tryAgain)}</Button>}
      >
        {t(errorKey(error))}
      </Notice>
    </div>
  );
};
