import { FC, useEffect, useState } from 'react';
import Link from 'next/link';
import { Cancel01Icon } from '@hugeicons/core-free-icons';
import { Localization } from '../../../../types/localization';
import { useTranslation } from '../../../../utils/useTranslation';
import { Button } from '../../Button/Button';
import { usePlatformInfo, useSession } from '../../session';
import styles from './HomePage.module.scss';

const { Discover, Shell } = Localization.Platform;

const DISMISSED_STORAGE_KEY = 'djl-guest-line';

// Tells guests what an account is good for, until they have read it.
export const GuestLine: FC = () => {
  const { t } = useTranslation();
  const { known, account } = useSession();
  const info = usePlatformInfo();
  const [dismissed, setDismissed] = useState(true);

  useEffect(() => {
    try {
      setDismissed(window.localStorage.getItem(DISMISSED_STORAGE_KEY) === '1');
    } catch {
      setDismissed(false);
    }
  }, []);

  if (dismissed || !known || account || !info?.signupsOpen) return null;

  const dismiss = () => {
    setDismissed(true);
    try {
      window.localStorage.setItem(DISMISSED_STORAGE_KEY, '1');
    } catch {
      // It comes back on the next visit when storage is blocked.
    }
  };

  return (
    <div className={styles.guest}>
      <p>
        {t(Discover.guestLine)} <Link href="/signup">{t(Shell.signUp)}</Link>
      </p>
      <Button
        variant="quiet"
        size="small"
        icon={Cancel01Icon}
        aria-label={t(Discover.dismiss)}
        onClick={dismiss}
      />
    </div>
  );
};
