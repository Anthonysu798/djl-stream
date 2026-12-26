import { Modal as AntModal } from 'antd';
import { FC, ReactNode, useEffect, useRef, useState } from 'react';
import cn from 'classnames';
import { Cancel01Icon } from '@hugeicons/core-free-icons';
import { ErrorBoundary, getErrorMessage } from 'react-error-boundary';
import { useBackToClose } from '../../../utils/useBackToClose';
import { ComponentError } from '../ComponentError/ComponentError';
import { Icon } from '../Icon/Icon';
import { Loader } from '../Loader/Loader';
import { useSheetDrag } from './useSheetDrag';
import styles from './Modal.module.scss';

export type ModalProps = {
  title: ReactNode;
  url?: string;
  open: boolean;
  handleOk?: () => void;
  handleCancel?: () => void;
  afterClose?: () => void;
  children?: ReactNode;
  // Actions, the primary one last. They stay in view while the body scrolls.
  footer?: ReactNode;
  height?: string;
  width?: string;
  // Lets the content run to the edges of the dialog.
  flush?: boolean;
  className?: string;
  // Off for a panel that leaves the page behind it usable, like mobile chat.
  mask?: boolean;
  maskClosable?: boolean;
  keyboard?: boolean;
  destroyOnClose?: boolean;
  zIndex?: number;
};

const EXIT_FALLBACK = 500;

export const Modal: FC<ModalProps> = ({
  title,
  url = undefined,
  open,
  handleOk = undefined,
  handleCancel = undefined,
  afterClose = undefined,
  height,
  width,
  footer = null,
  flush = false,
  className,
  mask = true,
  maskClosable = true,
  keyboard = true,
  destroyOnClose = true,
  zIndex = 999,
  children = undefined,
}) => {
  const [loading, setLoading] = useState(!!url);
  // Callers often unmount the dialog as soon as they are told to close it,
  // which would cut the exit and lose the focus return. So the dialog leaves
  // first and reports the close afterwards.
  const [leaving, setLeaving] = useState(false);
  const pendingClose = useRef(false);
  const fallbackTimer = useRef<ReturnType<typeof setTimeout>>(null);

  const finishClose = () => {
    clearTimeout(fallbackTimer.current);
    if (!pendingClose.current) return;
    pendingClose.current = false;
    handleCancel?.();
    setLeaving(false);
  };

  const requestClose = () => {
    if (!handleCancel || pendingClose.current) return;
    pendingClose.current = true;
    setLeaving(true);
    fallbackTimer.current = setTimeout(finishClose, EXIT_FALLBACK);
  };

  useEffect(() => () => clearTimeout(fallbackTimer.current), []);

  useBackToClose(open && !leaving && mask && keyboard && !!handleCancel, requestClose);

  const sheet = useSheetDrag(handleCancel ? requestClose : undefined);

  return (
    <AntModal
      title={title}
      open={open && !leaving}
      onOk={handleOk}
      onCancel={requestClose}
      afterClose={() => {
        sheet.reset();
        finishClose();
        afterClose?.();
      }}
      afterOpenChange={isOpen => {
        if (isOpen) sheet.ref.current?.querySelector<HTMLElement>('[data-autofocus]')?.focus();
      }}
      closeIcon={<Icon icon={Cancel01Icon} size={18} />}
      closable={!!handleCancel}
      width={width ?? (url ? '900px' : '480px')}
      zIndex={zIndex}
      footer={footer}
      centered
      keyboard={keyboard}
      mask={mask ? { closable: maskClosable } : false}
      destroyOnHidden={destroyOnClose}
      transitionName="djl-dialog"
      maskTransitionName="djl-dialog-mask"
      rootClassName={styles.root}
      wrapClassName={cn(styles.wrap, !mask && styles.unmasked, className)}
      className={cn(styles.dialog, (flush || url) && styles.flush)}
      styles={{ body: { height: height ?? (url ? '70vh' : undefined) } }}
      modalRender={node => (
        <div ref={sheet.ref} className={styles.frame} onPointerDown={sheet.onPointerDown}>
          {node}
        </div>
      )}
    >
      <ErrorBoundary
        // eslint-disable-next-line react/no-unstable-nested-components
        fallbackRender={({ error, resetErrorBoundary }) => (
          <ComponentError
            componentName="Modal"
            message={getErrorMessage(error)}
            retryFunction={resetErrorBoundary}
          />
        )}
      >
        <div id="modal-container" className={styles.content}>
          {url && (
            <iframe
              title={typeof title === 'string' ? title : undefined}
              src={url}
              width="100%"
              height="100%"
              sandbox="allow-same-origin allow-scripts allow-popups allow-forms"
              frameBorder="0"
              allowFullScreen
              className={styles.page}
              data-loading={loading || undefined}
              onLoad={() => setLoading(false)}
            />
          )}
          {children}
          {loading && (
            <div className={styles.loading}>
              <Loader>{title}</Loader>
            </div>
          )}
        </div>
      </ErrorBoundary>
    </AntModal>
  );
};
