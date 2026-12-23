import { Tabs } from 'antd';
import { useAtomValue } from 'jotai';
import { FC } from 'react';
import { useTranslation } from 'next-export-i18n';
import { AtIcon, Globe02Icon } from '@hugeicons/core-free-icons';
import { ErrorBoundary, getErrorMessage } from 'react-error-boundary';
import { IndieAuthModal } from '../IndieAuthModal/IndieAuthModal';
import { FediAuthModal } from '../FediAuthModal/FediAuthModal';
import { getPendingFediverseAuth } from '../../../utils/fediverseAuthSession';

import styles from './AuthModal.module.scss';
import {
  currentUserAtom,
  chatAuthenticatedAtom,
  accessTokenAtom,
  clientConfigStateAtom,
} from '../../stores/ClientConfigStore';
import { ComponentError } from '../../ui/ComponentError/ComponentError';
import { Icon } from '../../ui/Icon/Icon';
import { Modal } from '../../ui/Modal/Modal';
import { Localization } from '../../../types/localization';

export type AuthModalProps = {
  open: boolean;
  handleClose: () => void;
  forceTabs?: boolean;
};

export const AuthModal: FC<AuthModalProps> = ({ open, handleClose, forceTabs }) => {
  const { t } = useTranslation();
  const authenticated = useAtomValue(chatAuthenticatedAtom);
  const accessToken = useAtomValue(accessTokenAtom);
  const currentUser = useAtomValue(currentUserAtom);
  const clientConfig = useAtomValue(clientConfigStateAtom);

  if (!currentUser) {
    return null;
  }
  const { displayName } = currentUser;
  const { federation } = clientConfig;
  const { enabled: fediverseEnabled } = federation;

  const items = [
    {
      key: '1',
      label: (
        <span className={styles.tab}>
          <Icon icon={Globe02Icon} size={16} />
          IndieAuth
        </span>
      ),
      children: (
        <IndieAuthModal
          authenticated={authenticated}
          displayName={displayName}
          accessToken={accessToken}
        />
      ),
    },
    {
      key: '2',
      label: (
        <span className={styles.tab}>
          <Icon icon={AtIcon} size={16} />
          FediAuth
        </span>
      ),
      children: (
        <FediAuthModal
          authenticated={authenticated}
          displayName={displayName}
          accessToken={accessToken}
        />
      ),
    },
  ];

  // If a fediverse verification is still in progress (restored after a reload),
  // open straight to that tab so the recovered code-entry step is visible. Only
  // when federation is enabled, since the FediAuth tab is unreachable otherwise.
  const defaultActiveKey = fediverseEnabled && getPendingFediverseAuth() ? '2' : '1';

  return (
    // A stray tap outside must not cost someone the code they are entering, so
    // the mask does not close this one and its content survives closing.
    <Modal
      title={t(Localization.Frontend.AuthModal.title)}
      open={open}
      handleCancel={handleClose}
      maskClosable={false}
      destroyOnClose={false}
      width="460px"
    >
      <ErrorBoundary
        // eslint-disable-next-line react/no-unstable-nested-components
        fallbackRender={({ error, resetErrorBoundary }) => (
          <ComponentError
            componentName="AuthModal"
            message={getErrorMessage(error)}
            retryFunction={resetErrorBoundary}
          />
        )}
      >
        <Tabs
          className={styles.tabs}
          defaultActiveKey={defaultActiveKey}
          items={items}
          renderTabBar={fediverseEnabled || forceTabs ? undefined : () => null}
        />
      </ErrorBoundary>
    </Modal>
  );
};
