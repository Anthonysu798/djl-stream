import { FC, useEffect, useRef, useState } from 'react';
import { Button, Input, Modal } from 'antd';
import { useTranslation } from '../../utils/i18n';
import { Localization } from '../../types/localization';
import { fetchData, FEDERATION_MESSAGE_SEND } from '../../utils/apis';
import { useToastStack } from '../arc/toast-stack/toast-stack';
import styles from './ComposeFederatedPost.module.scss';

const { TextArea } = Input;
const MAX_LENGTH = 500;

export type ComposeFederatedPostProps = {
  open: boolean;
  handleClose: () => void;
};

export const ComposeFederatedPost: FC<ComposeFederatedPostProps> = ({ open, handleClose }) => {
  const { t } = useTranslation();
  const { toast } = useToastStack();
  const { Compose } = Localization.Admin;
  const [content, setContent] = useState('');
  const [pending, setPending] = useState(false);
  const [error, setError] = useState('');
  const sending = useRef(false);

  useEffect(() => {
    if (open) setError('');
  }, [open]);

  const send = async () => {
    // A ref, because a second key press can arrive before the next render.
    if (sending.current || !content.trim()) return;
    sending.current = true;
    setPending(true);
    setError('');
    try {
      await fetchData(FEDERATION_MESSAGE_SEND, {
        data: { value: content },
        method: 'POST',
        auth: true,
      });
      setContent('');
      toast({ type: 'success', title: t(Compose.sent) });
      handleClose();
    } catch (e) {
      console.error(e);
      setError(e.message);
    } finally {
      sending.current = false;
      setPending(false);
    }
  };

  return (
    <Modal
      // The field takes focus when it is created, so each opening needs a new one.
      destroyOnHidden
      width={560}
      title={t(Compose.title)}
      open={open}
      onCancel={handleClose}
      footer={[
        <Button key="cancel" onClick={handleClose}>
          {t(Compose.cancel)}
        </Button>,
        <Button
          key="post"
          type="primary"
          onClick={send}
          disabled={!content.trim()}
          loading={pending}
        >
          {t(Compose.post)}
        </Button>,
      ]}
    >
      <p className={styles.description}>{t(Compose.description)}</p>
      <div className={styles.field}>
        <TextArea
          autoFocus
          aria-label={t(Compose.message)}
          placeholder={t(Compose.placeholder)}
          showCount
          maxLength={MAX_LENGTH}
          autoSize={{ minRows: 5, maxRows: 12 }}
          value={content}
          status={error ? 'error' : undefined}
          onChange={event => setContent(event.target.value)}
          onKeyDown={event => {
            if ((event.metaKey || event.ctrlKey) && event.key === 'Enter') send();
          }}
        />
      </div>
      {error && (
        <p className={styles.error} role="alert">
          {t(Compose.failed)}: {error}
        </p>
      )}
    </Modal>
  );
};
