import { FC, useState } from 'react';
import Link from 'next/link';
import { Localization } from '../../../types/localization';
import { useTranslation } from '../../../utils/useTranslation';
import { NoticeForm } from './NoticeForm';
import { NoticeSent } from './NoticeSent';
import styles from './copyright.module.scss';

const { Copyright } = Localization.Platform;

type Sent = { reference: string; email: string };

// Where somebody sends the operator a notice about copyright, without an account.
export const CopyrightNoticePage: FC = () => {
  const { t } = useTranslation();
  const [sent, setSent] = useState<Sent>();

  if (sent) return <NoticeSent {...sent} />;
  return (
    <div className={styles.page}>
      <h1>{t(Copyright.title)}</h1>
      <div className={styles.lead}>
        <p>{t(Copyright.intro)}</p>
        <p>{t(Copyright.whatHappens)}</p>
        <p>
          <Link href="/legal/copyright#notice">{t(Copyright.more)}</Link>
        </p>
      </div>
      <p className={styles.warning}>{t(Copyright.invalid)}</p>
      <NoticeForm onSent={(reference, email) => setSent({ reference, email })} />
    </div>
  );
};
