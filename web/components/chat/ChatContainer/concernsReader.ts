import { ChatMessage } from '../../../interfaces/chat-message.model';
import { MessageType } from '../../../interfaces/socket-events';
import { messageText } from '../../../utils/messageText';
import { findName } from '../findName';

// The latest message that names the reader and is not their own.
export const latestMention = (
  added: ChatMessage[],
  reader: { id: string; name: string },
): ChatMessage | undefined =>
  added.findLast(
    ({ type, user, body }) =>
      (type === MessageType.CHAT || type === MessageType.SYSTEM) &&
      (!user || user.id !== reader.id) &&
      !!findName(messageText(body), reader.name),
  );

// Whether messages of the reader were taken out of the chat. Old ones that made
// room for new ones leave from the start of the list, which nobody did to them.
export const wasHidden = (
  before: ChatMessage[],
  after: ChatMessage[],
  readerId: string,
): boolean => {
  if (!readerId || !after.length) return false;
  const start = before.findIndex(({ id }) => id === after[0].id);
  if (start < 0) return false;
  const left = new Set(after.map(({ id }) => id));
  return before
    .slice(start)
    .some(
      ({ id, type, user }) => type === MessageType.CHAT && user?.id === readerId && !left.has(id),
    );
};
