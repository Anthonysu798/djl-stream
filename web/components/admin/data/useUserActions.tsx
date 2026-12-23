import { useTranslation } from '../../../utils/useTranslation';
import {
  DELETE_USER,
  fetchData,
  USER_ENABLED_TOGGLE,
  USER_SET_MODERATOR,
} from '../../../utils/apis';
import { User } from '../../../types/chat';
import { Localization } from '../../../types/localization';
import { useToastStack } from '../../arc/toast-stack/toast-stack';
import { confirmAction } from './confirmAction';

const { Users, Data } = Localization.Admin;

export type UserActions = {
  toggleBan: () => void;
  toggleModerator: () => void;
  remove: () => void;
};

// Everything an admin can do to one person. Each action asks first, reports
// what happened, and calls onChanged so the caller can refresh its data.
export const useUserActions = (user: User, onChanged?: () => void): UserActions => {
  const { t } = useTranslation();
  const { toast } = useToastStack();
  const { id: userId, displayName: name } = user;
  const isBanned = !!user.disabledAt;
  const isModerator = !!user.scopes?.includes('MODERATOR');
  const cancelText = t(Data.cancel);

  const run = async (url: string, data: Record<string, unknown>, done: string) => {
    try {
      const result = await fetchData(url, { data, method: 'POST', auth: true });
      if (!result?.success) throw new Error(result?.message);
      toast({ type: 'success', title: done });
      onChanged?.();
      return true;
    } catch (error) {
      toast({ type: 'error', title: t(Users.actionFailed), description: error?.message });
      return false;
    }
  };

  return {
    toggleBan: () =>
      confirmAction({
        title: t(isBanned ? Users.unbanTitle : Users.banTitle, { name }),
        content: t(isBanned ? Users.unbanBody : Users.banBody),
        okText: t(isBanned ? Users.unban : Users.ban),
        cancelText,
        danger: !isBanned,
        onOk: () =>
          run(
            USER_ENABLED_TOGGLE,
            { userId, enabled: isBanned },
            t(isBanned ? Users.unbanDone : Users.banDone, { name }),
          ),
      }),
    toggleModerator: () =>
      confirmAction({
        title: t(isModerator ? Users.demoteTitle : Users.promoteTitle, { name }),
        content: t(isModerator ? Users.demoteBody : Users.promoteBody),
        okText: t(isModerator ? Users.demote : Users.promote),
        cancelText,
        onOk: () =>
          run(
            USER_SET_MODERATOR,
            { userId, isModerator: !isModerator },
            t(isModerator ? Users.demoteDone : Users.promoteDone, { name }),
          ),
      }),
    remove: () =>
      confirmAction({
        title: t(Users.deleteTitle, { name }),
        content: t(Users.deleteBody),
        okText: t(Users.delete),
        cancelText,
        danger: true,
        onOk: () => run(DELETE_USER, { userId }, t(Users.deleteDone, { name })),
      }),
  };
};
