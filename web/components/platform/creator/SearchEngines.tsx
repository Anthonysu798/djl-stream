import { FC, useId, useState } from 'react';
import { Switch } from 'antd';
import { CreatorChannel } from '../../../interfaces/platform';
import { platformApi } from '../../../services/platform-api';
import { Localization } from '../../../types/localization';
import { useTranslation } from '../../../utils/useTranslation';
import { Panel } from '../../admin/ui/AdminPage';
import { Field } from '../../admin/ui/Field';
import { useToastStack } from '../../arc/toast-stack/toast-stack';
import { errorKey } from '../errors';

const { Account, Creator } = Localization.Platform;

export type SearchEnginesProps = {
  // As they are saved.
  details: CreatorChannel;
  onSaved: (details: CreatorChannel) => void;
};

// Whether search engines may show the channel. It is apart from what the stream is
// about, because that can't be saved without a title.
export const SearchEngines: FC<SearchEnginesProps> = ({ details, onSaved }) => {
  const { t } = useTranslation();
  const { toast } = useToastStack();
  const id = useId();
  // What is being saved. The switch shows it at once and stays usable for the eye and
  // the keyboard: a disabled one would lose the focus.
  const [wanted, setWanted] = useState<boolean>();

  const save = async (searchEngines: boolean) => {
    if (wanted !== undefined) return;
    setWanted(searchEngines);
    try {
      onSaved(await platformApi.updateCreatorChannel({ ...details, searchEngines }));
      toast({ type: 'success', title: t(Account.saved) });
    } catch (error) {
      toast({ type: 'error', title: t(errorKey(error)) });
    }
    setWanted(undefined);
  };

  return (
    <Panel>
      <Field
        compact
        label={t(Creator.searchEngines)}
        tip={t(Creator.searchEnginesHint)}
        labelId={id}
      >
        <Switch checked={wanted ?? details.searchEngines} aria-labelledby={id} onChange={save} />
      </Field>
    </Panel>
  );
};
