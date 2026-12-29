import { FC } from 'react';
import { Button, Dropdown } from 'antd';
import { useTranslation } from '../../../utils/i18n';
import {
  FavouriteIcon,
  Flag01Icon,
  MoreHorizontalIcon,
  Notification03Icon,
} from '@hugeicons/core-free-icons';
import { returnMenuFocus } from '../../../utils/returnMenuFocus';
import { Localization } from '../../../types/localization';
import { Icon } from '../../ui/Icon/Icon';
import styles from './ActionButtonMenu.module.scss';
import { ExternalAction, ExternalActionUtils } from '../../../interfaces/external-action';

const NOTIFY_KEY = 'notify';
const FOLLOW_KEY = 'follow';
const REPORT_KEY = 'report';

export type ActionButtonMenuProps = {
  actions: ExternalAction[];
  showFollowItem?: boolean;
  showNotifyItem?: boolean;
  externalActionSelected: (action: ExternalAction) => void;
  notifyItemSelected: () => void;
  followItemSelected?: () => void;
  // Without it, there is nothing to report.
  reportItemSelected?: () => void;
  className?: string;
};

export const ActionButtonMenu: FC<ActionButtonMenuProps> = ({
  actions,
  externalActionSelected,
  notifyItemSelected,
  followItemSelected,
  reportItemSelected,
  showFollowItem,
  showNotifyItem,
  className,
}) => {
  const { t } = useTranslation();
  const onClick = a => {
    if (a.key === NOTIFY_KEY) {
      notifyItemSelected();
      return;
    }
    if (a.key === FOLLOW_KEY) {
      followItemSelected?.();
      return;
    }
    if (a.key === REPORT_KEY) {
      reportItemSelected?.();
      return;
    }
    // Find the action using the utility function
    const action = ExternalActionUtils.findByKey(actions, a.key);
    if (action) {
      externalActionSelected(action);
    }
  };

  const items = actions.map(action => ({
    key: ExternalActionUtils.generateKey(action),
    label: (
      <span className={styles.item}>
        {action.icon && <img className={styles.icon} src={action.icon} alt="" />}
        {action.title}
      </span>
    ),
  }));

  if (showFollowItem) {
    items.unshift({
      key: FOLLOW_KEY,
      label: (
        <span className={styles.item}>
          <Icon icon={FavouriteIcon} size={18} />
          {t(Localization.Frontend.Page.followStream)}
        </span>
      ),
    });
  }

  if (showNotifyItem) {
    items.unshift({
      key: NOTIFY_KEY,
      label: (
        <span className={styles.item}>
          <Icon icon={Notification03Icon} size={18} />
          {t(Localization.Frontend.Page.notifyWhenLive)}
        </span>
      ),
    });
  }

  if (reportItemSelected) {
    items.push({
      key: REPORT_KEY,
      label: (
        <span className={styles.item}>
          <Icon icon={Flag01Icon} size={18} />
          {t(Localization.Platform.Channel.report)}
        </span>
      ),
    });
  }

  return (
    <Dropdown
      autoFocus
      onOpenChange={returnMenuFocus}
      menu={{ items, onClick }}
      placement="bottomRight"
      trigger={['click']}
      className={className}
    >
      <Button
        shape="circle"
        onClick={e => e.preventDefault()}
        icon={<Icon icon={MoreHorizontalIcon} size={20} />}
        aria-label={t(Localization.Frontend.Page.moreActions)}
      />
    </Dropdown>
  );
};
