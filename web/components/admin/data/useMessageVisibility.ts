import { useTranslation } from '../../../utils/useTranslation';
import { fetchData, UPDATE_CHAT_MESSGAE_VIZ } from '../../../utils/apis';
import { Localization } from '../../../types/localization';
import { useToastStack } from '../../arc/toast-stack/toast-stack';

// Shows or hides messages in the public chat, then offers the way back.
// Resolves to whether it worked.
export const useMessageVisibility = (
  onChanged: (ids: string[], visible: boolean) => void,
): ((ids: string[], visible: boolean) => Promise<boolean>) => {
  const { t } = useTranslation();
  const { toast } = useToastStack();
  const { Messages } = Localization.Admin;

  const change = async (idArray: string[], visible: boolean, canUndo: boolean) => {
    const many = idArray.length > 1;
    try {
      const result = await fetchData(UPDATE_CHAT_MESSGAE_VIZ, {
        auth: true,
        method: 'POST',
        data: { visible, idArray },
      });
      if (!result.success || result.message !== 'changed') throw new Error(result.message);
      onChanged(idArray, visible);

      const one = visible ? Messages.shownOne : Messages.hiddenOne;
      const several = visible ? Messages.shownMany : Messages.hiddenMany;
      toast({
        type: 'success',
        title: t(many ? several : one, { count: idArray.length }),
        action: canUndo
          ? { label: t(Messages.undo), onClick: () => change(idArray, !visible, false) }
          : undefined,
      });
      return true;
    } catch (error) {
      toast({ type: 'error', title: t(Messages.failed), description: error?.message });
      return false;
    }
  };

  return (ids, visible) => change(ids, visible, true);
};
