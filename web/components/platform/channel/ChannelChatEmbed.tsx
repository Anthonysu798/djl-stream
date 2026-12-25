import { FC } from 'react';
import { Localization } from '../../../types/localization';
import { useTranslation } from '../../../utils/useTranslation';
import { Loader } from '../../ui/Loader/Loader';
import { errorKey } from '../errors';
import { PageHead } from '../info/PageHead';
import { ChannelChat } from './ChannelChat';
import { useChannel } from './useChannel';
import styles from './Embeds.module.scss';

// The chat of a channel to read along, for a stream's own picture or a second
// window.
export const ChannelChatEmbed: FC<{ handle: string }> = ({ handle }) => {
  const { t } = useTranslation();
  const { page, error } = useChannel(handle, undefined);

  if (!page) {
    return (
      <div className={styles.frame}>
        {error ? (
          <p>{t(errorKey(error))}</p>
        ) : (
          <Loader>{t(Localization.Frontend.Chat.connecting)}</Loader>
        )}
      </div>
    );
  }
  return (
    <div className={styles.chat}>
      <PageHead title={page.channel.name} isPrivate />
      <ChannelChat channel={page.channel} />
    </div>
  );
};
