import { FC } from 'react';
import { useAtomValue } from 'jotai';
import { useTranslation } from '../../../utils/i18n';
import styles from './Footer.module.scss';
import { serverStatusState } from '../../stores/ClientConfigStore';
import { Localization } from '../../../types';
import Translation from '../Translation/Translation';

export const Footer: FC = () => {
  const clientStatus = useAtomValue(serverStatusState);
  const { versionNumber } = clientStatus;
  const { t } = useTranslation();
  return (
    <footer className={styles.footer} id="footer">
      <span id="djl-stream-powered-by-text">
        <Translation
          translationKey={Localization.Common.poweredByVersion}
          vars={{ versionNumber }}
          defaultText="Powered by <a href='https://github.com/Anthonysu798/djl-stream'>DJL Stream v{{versionNumber}}</a>"
        />
      </span>
      <span className={styles.links}>
        <a
          href="https://github.com/Anthonysu798/djl-stream/blob/develop/docs/guide.md"
          target="_blank"
          rel="noreferrer"
        >
          {t(Localization.Frontend.Footer.documentation)}
        </a>
        <a
          href="https://github.com/Anthonysu798/djl-stream/blob/develop/CONTRIBUTING.md"
          target="_blank"
          rel="noreferrer"
        >
          {t(Localization.Frontend.Footer.contribute)}
        </a>
        <a href="https://github.com/Anthonysu798/djl-stream" target="_blank" rel="noreferrer">
          {t(Localization.Frontend.Footer.source)}
        </a>
      </span>
    </footer>
  );
};
