import { CSSProperties, FC } from 'react';
import { useTranslation } from '../../../../utils/i18n';
import { Localization } from '../../../../types/localization';
import styles from './AppearancePreview.module.scss';

export type AppearancePreviewProps = {
  name: string;
  // Theme variable names, without the leading dashes, to CSS values.
  values: Record<string, string>;
};

const CHAT_NAMES = ['June', 'Marlow', 'Ines', 'Oskar', 'Tape', 'Wren', 'Sol', 'Kit'];

// The viewer page in miniature, painted with values that are not saved yet.
export const AppearancePreview: FC<AppearancePreviewProps> = ({ name, values }) => {
  const { t } = useTranslation();
  const variables = Object.fromEntries(
    Object.entries(values).map(([key, value]) => [`--${key}`, value]),
  ) as CSSProperties;

  return (
    <div className={styles.page} style={variables} aria-hidden="true">
      <div className={styles.header}>
        <span className={styles.avatar} />
        {name}
      </div>
      <div className={styles.body}>
        <div className={styles.main}>
          <div className={styles.video} />
          <div className={styles.heading}>
            <div>
              <div className={styles.title}>{t(Localization.Admin.Appearance.previewTitle)}</div>
              <div className={styles.status}>1:24:07</div>
            </div>
            <span className={styles.button}>{t(Localization.Admin.Appearance.previewFollow)}</span>
          </div>
          <div className={styles.content}>
            {t(Localization.Admin.Appearance.previewText)}
            <span />
            <span />
          </div>
        </div>
        <div className={styles.chat}>
          {CHAT_NAMES.map((chatName, index) => (
            <div key={chatName} className={styles.message}>
              <strong style={{ color: `var(--theme-color-users-${index})` }}>{chatName}</strong>{' '}
              {index % 3 === 0 && t(Localization.Admin.Appearance.previewMessage)}
              {index % 3 !== 0 && <span className={styles.line} />}
            </div>
          ))}
        </div>
      </div>
    </div>
  );
};
