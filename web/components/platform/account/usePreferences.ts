import { useCallback } from 'react';
import { PlatformAccount } from '../../../interfaces/platform';
import { platformApi } from '../../../services/platform-api';
import { chooseLanguage, LANGUAGE_STORAGE_KEY, useSelectedLanguage } from '../../../utils/i18n';
import { languageOf } from '../../../i18n/languages';
import { Localization } from '../../../types/localization';
import { useTranslation } from '../../../utils/useTranslation';
import { useToastStack } from '../../arc/toast-stack/toast-stack';
import { UI_THEME_STORAGE_KEY, UiTheme, useUiTheme } from '../../theme/uiTheme';
import { errorKey } from '../errors';
import { useAccountUpdate } from './useAccountUpdate';

const isChosenHere = (key: string) => {
  try {
    return window.localStorage.getItem(key) !== null;
  } catch {
    return false;
  }
};

type Preferences = { language?: string; theme?: UiTheme };

// What the server still has to hear. There are several menus on a page, and all
// of them send through here.
const outbox: { waiting: Preferences | null; isSending: boolean } = {
  waiting: null,
  isSending: false,
};
let languageChoices = 0;

// Language and theme. A choice applies on this device at once, and goes with the
// account of somebody who is signed in.
export const usePreferences = () => {
  const { t } = useTranslation();
  const { lang } = useSelectedLanguage();
  const [theme, setTheme] = useUiTheme();
  const { account, updateAccount } = useAccountUpdate();
  const { toast } = useToastStack();
  const isSignedIn = Boolean(account);

  const keep = useCallback(
    async (preferences: Preferences) => {
      if (!isSignedIn) return;
      outbox.waiting = { ...outbox.waiting, ...preferences };
      if (outbox.isSending) return;
      outbox.isSending = true;
      // One request after the other, so that the latest choice is the last to
      // arrive. What was chosen in between is left out.
      while (outbox.waiting) {
        const next = outbox.waiting;
        outbox.waiting = null;
        try {
          const saved = await platformApi.updatePreferences(next);
          if (!outbox.waiting) updateAccount(saved);
        } catch (error) {
          if (!outbox.waiting) toast({ type: 'error', title: t(errorKey(error)) });
        }
      }
      outbox.isSending = false;
    },
    [isSignedIn, updateAccount, toast, t],
  );

  return {
    lang,
    theme,
    chooseLanguage: async (code: string) => {
      languageChoices += 1;
      const choice = languageChoices;
      const isShown = await chooseLanguage(code);
      // Another one was chosen while this one was loading.
      if (choice !== languageChoices) return;
      if (isShown) keep({ language: code });
      else toast({ type: 'error', title: t(Localization.Platform.Account.languageFailed) });
    },
    chooseTheme: (next: UiTheme) => {
      setTheme(next);
      keep({ theme: next });
    },
    // For a device that somebody signs in on for the first time. A choice made
    // here before stays.
    applyAccount: useCallback(
      ({ language, theme: accountTheme }: PlatformAccount) => {
        if (languageOf(language) && !isChosenHere(LANGUAGE_STORAGE_KEY)) chooseLanguage(language);
        const isTheme = accountTheme === 'dark' || accountTheme === 'light';
        if (isTheme && !isChosenHere(UI_THEME_STORAGE_KEY)) setTheme(accountTheme);
      },
      [setTheme],
    ),
  };
};
