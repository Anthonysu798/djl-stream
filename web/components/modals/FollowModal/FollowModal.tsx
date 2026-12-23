import { FC } from 'react';
import { useTranslation } from '../../../utils/useTranslation';
import styles from './FollowModal.module.scss';
import { FollowForm } from './FollowForm';
import { CopyButton } from '../../arc/copy-button/copy-button';
import { Modal } from '../../ui/Modal/Modal';
import { Translation } from '../../ui/Translation/Translation';
import { Localization } from '../../../types/localization';

const copy = Localization.Frontend.FollowModal;

export type FollowModalProps = {
  open: boolean;
  handleClose: () => void;
  account: string;
  name: string;
};

export const FollowModal: FC<FollowModalProps> = ({ open, handleClose, account, name }) => {
  const { t } = useTranslation();
  return (
    <Modal title={t(copy.title, { name })} open={open} handleCancel={handleClose} width="460px">
      <div id="follow-modal">
        <p className={styles.description}>
          <Translation
            translationKey={copy.description}
            defaultText="Follow on the Fediverse and get a post when this stream goes live."
          />{' '}
          <a
            href="https://github.com/Anthonysu798/djl-stream/blob/develop/docs/guide.md#fediverse"
            target="_blank"
            rel="noreferrer"
          >
            <Translation
              translationKey={copy.learnFediverse}
              defaultText="What is the Fediverse?"
            />
          </a>
        </p>
        <div className={styles.account}>
          <img src="/logo" alt="" className={styles.logo} />
          <div className={styles.accountText}>
            <div className={styles.name}>{name}</div>
            <div className={styles.address}>{account}</div>
          </div>
          {account && (
            <CopyButton value={account} label={t(copy.copyAccount)} iconOnly variant="plain" />
          )}
        </div>
        <FollowForm handleClose={handleClose} />
      </div>
    </Modal>
  );
};
