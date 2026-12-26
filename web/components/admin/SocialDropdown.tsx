import { FC } from 'react';
import { Select } from 'antd';
import { useTranslation } from '../../utils/i18n';
import { SocialHandleDropdownItem } from '../../types/config-section';
import { OTHER_SOCIAL_HANDLE_OPTION } from '../../utils/config-constants';
import { Localization } from '../../types/localization';
import { Field } from './ui/Field';
import styles from './SocialDropdown.module.scss';

export type DropdownProps = {
  iconList: SocialHandleDropdownItem[];
  selectedOption: string;
  onSelected: any;
};

export const SocialDropdown: FC<DropdownProps> = ({ iconList, selectedOption, onSelected }) => {
  const { t } = useTranslation();

  return (
    <Field
      label={t(Localization.Admin.SocialLinks.platform)}
      tip={t(Localization.Admin.SocialLinks.platformTip)}
      htmlFor="social-platform"
      stacked
    >
      <Select
        id="social-platform"
        className={styles.select}
        placeholder={t(Localization.Admin.SocialLinks.platformPlaceholder)}
        value={selectedOption === '' ? null : selectedOption}
        onSelect={(value: string) => onSelected?.(value)}
        showSearch={{ optionFilterProp: 'name' }}
        options={[
          ...iconList.map(({ platform, icon, key }) => ({
            value: key,
            name: platform,
            label: (
              <span className={styles.option}>
                <img src={icon} alt="" />
                {platform}
              </span>
            ),
          })),
          {
            value: OTHER_SOCIAL_HANDLE_OPTION,
            name: t(Localization.Admin.SocialLinks.other),
            label: t(Localization.Admin.SocialLinks.other),
          },
        ]}
      />
    </Field>
  );
};
