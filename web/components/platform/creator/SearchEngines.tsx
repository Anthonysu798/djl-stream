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
  const [busy, setBusy] = useState(false);

  const save = async (searchEngines: boolean) => {
    setBusy(true);
    try {
      onSaved(await platformApi.updateCreatorChannel({ ...details, searchEngines }));
      toast({ type: 'success', title: t(Account.saved) });
    } catch (error) {
      toast({ type: 'error', title: t(errorKey(error)) });
    }
    setBusy(false);
  };

  return (
    <Panel>
      <Field
        compact
        label={t(Creator.searchEngines)}
        tip={t(Creator.searchEnginesHint)}
        labelId={id}
      >
        <Switch
          checked={details.searchEngines}
          loading={busy}
          aria-labelledby={id}
          onChange={save}
        />
      </Field>
    </Panel>
  );
};
