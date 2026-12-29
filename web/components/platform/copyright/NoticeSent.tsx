import { FC, useEffect, useRef } from 'react';
import { Localization } from '../../../types/localization';
import { useTranslation } from '../../../utils/useTranslation';
import { CopyButton } from '../../arc/copy-button/copy-button';
import { isolate } from '../account/isolate';
import styles from './copyright.module.scss';

const { Copyright } = Localization.Platform;

export type NoticeSentProps = {
  reference: string;
  email: string;
};

// Says that a notice arrived and how it goes on. The reference is only here.
export const NoticeSent: FC<NoticeSentProps> = ({ reference, email }) => {
  const { t } = useTranslation();
  const heading = useRef<HTMLHeadingElement>(null);

  // The form is gone, and with it whatever had the focus. This is at the top of the
  // page, and the button was at its end.
  useEffect(() => {
    heading.current.focus({ preventScroll: true });
    window.scrollTo(0, 0);
  }, []);

  return (
    <div className={styles.page}>
      <h1 ref={heading} tabIndex={-1}>
        {t(Copyright.sentTitle)}
      </h1>
      <dl className={styles.reference}>
        <dt>{t(Copyright.reference)}</dt>
        <dd>
          <bdi>{reference}</bdi>
          <CopyButton value={reference} />
        </dd>
      </dl>
      <div className={styles.lead}>
        <p>{t(Copyright.sentReference)}</p>
        <p>{t(Copyright.sentNext, { email: isolate(email) })}</p>
        <p>{t(Copyright.sentCourt)}</p>
      </div>
    </div>
  );
};
