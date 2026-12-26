import { FC } from 'react';
import dynamic from 'next/dynamic';
import { ChannelCard } from '../../../interfaces/platform';
import { Localization } from '../../../types/localization';
import { useTranslation } from '../../../utils/useTranslation';
import { Loader } from '../../ui/Loader/Loader';
import type { Follow } from '../channel/useFollow';
import styles from './OwnChat.module.scss';

const { Creator } = Localization.Platform;

const ChannelChat = dynamic(() => import('../channel/ChannelChat').then(mod => mod.ChannelChat), {
  ssr: false,
  loading: () => <Loader size={20} />,
});

// Nobody follows their own channel, and the owner is never asked to.
const NO_FOLLOW: Follow = { isFollowing: false, busy: false, toggle: async () => undefined };

export type OwnChatProps = {
  // Missing until the server has answered.
  channel?: ChannelCard;
};

// The chat of the own channel, to read, answer and moderate.
export const OwnChat: FC<OwnChatProps> = ({ channel }) => {
  const { t } = useTranslation();
  return (
    <section className={styles.chat} aria-label={t(Creator.yourChat)}>
      <h2>{t(Creator.yourChat)}</h2>
      <div className={styles.room}>
        {channel ? <ChannelChat channel={channel} follow={NO_FOLLOW} /> : <Loader size={20} />}
      </div>
    </section>
  );
};
