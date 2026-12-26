import { FC } from 'react';
import { Localization } from '../../../types/localization';
import { useTranslation } from '../../../utils/useTranslation';
import { ChannelLink } from '../links';
import { usePlatformInfo } from '../session';
import { useOperator } from './useOperator';
import styles from './Help.module.scss';

const { Info } = Localization.Platform;

// Where to go with a question that the help does not answer.
export const StillStuck: FC = () => {
  const { t } = useTranslation();
  const name = usePlatformInfo()?.name || 'DJL Stream';
  const { contact, link } = useOperator();
  return (
    <section className={styles.stuck}>
      <h2>{t(Info.stillStuck)}</h2>
      <p>{t(Info.stillStuckText, { name })}</p>
      <p className={styles.stuckLinks}>
        {link && <a href={link}>{t(Info.writeOperator, { contact })}</a>}
        <ChannelLink handle="main">{t(Info.openSiteChannel)}</ChannelLink>
      </p>
    </section>
  );
};
