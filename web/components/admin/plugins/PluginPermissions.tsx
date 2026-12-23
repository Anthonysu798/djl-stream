import { FC, useId, useState } from 'react';
import cn from 'classnames';
import { ArrowDown01Icon } from '@hugeicons/core-free-icons';
import { useTranslation } from '../../../utils/useTranslation';
import { PluginPermission } from '../../../interfaces/plugin';
import { Localization } from '../../../types/localization';
import { Icon } from '../../ui/Icon/Icon';
import { Pill } from '../data/Pill';
import { Reveal } from '../ui/Reveal';
import { permissionDescriptionKey, permissionNameKey } from './permissionDescriptions';
import styles from './PluginPermissions.module.scss';

export type PluginPermissionsProps = {
  permissions: string[];
  // Permissions the plugin has asked for since it was approved.
  pending?: string[];
  // The hosts it may reach, listed under the network permission.
  allowedHosts?: string[];
};

const { Plugins: P } = Localization.Admin;

// What a plugin may do, in words, so approving it is an informed choice.
export const PluginPermissions: FC<PluginPermissionsProps> = ({
  permissions,
  pending = [],
  allowedHosts = [],
}) => {
  const { t } = useTranslation();

  return (
    <ul className={styles.list}>
      {permissions.map(permission => {
        const nameKey = permissionNameKey[permission];
        const descriptionKey = permissionDescriptionKey[permission];
        const hosts = permission === PluginPermission.NetworkFetch ? allowedHosts : [];
        return (
          <li key={permission} className={styles.permission}>
            <span className={styles.name}>
              {nameKey ? t(nameKey) : permission}
              {pending.includes(permission) && <Pill tone="warning">{t(P.newPermission)}</Pill>}
            </span>
            {descriptionKey && <span className={styles.description}>{t(descriptionKey)}</span>}
            {hosts.length > 0 && (
              <span className={styles.description}>
                {t(P.allowedHostsLabel)}{' '}
                {hosts.map(host => (
                  <code key={host} className={styles.host}>
                    {host}
                  </code>
                ))}
              </span>
            )}
          </li>
        );
      })}
    </ul>
  );
};

// The same list folded behind its count, for a card.
export const PermissionsToggle: FC<PluginPermissionsProps> = props => {
  const { t } = useTranslation();
  const [open, setOpen] = useState(false);
  const id = useId();
  const { permissions } = props;

  if (permissions.length === 0) return <p className={styles.none}>{t(P.noPermissionsNeeded)}</p>;

  return (
    <div className={styles.fold}>
      <button
        type="button"
        className={styles.trigger}
        aria-expanded={open}
        aria-controls={id}
        onClick={() => setOpen(!open)}
      >
        {t(permissions.length === 1 ? P.onePermission : P.permissionCount, {
          count: permissions.length,
        })}
        <Icon icon={ArrowDown01Icon} size={15} className={cn(styles.arrow, open && styles.open)} />
      </button>
      <Reveal open={open} id={id}>
        <div className={styles.folded}>
          <PluginPermissions {...props} />
        </div>
      </Reveal>
    </div>
  );
};
