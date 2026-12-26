import { useEffect, useState } from 'react';
import { platformApi } from '../../../services/platform-api';
import { Localization, LocalizationKey } from '../../../types/localization';

const { Errors } = Localization.Platform;

const PAUSE = 350;
const FORM = /^\w{3,25}$/;

const PROBLEMS: Record<string, LocalizationKey> = {
  taken: Errors.username_taken,
  invalid: Errors.username_invalid,
  reserved: Errors.username_reserved,
};

export type UsernameCheck = {
  state: 'unknown' | 'checking' | 'available' | 'refused';
  problem?: LocalizationKey;
};

const UNKNOWN: UsernameCheck = { state: 'unknown' };

// Asks whether a username is free, once somebody pauses typing.
export const useUsernameCheck = (username: string): UsernameCheck => {
  const [check, setCheck] = useState(UNKNOWN);

  useEffect(() => {
    if (!FORM.test(username)) {
      // Too short is not wrong yet, somebody is still typing.
      const isWrong = username.length > 25 || /\W/.test(username);
      setCheck(isWrong ? { state: 'refused', problem: Errors.username_invalid } : UNKNOWN);
      return undefined;
    }
    let isLatest = true;
    setCheck({ state: 'checking' });
    const timer = setTimeout(async () => {
      try {
        const { available, code } = await platformApi.getUsernameAvailability({ username });
        if (!isLatest) return;
        setCheck(
          available
            ? { state: 'available' }
            : { state: 'refused', problem: PROBLEMS[code] ?? Errors.username_taken },
        );
      } catch {
        // The server checks again when the form is sent.
        if (isLatest) setCheck(UNKNOWN);
      }
    }, PAUSE);
    return () => {
      isLatest = false;
      clearTimeout(timer);
    };
  }, [username]);

  return check;
};
