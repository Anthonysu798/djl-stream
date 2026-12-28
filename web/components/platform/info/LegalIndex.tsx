import { FC } from 'react';
import Link from 'next/link';
import { Localization } from '../../../types/localization';
import { useTranslation } from '../../../utils/useTranslation';
import { LEGAL_DOCUMENTS } from './legal';
import { useFrench } from './useFrench';
import styles from './LegalPage.module.scss';

// The start of the legal pages, for somebody who only has their address.
export const LegalIndex: FC = () => {
  const { t } = useTranslation();
  const { french } = useFrench();
  return (
    <div className={styles.page}>
      <div className={styles.document}>
        <h1>{t(Localization.Platform.Info.legal)}</h1>
        <ul className={styles.index}>
          {LEGAL_DOCUMENTS.map(({ document: { slug, description }, title }) => (
            <li key={slug}>
              <Link href={`/legal/${slug}`}>
                <strong>{t(title)}</strong>
                <span lang={french ? 'fr' : 'en'} dir="ltr">
                  {french ? french.DOCUMENTS[slug].description : description}
                </span>
              </Link>
            </li>
          ))}
        </ul>
      </div>
    </div>
  );
};
