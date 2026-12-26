import { ChatRules } from './platform';
import { ChatRole, User } from './user.model';

export enum MessageType {
  CHAT = 'CHAT',
  PING = 'PING',
  NAME_CHANGE = 'NAME_CHANGE',
  COLOR_CHANGE = 'COLOR_CHANGE',
  PONG = 'PONG',
  SYSTEM = 'SYSTEM',
  USER_JOINED = 'USER_JOINED',
  USER_PARTED = 'USER_PARTED',
  CHAT_ACTION = 'CHAT_ACTION',
  FEDIVERSE_ENGAGEMENT_FOLLOW = 'FEDIVERSE_ENGAGEMENT_FOLLOW',
  FEDIVERSE_ENGAGEMENT_LIKE = 'FEDIVERSE_ENGAGEMENT_LIKE',
  FEDIVERSE_ENGAGEMENT_REPOST = 'FEDIVERSE_ENGAGEMENT_REPOST',
  CONNECTED_USER_INFO = 'CONNECTED_USER_INFO',
  ERROR_USER_DISABLED = 'ERROR_USER_DISABLED',
  ERROR_NEEDS_REGISTRATION = 'ERROR_NEEDS_REGISTRATION',
  ERROR_MAX_CONNECTIONS_EXCEEDED = 'ERROR_MAX_CONNECTIONS_EXCEEDED',
  VISIBILITY_UPDATE = 'VISIBILITY-UPDATE',
  // Only the chats of channels send these two.
  CHAT_ROOM = 'CHAT_ROOM',
  CHAT_REFUSED = 'CHAT_REFUSED',
}

// Why somebody can't write in the chat of a channel, or can't write this.
export type ChatRefusalCode =
  | 'slow_mode'
  | 'followers_only'
  | 'account_age'
  | 'level'
  | 'banned'
  | 'email_unverified'
  | 'links'
  | 'blocked_word'
  | 'too_fast'
  | 'repeated'
  | 'too_long'
  | 'spam'
  | 'signed_out'
  | 'suspended';

export interface SocketEvent {
  id: string;
  timestamp: Date;
  type: MessageType;
}

export interface ConnectedClientInfoEvent extends SocketEvent {
  user: User;
  // When the user can write again. Missing unless they are timed out.
  timeoutUntil?: string;
}
export class ChatEvent implements SocketEvent {
  constructor(message) {
    this.id = message.id;
    this.timestamp = message.timestamp;
    this.type = message.type;
    this.body = message.body;
    if (message.user) {
      this.user = new User(message.user);
    }
  }

  timestamp: Date;

  type: MessageType;

  id: string;

  user: User;

  body: string;
}

export interface NameChangeEvent extends SocketEvent {
  user: User;
  oldName: string;
}

export interface MessageVisibilityEvent extends SocketEvent {
  visible: boolean;
  ids: string[];
}

export interface FediverseEvent extends SocketEvent {
  title: string;
  image: string;
  link: string;
  body: string;
}

// The rules of a channel's chat, and whether one may write there. Comes first
// and after every change.
export interface ChatRoomEvent extends SocketEvent {
  canChat: boolean;
  code?: ChatRefusalCode;
  role?: ChatRole;
  // When a ban ends. A ban for good has none.
  until?: string;
  rules: ChatRules;
}

// The answer to a message that was not accepted.
export interface ChatRefusedEvent extends SocketEvent {
  code: ChatRefusalCode;
  // In how many seconds the same message could be accepted.
  retryAfter?: number;
  // The number that was not reached: minutes, a level, or the most characters.
  needed?: number;
}
