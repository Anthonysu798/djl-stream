import { FC } from 'react';
import cn from 'classnames';
import { Cancel01Icon, Globe02Icon, UnfoldMoreIcon } from '@hugeicons/core-free-icons';
import { languageOf } from '../../../i18n/languages';
import { Localization } from '../../../types/localization';
import { languageTag } from '../../../utils/format';
import { useSelectedLanguage } from '../../../utils/i18n';
import { useTranslation } from '../../../utils/useTranslation';
import { Icon } from '../../ui/Icon/Icon';
import { DropPanel, useDropPanel } from '../account/DropPanel/DropPanel';
import { LanguageList } from '../account/LanguageList/LanguageList';
import { usePreferences } from '../account/usePreferences';
import { Button } from '../Button/Button';
import styles from './LanguageMenu.module.scss';

const { Account, Shell } = Localization.Platform;

const Panel: FC = () => {
  const { t } = useTranslation();
  const { lang, chooseLanguage } = usePreferences();
  const { close, isSheet } = useDropPanel();
  return (
    <div className={styles.panel} data-sheet={isSheet || undefined}>
      {isSheet && (
        <div className={styles.head}>
          <h2>{t(Shell.language)}</h2>
          <Button
            variant="quiet"
            icon={Cancel01Icon}
            aria-label={t(Account.close)}
            onClick={close}
          />
        </div>
      )}
      <LanguageList
        current={lang}
        onChoose={code => {
          chooseLanguage(code);
          close();
        }}
      />
    </div>
  );
};

export type LanguageMenuProps = {
  // Shows the name of the language beside the icon.
  showName?: boolean;
  // Looks like a field, for a row of settings.
  asField?: boolean;
};

export const LanguageMenu: FC<LanguageMenuProps> = ({ showName = false, asField = false }) => {
  const { t } = useTranslation();
  const { lang } = useSelectedLanguage();
  const name = languageOf(lang)?.name;
  const label = t(Shell.language);

  return (
    <DropPanel
      label={label}
      trigger={props => (
        <button
          type="button"
          {...props}
          className={cn(styles.trigger, showName && styles.named, asField && styles.field)}
          aria-label={`${label}: ${name}`}
        >
          <Icon icon={Globe02Icon} size={showName ? 17 : 20} />
          {(showName || asField) && (
            <bdi lang={languageTag(lang)} className={styles.name}>
              {name}
            </bdi>
          )}
          {asField && <Icon icon={UnfoldMoreIcon} size={16} />}
        </button>
      )}
    >
      <Panel />
    </DropPanel>
  );
};
