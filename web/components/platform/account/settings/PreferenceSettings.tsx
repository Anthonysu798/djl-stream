import { FC } from 'react';
import { Localization } from '../../../../types/localization';
import { useTranslation } from '../../../../utils/useTranslation';
import SegmentedControl from '../../../arc/segmented-control/segmented-control';
import { UiTheme } from '../../../theme/uiTheme';
import { LanguageMenu } from '../../LanguageMenu/LanguageMenu';
import { usePreferences } from '../usePreferences';
import { SettingsRow } from './SettingsFrame';
import styles from './settings.module.scss';

const { Account, Shell } = Localization.Platform;

export const PreferenceSettings: FC = () => {
  const { t } = useTranslation();
  const { theme, chooseTheme } = usePreferences();

  return (
    <>
      <p className={styles.note}>{t(Account.preferencesHelp)}</p>
      <SettingsRow title={t(Shell.language)}>
        <div className={styles.end}>
          <LanguageMenu asField />
        </div>
      </SettingsRow>
      <SettingsRow title={t(Account.theme)}>
        <div className={styles.end}>
          <SegmentedControl
            label={t(Account.theme)}
            value={theme}
            onValueChange={value => chooseTheme(value as UiTheme)}
            options={[
              { value: 'dark', label: t(Account.dark) },
              { value: 'light', label: t(Account.light) },
            ]}
          />
        </div>
      </SettingsRow>
    </>
  );
};
