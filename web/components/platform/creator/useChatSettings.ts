import { useCallback, useEffect, useRef, useState } from 'react';
import { ChatRules, ChatSettings } from '../../../interfaces/platform';
import { platformApi } from '../../../services/platform-api';

type SaveState = 'idle' | 'saving' | 'saved' | 'failed';

export type ChatSettingsState = {
  // Null until the server has answered.
  settings: ChatSettings | null;
  loadError: unknown;
  load: () => void;
  saveState: SaveState;
  // What went wrong with the last change, which was taken back.
  error: unknown;
  changeRules: (part: Partial<ChatRules>) => Promise<void>;
  changeWords: (blockedWords: string[]) => Promise<void>;
};

// The chat settings of a channel. A change shows at once and is saved right
// away. The server takes only the whole document, so changes go one after the
// other, each with everything that was changed before it.
export const useChatSettings = (handle: string): ChatSettingsState => {
  const [settings, setSettings] = useState<ChatSettings | null>(null);
  const [loadError, setLoadError] = useState<unknown>(null);
  const [saveState, setSaveState] = useState<SaveState>('idle');
  const [error, setError] = useState<unknown>(null);

  // What the server has, and what it should have next.
  const saved = useRef<ChatSettings | null>(null);
  const wanted = useRef<ChatSettings | null>(null);
  const isSaving = useRef(false);

  const load = useCallback(() => {
    setLoadError(null);
    platformApi
      .getChannelChatSettings(handle)
      .then(answer => {
        saved.current = answer;
        wanted.current = answer;
        setSettings(answer);
      })
      .catch(setLoadError);
  }, [handle]);

  useEffect(load, [load]);

  const save = async () => {
    if (isSaving.current) return;
    isSaving.current = true;
    setSaveState('saving');
    setError(null);
    try {
      while (wanted.current !== saved.current) {
        const sent = wanted.current;
        // One after the other: a later change must not arrive first.
        // eslint-disable-next-line no-await-in-loop
        const answer = await platformApi.updateChannelChatSettings(handle, sent);
        saved.current = answer;
        if (wanted.current === sent) wanted.current = answer;
      }
      setSaveState('saved');
    } catch (problem) {
      wanted.current = saved.current;
      setError(problem);
      setSaveState('failed');
    }
    setSettings(saved.current);
    isSaving.current = false;
  };

  const change = (next: ChatSettings) => {
    wanted.current = next;
    setSettings(next);
    return save();
  };

  return {
    settings,
    loadError,
    load,
    saveState,
    error,
    changeRules: part => change({ ...wanted.current, rules: { ...wanted.current.rules, ...part } }),
    changeWords: blockedWords => change({ ...wanted.current, blockedWords }),
  };
};
