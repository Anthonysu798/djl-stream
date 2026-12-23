import { Modal } from 'antd';
import { useTranslation } from '../../../utils/useTranslation';
import { Plugin } from '../../../interfaces/plugin';
import { Localization } from '../../../types/localization';
import { PluginPermissions } from './PluginPermissions';
import styles from './InstallConfirmModal.module.scss';

export type InstallConfirmModalProps = {
  // The plugin that was just installed. The dialog is open while there is one.
  plugin: Plugin | null;
  // Leaves it installed but off.
  onCancel: () => void;
  onEnable: () => void;
};

const { Plugins: P } = Localization.Admin;

// Asks whether to turn a freshly installed plugin on, once the admin can see
// everything it is allowed to do.
export const InstallConfirmModal = ({ plugin, onCancel, onEnable }: InstallConfirmModalProps) => {
  const { t } = useTranslation();
  const permissions = plugin?.permissions ?? [];

  return (
    <Modal
      centered
      width={520}
      open={!!plugin}
      title={t(P.installConfirmTitle, { name: plugin?.name ?? '' })}
      onCancel={onCancel}
      onOk={onEnable}
      okText={t(P.installConfirmEnable)}
      cancelText={t(P.installConfirmCancel)}
    >
      <p className={styles.lead}>
        {t(permissions.length === 0 ? P.installConfirmNoPermissions : P.installConfirmPrompt)}
      </p>
      {permissions.length > 0 && (
        <div className={styles.permissions}>
          <PluginPermissions
            permissions={permissions}
            pending={plugin?.pendingPermissions}
            allowedHosts={plugin?.allowedHosts}
          />
        </div>
      )}
    </Modal>
  );
};
