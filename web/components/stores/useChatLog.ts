import { useEffect, useRef } from 'react';
import { useAtomValue, useSetAtom, useStore } from 'jotai';
import { ChatMessage } from '../../interfaces/chat-message.model';
import { SocketEvent } from '../../interfaces/socket-events';
import { findHiddenMessages, mergeChatHistory } from './chatHistory';
import {
  chatMessagesAtom,
  clockSkewAtom,
  isReadingBackAtom,
  MESSAGE_LIMIT,
  MESSAGE_LIMIT_SLACK,
  removedMessageIdsAtom,
  visibleChatMessagesSelector,
} from './chatAtoms';

const DROP_DELAY = 400;

// How long to wait before asking for the chat history again after a failure.
const HISTORY_RETRY_DELAYS = [2000, 10_000];

const RECENT = 50;

export type ChatLog = {
  add: (message: SocketEvent) => void;
  setVisibility: (ids: string[], visible: boolean) => void;
  // Asks for the history and puts it where it belongs.
  load: () => Promise<void>;
  // Messages may be missing from now on.
  disconnected: () => void;
  // Messages arrive again.
  connected: () => void;
  // The socket brought something about these messages, which is newer than a
  // history that is still under way.
  heard: (...ids: string[]) => void;
};

// The messages of one chat: what the socket brings, the history around it, and
// no more than a page can hold. Which chat depends on the store around it.
export const useChatLog = (getHistory: () => Promise<ChatMessage[]>): ChatLog => {
  const store = useStore();
  const setMessages = useSetAtom(chatMessagesAtom);
  const setRemovedIds = useSetAtom(removedMessageIdsAtom);
  const isReadingBack = useAtomValue(isReadingBackAtom);
  const messageCount = useAtomValue(chatMessagesAtom).length;
  const hasTooMany = !isReadingBack && messageCount > MESSAGE_LIMIT + MESSAGE_LIMIT_SLACK;

  const request = useRef<{ changedIds: Set<string> }>(null);
  const hasMissed = useRef(false);
  const retry = useRef<{ failures: number; timer?: ReturnType<typeof setTimeout> }>({
    failures: 0,
  });
  // The socket keeps the functions of the first render.
  const latest = useRef(getHistory);
  useEffect(() => {
    latest.current = getHistory;
  });

  // A history that came first can have the message already.
  const add = (message: SocketEvent) =>
    setMessages(messages =>
      message.id && messages.slice(-RECENT).some(({ id }) => id === message.id)
        ? messages
        : [...messages, message as ChatMessage],
    );

  const setVisibility = (ids: string[], visible: boolean) => {
    if (!ids.length) return;
    setRemovedIds(current => {
      const removed = new Set(current);
      ids.forEach(id => (visible ? removed.delete(id) : removed.add(id)));
      return removed;
    });
  };

  const heard = (...ids: string[]) => ids.forEach(id => request.current?.changedIds.add(id));

  // It also shows what happened to the messages that are already there while the
  // connection was gone.
  const load = async () => {
    const mine = { changedIds: new Set<string>() };
    request.current = mine;
    hasMissed.current = false;
    clearTimeout(retry.current.timer);
    try {
      const history = await latest.current();
      // A later connection has asked again.
      if (request.current !== mine) return;
      // The server answers null when it could not read the history.
      if (!Array.isArray(history)) throw new Error('no history');
      request.current = null;
      retry.current.failures = 0;

      const isUnchanged = (id: string) => !mine.changedIds.has(id);
      const visibleIds = new Set(history.map(({ id }) => id));
      const hidden = findHiddenMessages(
        store.get(visibleChatMessagesSelector),
        history,
        Date.now() + Number(store.get(clockSkewAtom)),
      );
      const shownAgain = [...store.get(removedMessageIdsAtom)].filter(id => visibleIds.has(id));
      setVisibility(hidden.filter(isUnchanged), false);
      setVisibility(shownAgain.filter(isUnchanged), true);
      setMessages(messages => mergeChatHistory(messages, history));
    } catch (error) {
      // Tries again shortly, and at the next connection. Not everyone at once,
      // since a server that just came back has many viewers asking.
      if (request.current === mine) {
        request.current = null;
        hasMissed.current = true;
        const delay = HISTORY_RETRY_DELAYS[retry.current.failures];
        retry.current.failures += 1;
        if (delay) retry.current.timer = setTimeout(load, delay * (1 + Math.random()));
      }
      console.error(`unable to load the chat history: \n${error}`);
    }
  };

  const disconnected = () => {
    hasMissed.current = true;
  };

  const connected = () => {
    if (hasMissed.current) load();
  };

  // An answer that comes after the page is gone belongs to nobody.
  useEffect(
    () => () => {
      request.current = null;
      clearTimeout(retry.current.timer);
    },
    [],
  );

  // A moment after the arrival that made it too many, so that the list does not
  // have to scroll to a new row and drop old ones in one step.
  useEffect(() => {
    if (!hasTooMany) return undefined;
    const timer = setTimeout(
      () => setMessages(messages => messages.slice(-MESSAGE_LIMIT)),
      DROP_DELAY,
    );
    return () => clearTimeout(timer);
  }, [hasTooMany]);

  return { add, setVisibility, load, disconnected, connected, heard };
};
