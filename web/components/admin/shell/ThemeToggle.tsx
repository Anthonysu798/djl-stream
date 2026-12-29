import { FC } from 'react';
import { Tooltip } from 'antd';
import { Moon02Icon, Sun03Icon } from '@hugeicons/core-free-icons';
import { useTranslation } from '../../../utils/i18n';
import { Localization } from '../../../types/localization';
import { useUiTheme } from '../../theme/uiTheme';
import { Icon } from '../../ui/Icon/Icon';
import styles from './ThemeToggle.module.scss';

export type ThemeToggleProps = { placement?: 'left' | 'right' | 'top' };

export const ThemeToggle: FC<ThemeToggleProps> = ({ placement = 'top' }) => {
  const { t } = useTranslation();
  const [theme, setTheme] = useUiTheme();
  const label = t(
    theme === 'dark'
      ? Localization.Admin.Shell.useLightTheme
      : Localization.Admin.Shell.useDarkTheme,
  );

  return (
    <Tooltip title={label} placement={placement}>
      <button
        type="button"
        className={styles.toggle}
        aria-label={label}
        onClick={() => setTheme(theme === 'dark' ? 'light' : 'dark')}
      >
        <span className={styles.swap}>
          <span className={styles.icon} data-shown={theme === 'dark' || undefined}>
            <Icon icon={Moon02Icon} />
          </span>
          <span className={styles.icon} data-shown={theme === 'light' || undefined}>
            <Icon icon={Sun03Icon} />
          </span>
        </span>
      </button>
    </Tooltip>
  );
};
