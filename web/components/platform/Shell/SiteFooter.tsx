import { FC } from 'react';
import Link from 'next/link';
import { Localization } from '../../../types/localization';
import { useTranslation } from '../../../utils/useTranslation';
import { LanguageMenu } from '../LanguageMenu/LanguageMenu';
import { PixelLogo } from '../PixelLogo/PixelLogo';
import styles from './SiteFooter.module.scss';

const { Shell } = Localization.Platform;

export const SiteFooter: FC = () => {
  const { t } = useTranslation();
  return (
    <footer className={styles.footer}>
      <PixelLogo height={14} />
      <nav aria-label={t(Shell.footer)}>
        <Link href="/help">{t(Shell.help)}</Link>
        <Link href="/legal/terms">{t(Shell.terms)}</Link>
        <Link href="/legal/privacy">{t(Shell.privacy)}</Link>
        <Link href="/legal/guidelines">{t(Shell.guidelines)}</Link>
      </nav>
      <LanguageMenu showName />
    </footer>
  );
};
