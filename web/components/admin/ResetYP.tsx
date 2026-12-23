import { Popconfirm, Button } from 'antd';
import { FC, useContext } from 'react';
import { useTranslation } from '../../utils/useTranslation';
import { AlertMessageContext } from '../../utils/alert-message-context';
import { API_YP_RESET, fetchData } from '../../utils/apis';
import { STATUS_ERROR, STATUS_PROCESSING, STATUS_SUCCESS } from '../../utils/input-statuses';
import { useSubmitStatus } from '../../utils/useSubmitStatus';
import { Localization } from '../../types/localization';
import { FormStatusIndicator } from './FormStatusIndicator';
import { Field } from './ui/Field';

// eslint-disable-next-line import/prefer-default-export
export const ResetYP: FC = () => {
  const { t } = useTranslation();
  const { setMessage } = useContext(AlertMessageContext);
  const [status, setStatus] = useSubmitStatus();
  const busy = status?.type === STATUS_PROCESSING;

  const resetDirectoryRegistration = async () => {
    setStatus(STATUS_PROCESSING);
    try {
      await fetchData(API_YP_RESET, { method: 'POST' });
      setMessage('');
      setStatus(STATUS_SUCCESS);
    } catch (error) {
      setStatus(
        STATUS_ERROR,
        t(Localization.Admin.StatusMessages.thereWasAnError, { message: `${error}` }),
      );
    }
  };

  return (
    <Field
      label={t(Localization.Admin.ResetDirectory.label)}
      tip={t(Localization.Admin.ResetDirectory.tip)}
      compact
    >
      {!busy && <FormStatusIndicator status={status} />}
      <Popconfirm
        title={t(Localization.Admin.ResetDirectory.confirm)}
        onConfirm={resetDirectoryRegistration}
        okText={t(Localization.Admin.ResetDirectory.button)}
        cancelText={t(Localization.Common.cancel)}
      >
        <Button loading={busy}>{t(Localization.Admin.ResetDirectory.button)}</Button>
      </Popconfirm>
    </Field>
  );
};
