import { useRouter } from 'next/router';
import { platformApi, PlatformApiError } from '../../../services/platform-api';
import { useTranslation } from '../../../utils/useTranslation';
import { useToastStack } from '../../arc/toast-stack/toast-stack';
import { errorKey } from '../errors';
import { useSession } from '../session';

// Pages that only somebody with an account can see.
const PERSONAL = /^\/(settings|dashboard|following|level|verify)(\/|$)/;

export const useSignOut = () => {
  const { t } = useTranslation();
  const router = useRouter();
  const { update } = useSession();
  const { toast } = useToastStack();

  return async () => {
    try {
      await platformApi.signOut();
    } catch (error) {
      const isSignedOut = error instanceof PlatformApiError && error.code === 'signed_out';
      if (!isSignedOut) {
        toast({ type: 'error', title: t(errorKey(error)) });
        return;
      }
    }
    // Leaves first, or the page would ask to sign in again.
    if (PERSONAL.test(router.pathname)) await router.push('/');
    update(null);
  };
};
