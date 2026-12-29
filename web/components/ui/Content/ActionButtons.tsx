import { Dispatch, FC, SetStateAction, useState } from 'react';
import classNames from 'classnames';
import dynamic from 'next/dynamic';
import { ExternalAction, ExternalActionUtils } from '../../../interfaces/external-action';
import { ActionButtonMenu } from '../../action-buttons/ActionButtonMenu/ActionButtonMenu';
import { ActionButtonRow } from '../../action-buttons/ActionButtonRow/ActionButtonRow';
import { FollowButton } from '../../action-buttons/FollowButton';
import { NotifyButton } from '../../action-buttons/NotifyButton';
import { ShareButton } from '../../action-buttons/ShareButton/ShareButton';
import styles from './Content.module.scss';
import { ActionButton } from '../../action-buttons/ActionButton/ActionButton';

interface ActionButtonProps {
  supportFediverseFeatures: boolean;
  externalActions: ExternalAction[];
  supportsBrowserNotifications: boolean;
  showNotifyReminder: any;
  setShowFollowModal: Dispatch<SetStateAction<boolean>>;
  setShowNotifyModal: Dispatch<SetStateAction<boolean>>;
  disableNotifyReminderPopup: () => void;
  externalActionSelected: (action: ExternalAction) => void;
  // Keeps every button in view on small screens instead of folding them into
  // a menu.
  expanded?: boolean;
  // What the operator calls the site.
  name: string;
}

const NotifyReminderPopup = dynamic(
  () => import('../NotifyReminderPopup/NotifyReminderPopup').then(mod => mod.NotifyReminderPopup),
  {
    ssr: false,
  },
);

const ReportDialog = dynamic(
  () => import('../../platform/channel/ReportDialog').then(mod => mod.ReportDialog),
  {
    ssr: false,
  },
);

const ActionButtons: FC<ActionButtonProps> = ({
  supportFediverseFeatures,
  supportsBrowserNotifications,
  showNotifyReminder,
  setShowFollowModal,
  setShowNotifyModal,
  disableNotifyReminderPopup,
  externalActions,
  externalActionSelected,
  expanded = false,
  name,
}) => {
  const [isReporting, setIsReporting] = useState(false);
  // It is only loaded for somebody who wants to report something.
  const [hasReported, setHasReported] = useState(false);
  const report = () => {
    setHasReported(true);
    setIsReporting(true);
  };
  const externalActionButtons = externalActions.map(action => (
    <ActionButton
      key={ExternalActionUtils.generateKey(action)}
      action={action}
      primary={false}
      externalActionSelected={externalActionSelected}
    />
  ));

  // Follow leads when it is on offer, and Notify moves into the menu.
  const foldedNotify = supportFediverseFeatures && supportsBrowserNotifications;

  return (
    <div className={classNames(styles.actionButtonsContainer, expanded && styles.expandedActions)}>
      <div className={styles.desktopActionButtons}>
        <ActionButtonRow>
          <ShareButton />
          {externalActionButtons}
          {supportsBrowserNotifications && (
            <NotifyReminderPopup
              open={showNotifyReminder}
              notificationClicked={() => setShowNotifyModal(true)}
              notificationClosed={() => disableNotifyReminderPopup()}
            >
              <NotifyButton
                primary={!supportFediverseFeatures}
                onClick={() => setShowNotifyModal(true)}
              />
            </NotifyReminderPopup>
          )}
          {supportFediverseFeatures && (
            <FollowButton size="small" onClick={() => setShowFollowModal(true)} />
          )}
          <ActionButtonMenu
            actions={[]}
            externalActionSelected={externalActionSelected}
            notifyItemSelected={() => setShowNotifyModal(true)}
            reportItemSelected={report}
          />
        </ActionButtonRow>
      </div>
      <div className={styles.mobileActionButtons}>
        {supportFediverseFeatures && (
          <FollowButton id={undefined} onClick={() => setShowFollowModal(true)} />
        )}
        {!supportFediverseFeatures && supportsBrowserNotifications && (
          <NotifyButton primary id={undefined} onClick={() => setShowNotifyModal(true)} />
        )}
        <ShareButton />
        <ActionButtonMenu
          actions={externalActions}
          showNotifyItem={foldedNotify}
          externalActionSelected={externalActionSelected}
          notifyItemSelected={() => setShowNotifyModal(true)}
          reportItemSelected={report}
        />
      </div>
      {hasReported && (
        <ReportDialog
          handle="main"
          name={name}
          open={isReporting}
          onClose={() => setIsReporting(false)}
        />
      )}
    </div>
  );
};

export default ActionButtons;
