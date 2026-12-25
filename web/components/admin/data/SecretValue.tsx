import { FC, useState } from 'react';
import { Button } from 'antd';
import { useTranslation } from '../../../utils/i18n';
import { ViewIcon, ViewOffSlashIcon } from '@hugeicons/core-free-icons';
import { Localization } from '../../../types/localization';
import { CopyButton } from '../../arc/copy-button/copy-button';
import { Icon } from '../../ui/Icon/Icon';
import styles from './SecretValue.module.scss';

export type SecretValueProps = {
  value: string;
  // Names the secret for screen readers: "Copy token for Raid bot".
  copyLabel: string;
  defaultVisible?: boolean;
};

// A token or key: hidden until asked for, copied without showing it.
export const SecretValue: FC<SecretValueProps> = ({ value, copyLabel, defaultVisible = false }) => {
  const { t } = useTranslation();
  const [visible, setVisible] = useState(defaultVisible);

  return (
    <span className={styles.secret}>
      <code className={styles.value} data-visible={visible || undefined}>
        {visible ? value : `${'•'.repeat(10)}${value.slice(-4)}`}
      </code>
      <Button
        type="text"
        size="small"
        className={styles.button}
        aria-pressed={visible}
        aria-label={t(visible ? Localization.Admin.Data.hide : Localization.Admin.Data.show)}
        icon={
          <span className={styles.swap} data-on={visible || undefined}>
            <Icon icon={ViewIcon} size={16} />
            <Icon icon={ViewOffSlashIcon} size={16} />
          </span>
        }
        onClick={() => setVisible(!visible)}
      />
      <CopyButton value={value} label={copyLabel} iconOnly variant="plain" />
    </span>
  );
};
