import { PlatformApiError } from '../../../services/platform-api';
import { Localization } from '../../../types/localization';
import { SIGNED_OUT_EVENT } from '../../../utils/apis';
import { useTranslation } from '../../../utils/useTranslation';
import { useToastStack } from '../../arc/toast-stack/toast-stack';
import { errorKey } from '../../platform/errors';

// Whether a refused request means that the admin has to sign in again. The admin
// asks for the password itself then.
export const noticeSignedOut = (error: unknown): boolean => {
  if (!(error instanceof PlatformApiError) || error.status !== 401) return false;
  window.dispatchEvent(new Event(SIGNED_OUT_EVENT));
  return true;
};

// What a refusal says in detail: which setting is wrong and how, what the mail
// server answered, or why something is not possible right now. Only the server knows, so it is in English, like the
// other messages of the server in the admin.
const DETAILED = [
  'invalid',
  'email_failed',
  'not_live',
  'already_blocked',
  'already_handled',
  'no_owner',
  'unfinished',
];

export const useProblemText = () => {
  const { t } = useTranslation();
  return (error: unknown): string =>
    error instanceof PlatformApiError && error.message && DETAILED.includes(error.code)
      ? error.message
      : t(errorKey(error));
};

export type PlatformRequest = (
  action: () => Promise<unknown>,
  // What to say when it worked.
  done: string,
) => Promise<boolean>;

// Runs something that changes the platform, says how it went, and answers
// whether it worked.
export const usePlatformRequest = (): PlatformRequest => {
  const { t } = useTranslation();
  const { toast } = useToastStack();
  const textOf = useProblemText();

  return async (action, done) => {
    try {
      await action();
      toast({ type: 'success', title: done });
      return true;
    } catch (error) {
      if (!noticeSignedOut(error)) {
        const code = error instanceof PlatformApiError ? error.code : '';
        const title =
          {
            email_failed: errorKey(error),
            // It must not be done again.
            unfinished: Localization.Platform.Safety.Copyright.unfinished,
          }[code] ?? Localization.Admin.Users.actionFailed;
        toast({
          type: 'error',
          title: t(title),
          description: textOf(error),
        });
      }
      return false;
    }
  };
};
