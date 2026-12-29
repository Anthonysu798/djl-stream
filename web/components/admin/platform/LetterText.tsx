import { FC } from 'react';
import { CopyrightLetter } from '../../../interfaces/platform';
import { Localization } from '../../../types/localization';
import { useTranslation } from '../../../utils/useTranslation';
import { CopyButton } from '../../arc/copy-button/copy-button';
import styles from './copyright.module.scss';

const { Copyright } = Localization.Platform.Safety;
const { Announcements } = Localization.Admin;

// An email as it goes out, which the operator can also copy and send by hand.
export const LetterText: FC<{ letter: CopyrightLetter }> = ({ letter: { to, subject, body } }) => {
  const { t } = useTranslation();
  return (
    <>
      <dl className={styles.facts}>
        <dt>{t(Copyright.to)}</dt>
        <dd>{to || t(Copyright.noAddress)}</dd>
        <dt>{t(Announcements.subject)}</dt>
        <dd>{subject}</dd>
      </dl>
      {/* It scrolls, so the keyboard has to get there. */}
      {/* eslint-disable-next-line jsx-a11y/no-noninteractive-tabindex */}
      <div className={styles.text} dir="auto" tabIndex={0} role="group" aria-label={subject}>
        {body}
      </div>
      <CopyButton value={body} label={t(Copyright.copy)} />
    </>
  );
};
