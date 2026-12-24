import { ChatMessage } from '../../interfaces/chat-message.model';
import { MessageType } from '../../interfaces/socket-events';

// The server returns the newest visible messages from people, and at most this
// many: maxBacklogNumber in persistence/chatmessagerepository. When more were
// missed, the older ones are left out and cannot be asked for.
const HISTORY_LIMIT = 50;

const timeOf = ({ timestamp }: ChatMessage) => new Date(timestamp).getTime();

// Puts the messages that are not in the list yet where their time belongs.
export function mergeChatHistory(messages: ChatMessage[], history: ChatMessage[]): ChatMessage[] {
  const known = new Set(messages.map(({ id }) => id));
  const missing = history.filter(({ id }) => !known.has(id));
  if (!missing.length) return messages;

  const merged = [...messages];
  missing.forEach(message => {
    const previous = merged.findLastIndex(other => timeOf(other) <= timeOf(message));
    merged.splice(previous + 1, 0, message);
  });
  return merged;
}

// The messages that the history would hold if they were still visible. System
// messages, actions and joins are never in it, so their absence says nothing.
export function findHiddenMessages(messages: ChatMessage[], history: ChatMessage[]): string[] {
  const visible = new Set(history.map(({ id }) => id));
  const oldestTime = history.length < HISTORY_LIMIT ? -Infinity : timeOf(history[0]);
  return messages
    .filter(
      message =>
        message.type === MessageType.CHAT &&
        !visible.has(message.id) &&
        timeOf(message) > oldestTime,
    )
    .map(({ id }) => id);
}
