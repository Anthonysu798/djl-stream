import { Modal } from 'antd';
import { ReactNode } from 'react';
import { Alert02Icon, HelpCircleIcon } from '@hugeicons/core-free-icons';
import { Icon } from '../../ui/Icon/Icon';
import styles from './confirmAction.module.scss';

export type ConfirmOptions = {
  title: ReactNode;
  // What happens next, and whether it can be undone.
  content: ReactNode;
  okText: string;
  cancelText: string;
  danger?: boolean;
  // The dialog waits for this. Return false to keep it open after a failure.
  onOk: () => Promise<unknown> | void;
};

// The one confirmation dialog. The button repeats the action, never "OK".
export const confirmAction = ({ danger = false, onOk, content, ...rest }: ConfirmOptions) => {
  const okButtonProps = { danger, type: 'primary' as const };
  const dialog = Modal.confirm({
    ...rest,
    // The row that was asked about may be gone, and the button that had focus
    // with it. The dialog itself is still being taken down here.
    afterClose: () =>
      setTimeout(() => {
        const { activeElement } = document;
        if (activeElement && activeElement !== document.body) return;
        document.getElementById('admin-content')?.focus({ preventScroll: true });
      }),
    className: styles.confirm,
    centered: true,
    width: 440,
    content: <div className={styles.content}>{content}</div>,
    icon: (
      <span className={styles.icon} data-danger={danger || undefined}>
        <Icon icon={danger ? Alert02Icon : HelpCircleIcon} size={20} />
      </span>
    ),
    okButtonProps,
    focusable: { autoFocusButton: danger ? 'cancel' : 'ok' },
    // Taking `close` leaves closing to us. Rejecting instead would also keep
    // the dialog open, but as an unhandled error in the console.
    onOk: async (close: () => void) => {
      dialog.update({ okButtonProps: { ...okButtonProps, loading: true } });
      const result = await onOk();
      if (result === false) dialog.update({ okButtonProps });
      else close();
    },
  });
  return dialog;
};
