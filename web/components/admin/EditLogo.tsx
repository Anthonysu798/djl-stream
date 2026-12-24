import { useState, useContext, FC } from 'react';
import { useTranslation } from '../../utils/useTranslation';
import { ServerStatusContext } from '../../utils/server-status-context';
import { postConfigUpdateToAPI, TEXTFIELD_PROPS_LOGO } from '../../utils/config-constants';
import { STATUS_ERROR, STATUS_PROCESSING, STATUS_SUCCESS } from '../../utils/input-statuses';
import { useSubmitStatus } from '../../utils/useSubmitStatus';
import { NEXT_PUBLIC_API_HOST } from '../../utils/apis';
import { Localization } from '../../types/localization';
import { ACCEPTED_IMAGE_TYPES, MAX_IMAGE_FILESIZE } from '../../utils/images';
import { ImageUpload } from './ui/ImageUpload';

// eslint-disable-next-line import/prefer-default-export
export const EditLogo: FC = () => {
  const { t } = useTranslation();
  const { setFieldInConfigState } = useContext(ServerStatusContext) || {};
  const [version, setVersion] = useState(0);
  const [status, setStatus] = useSubmitStatus();

  const upload = async (dataUrl: string) => {
    setStatus(STATUS_PROCESSING);
    await postConfigUpdateToAPI({
      apiPath: TEXTFIELD_PROPS_LOGO.apiPath,
      data: { value: dataUrl },
      onSuccess: () => {
        setFieldInConfigState({ fieldName: 'logo', value: dataUrl, path: '' });
        setFieldInConfigState({ fieldName: 'logoIsDefault', value: false });
        setStatus(STATUS_SUCCESS);
        setVersion(Date.now());
      },
      onError: (message: string) =>
        setStatus(STATUS_ERROR, t(Localization.Admin.StatusMessages.thereWasAnError, { message })),
    });
  };

  return (
    <ImageUpload
      name="logo"
      label={t(Localization.Admin.EditLogo.label)}
      tip={t(Localization.Admin.EditLogo.tip)}
      preview={`${NEXT_PUBLIC_API_HOST}logo?random=${version}`}
      previewAlt={t(Localization.Admin.ImageUpload.logoAlt)}
      accept={ACCEPTED_IMAGE_TYPES}
      maxSize={MAX_IMAGE_FILESIZE}
      busy={status?.type === STATUS_PROCESSING}
      status={status}
      onStatus={setStatus}
      onUpload={upload}
    />
  );
};
