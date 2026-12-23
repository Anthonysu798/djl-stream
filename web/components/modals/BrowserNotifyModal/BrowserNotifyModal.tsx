import { Button, Alert } from 'antd';
import { FC, ReactNode, useState } from 'react';
import {
  Notification03Icon,
  NotificationOff01Icon,
  PlusSignSquareIcon,
  Share03Icon,
  Tick02Icon,
} from '@hugeicons/core-free-icons';
import { useAtomValue } from 'jotai';
import { ErrorBoundary, getErrorMessage } from 'react-error-boundary';
import { useTranslation } from '../../../utils/useTranslation';
import { accessTokenAtom, clientConfigStateAtom } from '../../stores/ClientConfigStore';
import {
  registerWebPushNotifications,
  saveNotificationRegistration,
} from '../../../services/notifications-service';
import styles from './BrowserNotifyModal.module.scss';
import { ComponentError } from '../../ui/ComponentError/ComponentError';
import { Icon, IconProps } from '../../ui/Icon/Icon';
import { Modal } from '../../ui/Modal/Modal';
import { Translation } from '../../ui/Translation/Translation';
import { Localization } from '../../../types/localization';

import { isMobileSafariHomeScreenApp, isMobileSafariIos } from '../../../utils/helpers';
import { arePushNotificationSupported } from '../../../utils/browserPushNotifications';

const copy = Localization.Frontend.BrowserNotifyModal;

type NotifyStateProps = {
  icon: IconProps['icon'];
  tone?: 'ok' | 'neutral';
  title: ReactNode;
  children: ReactNode;
};

// Every outcome that leaves nothing to press here.
const NotifyState: FC<NotifyStateProps> = ({ icon, tone = 'neutral', title, children }) => (
  <div className={styles.state} data-tone={tone}>
    <span className={styles.stateIcon}>
      <Icon icon={icon} size={22} />
    </span>
    <h3 className={styles.stateTitle}>{title}</h3>
    <p className={styles.stateText}>{children}</p>
  </div>
);

const NotificationsNotSupported = ({ local = false }: { local?: boolean }) => (
  <NotifyState
    icon={NotificationOff01Icon}
    title={<Translation translationKey={copy.unsupportedTitle} defaultText="Not available here" />}
  >
    {local ? (
      <Translation
        translationKey={copy.unsupportedLocal}
        defaultText="Browser notifications do not work on a local server."
      />
    ) : (
      <Translation
        translationKey={copy.unsupported}
        defaultText="This browser does not support notifications."
      />
    )}
  </NotifyState>
);

const NotificationsEnabled = () => (
  <NotifyState
    icon={Tick02Icon}
    tone="ok"
    title={
      <Translation translationKey={copy.enabledTitle} defaultText="Notifications are enabled" />
    }
  >
    <Translation
      translationKey={copy.enabledDescription}
      defaultText="To stop notifications from {{hostname}}, open the permissions for this site in your browser and turn them off. <a href='https://github.com/Anthonysu798/djl-stream/blob/develop/docs/guide.md#notifications'>Learn more</a>"
      vars={{ hostname: window.location.hostname.toString() }}
    />
  </NotifyState>
);

const NotificationsDenied = () => (
  <NotifyState
    icon={NotificationOff01Icon}
    title={
      <Translation translationKey={copy.deniedTitle} defaultText="Notifications are blocked" />
    }
  >
    <Translation
      translationKey={copy.deniedDescription}
      defaultText="To allow notifications from {{hostname}}, open the permissions for this site in your browser and turn them on. Then reload this page. <a href='https://github.com/Anthonysu798/djl-stream/blob/develop/docs/guide.md#notifications'>Learn more</a>"
      vars={{ hostname: window.location.hostname.toString() }}
    />
  </NotifyState>
);

const MobileSafariInstructions = () => (
  <div>
    <h3 className={styles.stateTitle}>
      <Translation translationKey={copy.iosTitle} defaultText="Get notified on iOS" />
    </h3>
    <p className={styles.description}>
      <Translation
        translationKey={copy.iosDescription}
        defaultText="iPhone and iPad need the stream on your home screen first."
      />
    </p>
    <ol className={styles.steps}>
      <li>
        <span>
          <Translation translationKey={copy.iosStepShare} defaultText="In Safari, tap" />{' '}
          <strong>
            <Translation translationKey={copy.iosShareButton} defaultText="Share" />
          </strong>
        </span>
        <Icon icon={Share03Icon} size={20} />
      </li>
      <li>
        <span>
          <Translation translationKey={copy.iosStepAdd} defaultText="Scroll down and tap" />{' '}
          <strong>
            <Translation
              translationKey={copy.iosAddToHomeScreen}
              defaultText="Add to Home Screen"
            />
          </strong>
        </span>
        <Icon icon={PlusSignSquareIcon} size={20} />
      </li>
      <li>
        <span>
          <Translation translationKey={copy.iosStepConfirm} defaultText="Name it, then tap" />{' '}
          <strong>
            <Translation translationKey={copy.iosAddButton} defaultText="Add" />
          </strong>
        </span>
      </li>
      <li>
        <Translation
          translationKey={copy.iosNameAndTap}
          defaultText="Open the new icon on your home screen"
        />
      </li>
      <li>
        <span>
          <Translation
            translationKey={copy.iosComeBack}
            defaultText="Come back to this screen, turn on notifications and choose"
          />{' '}
          <strong>
            <Translation translationKey={copy.iosAllowPrompt} defaultText="Allow" />
          </strong>
        </span>
      </li>
    </ol>
  </div>
);

// A drawing of the prompt the browser is about to show, not a control.
const PermissionPopupPreview = () => (
  <div className={styles.stage}>
    <div id="browser-push-preview-box" className={styles.prompt} aria-hidden="true">
      <div className={styles.promptTitle}>
        <Translation
          translationKey={copy.permissionWantsTo}
          defaultText="{{hostname}} wants to"
          vars={{ hostname: window.location.hostname }}
        />
      </div>
      <div className={styles.promptLine}>
        <Icon icon={Notification03Icon} size={16} />
        <Translation translationKey={copy.showNotifications} defaultText="Show notifications" />
      </div>
      <div className={styles.promptButtons}>
        <span>
          <Translation translationKey={copy.blockButton} defaultText="Block" />
        </span>
        <span className={styles.promptAllow}>
          <Translation translationKey={copy.allowButton} defaultText="Allow" />
        </span>
      </div>
    </div>
    <p className={styles.stageHint}>
      <Translation
        translationKey={copy.previewHint}
        defaultText="Your browser asks next. Choose Allow."
      />
    </p>
  </div>
);

const NotifyModalContent = () => {
  const { t } = useTranslation();
  const [error, setError] = useState<string>(null);
  const accessToken = useAtomValue(accessTokenAtom);
  const config = useAtomValue(clientConfigStateAtom);
  const [browserPushPermissionsPending, setBrowserPushPermissionsPending] =
    useState<boolean>(false);
  const notificationsPermitted =
    arePushNotificationSupported() && Notification.permission === 'granted';
  const notificationsDenied =
    arePushNotificationSupported() && Notification.permission === 'denied';

  const { notifications } = config;
  const { browser } = notifications;
  const { publicKey } = browser;

  const browserPushSupported =
    browser.enabled && (arePushNotificationSupported() || isMobileSafariHomeScreenApp());

  // If notification permissions are granted, show user info how to disable them
  if (notificationsPermitted) {
    return <NotificationsEnabled />;
  }

  if (notificationsDenied) {
    return <NotificationsDenied />;
  }

  if (isMobileSafariIos() && !isMobileSafariHomeScreenApp()) {
    return <MobileSafariInstructions />;
  }

  const startBrowserPushRegistration = async () => {
    // If notification permissions are already denied or granted, don't do anything.
    if (arePushNotificationSupported() && Notification.permission !== 'default') {
      return;
    }

    setBrowserPushPermissionsPending(true);
    try {
      const subscription = await registerWebPushNotifications(publicKey);
      saveNotificationRegistration('BROWSER_PUSH_NOTIFICATION', subscription, accessToken);
      setError(null);
    } catch (e) {
      setError(
        t(copy.errorMessage, {
          message: e.message,
        }),
      );
    }
    setBrowserPushPermissionsPending(false);
  };

  if (window.location.hostname === 'localhost') {
    return <NotificationsNotSupported local />;
  }

  if (!browserPushSupported) {
    return <NotificationsNotSupported />;
  }

  return (
    <ErrorBoundary
      // eslint-disable-next-line react/no-unstable-nested-components
      fallbackRender={({ error: e, resetErrorBoundary }) => (
        <ComponentError
          componentName="BrowserNotifyModal"
          message={getErrorMessage(e)}
          retryFunction={resetErrorBoundary}
        />
      )}
    >
      <p className={styles.description}>
        <Translation
          translationKey={copy.mainDescription}
          defaultText="Get a notification in this browser each time the stream goes live."
        />{' '}
        <Translation
          translationKey={copy.learnMoreAboutNotifications}
          defaultText="<a href='https://github.com/Anthonysu798/djl-stream/blob/develop/docs/guide.md#notifications'>Learn more</a>"
        />
      </p>
      {error && (
        <Alert
          title={
            <Translation
              translationKey={copy.errorTitle}
              defaultText="Could not turn on notifications"
            />
          }
          description={error}
          type="error"
          showIcon
          closable={{ onClose: () => setError(null) }}
          className={styles.errorAlert}
        />
      )}
      <PermissionPopupPreview />
      <Button
        type="primary"
        size="large"
        block
        loading={browserPushPermissionsPending}
        onClick={startBrowserPushRegistration}
      >
        <Translation translationKey={copy.enableButton} defaultText="Turn on notifications" />
      </Button>
    </ErrorBoundary>
  );
};

export type BrowserNotifyModalProps = {
  open: boolean;
  handleClose: () => void;
};

export const BrowserNotifyModal: FC<BrowserNotifyModalProps> = ({ open, handleClose }) => {
  const { t } = useTranslation();
  return (
    <Modal title={t(copy.title)} open={open} handleCancel={handleClose} width="440px">
      <NotifyModalContent />
    </Modal>
  );
};
