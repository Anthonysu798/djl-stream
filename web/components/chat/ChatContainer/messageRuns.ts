import { ChatMessage } from '../../../interfaces/chat-message.model';
import { MessageType } from '../../../interfaces/socket-events';

const MAX_GROUP_GAP = 1000 * 120;
// A long run still repeats the name now and then.
const MAX_GROUP_SIZE = 8;

export type MessageRuns = { messages: ChatMessage[]; runs: number[] };

function continuesRun(message: ChatMessage, previous: ChatMessage): boolean {
  if (!message.user || previous.type !== MessageType.CHAT) return false;
  if (message.user.id !== previous.user.id) return false;
  if (!previous.timestamp || !message.timestamp) return false;

  const gap = new Date(message.timestamp).getTime() - new Date(previous.timestamp).getTime();
  return gap <= MAX_GROUP_GAP;
}

// The place of each message in a run by one author, from 1. Only the first of a
// run shows the name. Picks up where the last list still agrees with this one.
export function countRuns(messages: ChatMessage[], last?: MessageRuns): number[] {
  let same = 0;
  while (same < last?.messages.length && messages[same] === last.messages[same]) same += 1;

  const runs = last?.runs.slice(0, same) ?? [];
  for (let index = same; index < messages.length; index += 1) {
    const run = runs[index - 1] ?? 0;
    const continues =
      run > 0 && run < MAX_GROUP_SIZE && continuesRun(messages[index], messages[index - 1]);
    runs.push(continues ? run + 1 : 1);
  }
  return runs;
}
