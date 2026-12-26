import { atom } from 'jotai';
import { ChatMessage } from '../../interfaces/chat-message.model';
import { CurrentUser } from '../../interfaces/current-user';
import type WebsocketService from '../../services/websocket-service';

// The state of one chat. The server's own chat keeps it in the store of the
// page, and every channel in a store of its own, so that two chats never mix.

// How many messages the chat keeps, which is twenty times what a reload brings
// back. The oldest leave a hundred at a time.
export const MESSAGE_LIMIT = 1000;
export const MESSAGE_LIMIT_SLACK = 100;

// The `null as T` casts matter: this project compiles without strictNullChecks,
// so a bare null would match jotai's read-function overload and produce a
// read-only atom instead of a writable one.
export const currentUserAtom = atom<CurrentUser>(null as CurrentUser);

export const chatMessagesAtom = atom<ChatMessage[]>([]);

// When this viewer can write in chat again, on this device's clock. Null unless
// a moderator has timed them out.
export const chatTimeoutEndAtom = atom<number | null>(null as number | null);

// Stores chat input draft to preserve text across mobile/desktop mode switches
export const chatInputDraftAtom = atom<string>('');

export const websocketServiceAtom = atom<WebsocketService>(null as WebsocketService);

export const clockSkewAtom = atom<Number>(0.0);

// Whether somebody has scrolled up in the chat. No message leaves meanwhile, so
// that nothing moves under them.
export const isReadingBackAtom = atom<boolean>(false);

export const removedMessageIdsAtom = atom<ReadonlySet<string>>(new Set<string>());

export const visibleChatMessagesSelector = atom<ChatMessage[]>(get => {
  const messages: ChatMessage[] = get(chatMessagesAtom);
  const removedIds = get(removedMessageIdsAtom);
  return removedIds.size ? messages.filter(message => !removedIds.has(message.id)) : messages;
});
