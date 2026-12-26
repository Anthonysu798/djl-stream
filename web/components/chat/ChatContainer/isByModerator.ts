import { ChatMessage } from '../../../interfaces/chat-message.model';
import { ConnectedClientInfoEvent } from '../../../interfaces/socket-events';
import { User } from '../../../interfaces/user.model';

export const isByModerator = ({ user }: ChatMessage | ConnectedClientInfoEvent): boolean =>
  new User(user).isModerator || user?.role === 'moderator';
