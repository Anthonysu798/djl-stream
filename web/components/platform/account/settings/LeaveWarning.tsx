import { FC, useEffect, useRef, useState } from 'react';
import { useRouter } from 'next/router';
import { Localization } from '../../../../types/localization';
import { useTranslation } from '../../../../utils/useTranslation';
import { Modal } from '../../../ui/Modal/Modal';
import { Button } from '../../Button/Button';
import styles from './settings.module.scss';

const { Account } = Localization.Platform;

// Asks before somebody leaves a page with changes that are not saved: through a
// link, with the back button or by closing the page.
export const LeaveWarning: FC<{ when: boolean }> = ({ when }) => {
  const { t } = useTranslation();
  const router = useRouter();
  const [goingTo, setGoingTo] = useState<string>();
  const mayLeave = useRef(false);

  useEffect(() => {
    if (!when) return undefined;
    mayLeave.current = false;
    let isReturning = false;

    const onClick = (event: MouseEvent) => {
      const link = (event.target as HTMLElement).closest?.<HTMLAnchorElement>('a[href]');
      const isOtherWay = event.button || event.metaKey || event.ctrlKey || event.shiftKey;
      if (!link || link.target || isOtherWay || link.origin !== window.location.origin) return;
      if (link.pathname === window.location.pathname) return;
      event.preventDefault();
      event.stopPropagation();
      setGoingTo(link.pathname + link.search);
    };
    const onUnload = (event: BeforeUnloadEvent) => {
      if (!mayLeave.current) event.preventDefault();
    };
    // The address has changed by now, so this goes forward to the page again.
    router.beforePopState(({ as }) => {
      if (mayLeave.current) return true;
      if (isReturning) {
        isReturning = false;
        return false;
      }
      isReturning = true;
      window.history.forward();
      setGoingTo(as);
      return false;
    });
    // Before the links of the router see the click.
    document.addEventListener('click', onClick, true);
    window.addEventListener('beforeunload', onUnload);
    return () => {
      document.removeEventListener('click', onClick, true);
      window.removeEventListener('beforeunload', onUnload);
      router.beforePopState(() => true);
    };
  }, [when]);

  return (
    <Modal
      open={goingTo !== undefined}
      title={t(Account.leaveTitle)}
      width="400px"
      handleCancel={() => setGoingTo(undefined)}
      footer={
        <div className={styles.dialogButtons}>
          <Button
            variant="quiet"
            onClick={() => {
              mayLeave.current = true;
              router.push(goingTo);
            }}
          >
            {t(Account.leave)}
          </Button>
          <Button variant="primary" data-autofocus onClick={() => setGoingTo(undefined)}>
            {t(Account.stay)}
          </Button>
        </div>
      }
    >
      <p className={styles.dialogText}>{t(Account.unsaved)}</p>
    </Modal>
  );
};
