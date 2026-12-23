import { Button, Popconfirm } from 'antd';
import { useState, FC } from 'react';
import { useTranslation } from '../../utils/useTranslation';
import { postConfigUpdateToAPI, TEXTFIELD_PROPS_FAVICON } from '../../utils/config-constants';
import { STATUS_ERROR, STATUS_PROCESSING, STATUS_SUCCESS } from '../../utils/input-statuses';
import { useSubmitStatus } from '../../utils/useSubmitStatus';
import { fetchData, NEXT_PUBLIC_API_HOST, SERVER_CONFIG_UPDATE_URL } from '../../utils/apis';
import { Localization } from '../../types/localization';
import { ACCEPTED_FAVICON_TYPES, MAX_FAVICON_FILESIZE } from '../../utils/images';
import { ImageUpload } from './ui/ImageUpload';

export const EditFavicon: FC = () => {
  const { t } = useTranslation();
  const [version, setVersion] = useState(0);
  const [status, setStatus] = useSubmitStatus();
  const { apiPath } = TEXTFIELD_PROPS_FAVICON;
  const busy = status?.type === STATUS_PROCESSING;

  const fail = (message: string) =>
    setStatus(STATUS_ERROR, t(Localization.Admin.StatusMessages.thereWasAnError, { message }));

  const succeed = () => {
    setStatus(STATUS_SUCCESS);
    setVersion(Date.now());
  };

  const upload = async (dataUrl: string) => {
    setStatus(STATUS_PROCESSING);
    await postConfigUpdateToAPI({
      apiPath,
      data: { value: dataUrl },
      onSuccess: succeed,
      onError: fail,
    });
  };

  const reset = async () => {
    setStatus(STATUS_PROCESSING);
    try {
      const result = await fetchData(`${SERVER_CONFIG_UPDATE_URL}${apiPath}`, {
        method: 'DELETE',
      });
      if (result.success) {
        succeed();
      } else {
        fail(result.message);
      }
    } catch (error) {
      fail(error.message);
    }
  };

  return (
    <ImageUpload
      name="favicon"
      label={t(Localization.Admin.EditFavicon.label)}
      tip={t(Localization.Admin.EditFavicon.tip)}
      preview={`${NEXT_PUBLIC_API_HOST}favicon.ico?random=${version}`}
      previewAlt={t(Localization.Admin.ImageUpload.faviconAlt)}
      pixelated
      accept={ACCEPTED_FAVICON_TYPES}
      maxSize={MAX_FAVICON_FILESIZE}
      busy={busy}
      status={status}
      onStatus={setStatus}
      onUpload={upload}
      actions={
        <Popconfirm
          title={t(Localization.Admin.EditFavicon.resetConfirmTitle)}
          onConfirm={reset}
          okText={t(Localization.Admin.EditFavicon.resetConfirmOk)}
          cancelText={t(Localization.Admin.EditFavicon.resetConfirmCancel)}
          disabled={busy}
          placement="topRight"
        >
          <Button size="small" disabled={busy}>
            {t(Localization.Admin.EditFavicon.resetButton)}
          </Button>
        </Popconfirm>
      }
    />
  );
};
