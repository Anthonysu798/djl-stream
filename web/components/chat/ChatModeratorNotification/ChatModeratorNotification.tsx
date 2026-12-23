import { SecurityCheckIcon } from '@hugeicons/core-free-icons';
import { Translation } from '../../ui/Translation/Translation';
import { Localization } from '../../../types/localization';
import { ChatNotice } from '../ChatNotice/ChatNotice';

export const ChatModeratorNotification = () => (
  <ChatNotice icon={SecurityCheckIcon} tone="raised">
    <Translation
      translationKey={Localization.Frontend.Chat.moderatorNotification}
      defaultText="You are now a moderator."
    />
  </ChatNotice>
);
