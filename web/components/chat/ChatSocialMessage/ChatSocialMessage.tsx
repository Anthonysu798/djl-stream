import { Avatar } from 'antd';
import { FC } from 'react';
import cn from 'classnames';
import { FavouriteIcon, RepeatIcon, UserAdd01Icon } from '@hugeicons/core-free-icons';
import { ChatSocialMessage as ChatMessage } from '../../../interfaces/chat-social-message.model';
import { Icon } from '../../ui/Icon/Icon';
import styles from './ChatSocialMessage.module.scss';

const icons = {
  FEDIVERSE_ENGAGEMENT_FOLLOW: UserAdd01Icon,
  FEDIVERSE_ENGAGEMENT_LIKE: FavouriteIcon,
  FEDIVERSE_ENGAGEMENT_REPOST: RepeatIcon,
};

export interface ChatSocialMessageProps {
  message: ChatMessage;
}

export const ChatSocialMessage: FC<ChatSocialMessageProps> = ({ message }) => {
  const { body, title, image, link, type } = message;
  const icon = icons[type.toString()];

  return (
    <a
      className={cn([styles.social, 'chat-message_social'])}
      href={link}
      target="_blank"
      rel="noreferrer"
    >
      <span className={styles.portrait}>
        <Avatar src={image} alt="" size={36}>
          {title.charAt(0).toUpperCase()}
        </Avatar>
        {icon && (
          <span className={styles.kind}>
            <Icon icon={icon} size={11} />
          </span>
        )}
      </span>
      <span className={styles.text}>
        <span className={styles.account}>{title}</span>
        {/* eslint-disable-next-line react/no-danger */}
        <span className={styles.body} dangerouslySetInnerHTML={{ __html: body }} />
      </span>
    </a>
  );
};
