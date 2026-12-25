import { FC, useContext, useEffect, useState } from 'react';
import { useTranslation } from '../../utils/i18n';
import { API_AUTOPLAY, postConfigUpdateToAPI } from '../../utils/config-constants';
import { STATUS_ERROR, STATUS_PROCESSING, STATUS_SUCCESS } from '../../utils/input-statuses';
import { useSubmitStatus } from '../../utils/useSubmitStatus';
import { ServerStatusContext } from '../../utils/server-status-context';
import { Localization } from '../../types/localization';
import { AutoplaySetting } from '../../utils/autoplay';
import { Translation } from '../ui/Translation/Translation';
import { FormStatusIndicator } from './FormStatusIndicator';
import { Panel } from './ui/AdminPage';
import { ChoiceCards } from './ui/ChoiceCards';

// The three viewer-facing autoplay behaviors. `value` is what's persisted and
// what the player maps to a video.js autoplay option (off -> false,
// always -> 'any', sound-only -> 'play').
const AUTOPLAY_OPTIONS = [
  {
    value: AutoplaySetting.Off,
    labelKey: Localization.Admin.Autoplay.optionOffLabel,
    labelDefault: 'Never',
    descriptionKey: Localization.Admin.Autoplay.optionOffDescription,
    descriptionDefault: 'Viewers will press play to start watching.',
  },
  {
    value: AutoplaySetting.Always,
    labelKey: Localization.Admin.Autoplay.optionAlwaysLabel,
    labelDefault: 'Always',
    descriptionKey: Localization.Admin.Autoplay.optionAlwaysDescription,
    descriptionDefault:
      'The stream always starts on its own the moment someone opens the page. It plays with sound where the browser allows it, and starts muted everywhere else.',
  },
  {
    value: AutoplaySetting.SoundOnly,
    labelKey: Localization.Admin.Autoplay.optionSoundOnlyLabel,
    labelDefault: 'Only if sound is available',
    descriptionKey: Localization.Admin.Autoplay.optionSoundOnlyDescription,
    descriptionDefault:
      "The stream starts on its own, but only when the viewer's browser allows sound to play as well. Otherwise the viewer presses play. It never starts silently. Different browsers handle this differently.",
  },
];

export type AutoplaySelectorProps = {};

export const AutoplaySelector: FC<AutoplaySelectorProps> = () => {
  const { t } = useTranslation();
  const { serverConfig, setFieldInConfigState } = useContext(ServerStatusContext) || {};
  const { autoplay } = serverConfig?.instanceDetails || {};
  const [status, setStatus] = useSubmitStatus();
  const [selected, setSelected] = useState(autoplay);

  useEffect(() => {
    setSelected(autoplay);
  }, [autoplay]);

  const save = async (value: AutoplaySetting) => {
    setSelected(value);
    setStatus(STATUS_PROCESSING);
    await postConfigUpdateToAPI({
      apiPath: API_AUTOPLAY,
      data: { value },
      onSuccess: () => {
        setFieldInConfigState({ fieldName: 'autoplay', value, path: 'instanceDetails' });
        setStatus(STATUS_SUCCESS);
      },
      onError: (message: string) => {
        setSelected(autoplay);
        setStatus(STATUS_ERROR, message);
      },
    });
  };

  return (
    <Panel
      title={
        <Translation translationKey={Localization.Admin.Autoplay.title} defaultText="Autoplay" />
      }
      description={
        <Translation
          translationKey={Localization.Admin.Autoplay.description}
          defaultText="Choose whether the stream starts playing on its own when a viewer opens your page."
        />
      }
      actions={<FormStatusIndicator status={status} />}
    >
      <ChoiceCards
        label={t(Localization.Admin.Autoplay.title)}
        value={selected as AutoplaySetting}
        onChange={save}
        choices={AUTOPLAY_OPTIONS.map(option => ({
          value: option.value,
          label: <Translation translationKey={option.labelKey} defaultText={option.labelDefault} />,
          description: (
            <Translation
              translationKey={option.descriptionKey}
              defaultText={option.descriptionDefault}
            />
          ),
        }))}
      />
    </Panel>
  );
};
