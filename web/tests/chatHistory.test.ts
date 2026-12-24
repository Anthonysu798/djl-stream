import { findHiddenMessages, mergeChatHistory } from '../components/stores/chatHistory';
import { ChatMessage } from '../interfaces/chat-message.model';
import { MessageType } from '../interfaces/socket-events';

const at = (second: number, type = MessageType.CHAT) =>
  ({
    id: `m${second}`,
    type,
    timestamp: new Date(second * 1000).toISOString(),
  }) as unknown as ChatMessage;
const NOW = 60_000;
const range = (from: number, to: number) =>
  Array.from({ length: to - from + 1 }, (_, index) => at(from + index));
const ids = (messages: ChatMessage[]) => messages.map(({ id }) => id);

describe('mergeChatHistory', () => {
  it('puts missed messages where their time belongs, without duplicates', () => {
    const merged = mergeChatHistory([at(1), at(2), at(6)], [at(2), at(3), at(4), at(6)]);
    expect(ids(merged)).toEqual(['m1', 'm2', 'm3', 'm4', 'm6']);
  });

  it('keeps the same list when nothing was missed', () => {
    const messages = [at(1), at(2)];
    expect(mergeChatHistory(messages, [at(2)])).toBe(messages);
  });

  it('leaves the order of what was already there alone', () => {
    const untimed = { id: 'untimed', type: MessageType.SYSTEM } as unknown as ChatMessage;
    const merged = mergeChatHistory([at(1), untimed, at(5)], [at(3)]);
    expect(ids(merged)).toEqual(['m1', 'm3', 'untimed', 'm5']);
  });
});

describe('findHiddenMessages', () => {
  it('finds messages from people that the history no longer has', () => {
    expect(findHiddenMessages([at(1), at(2), at(3)], [at(3)], NOW)).toEqual(['m1', 'm2']);
    expect(findHiddenMessages([at(1)], [], NOW)).toEqual(['m1']);
  });

  it('leaves out what the history never holds', () => {
    const others = [
      at(1, MessageType.SYSTEM),
      at(2, MessageType.USER_JOINED),
      at(3, MessageType.CHAT_ACTION),
      at(4, MessageType.FEDIVERSE_ENGAGEMENT_FOLLOW),
    ];
    expect(findHiddenMessages(others, [], NOW)).toEqual([]);
  });

  it('does not judge messages from before a history that was cut off at its limit', () => {
    const history = range(11, 61).filter(({ id }) => id !== 'm30');
    expect(history).toHaveLength(50);
    expect(findHiddenMessages(range(1, 61), history, NOW)).toEqual(['m30']);
  });

  it('does not judge messages that the server may have deleted for their age', () => {
    const hours = (count: number) => count * 60 * 60 * 1000;
    expect(findHiddenMessages([at(1), at(4000)], [], hours(2) + 2000)).toEqual(['m4000']);
  });
});
