import { FC, ReactNode, useContext } from 'react';
import dynamic from 'next/dynamic';
import { Button } from 'antd';
import { useTranslation } from '../../../utils/i18n';
import { ServerStatusContext } from '../../../utils/server-status-context';
import { postConfigUpdateToAPI } from '../../../utils/config-constants';
import { STATUS_ERROR, STATUS_PROCESSING, STATUS_SUCCESS } from '../../../utils/input-statuses';
import { useDraft } from '../../../utils/useDraft';
import { useSubmitStatus } from '../../../utils/useSubmitStatus';
import { useUnsavedChanges } from '../../../utils/unsavedChanges';
import { Localization } from '../../../types/localization';
import { FormStatusIndicator } from '../FormStatusIndicator';
import { FieldFooter } from './Field';
import type { CodeEditorProps } from './CodeEditor';
import styles from './CodeSetting.module.scss';

const CodeEditor = dynamic(() => import('./CodeEditor').then(mod => mod.CodeEditor), {
  ssr: false,
  loading: () => <div className={styles.placeholder} />,
});

export type CodeSettingProps = Pick<CodeEditorProps, 'language' | 'placeholder' | 'height'> & {
  // The accessible name of the editor.
  label: string;
  apiPath: string;
  fieldName: string;
  initialValue: string;
  // Extra controls beside the save button.
  extra?: ReactNode;
};

// A code or Markdown setting on instanceDetails that saves itself.
export const CodeSetting: FC<CodeSettingProps> = ({
  label,
  apiPath,
  fieldName,
  initialValue,
  extra,
  ...editorProps
}) => {
  const { t } = useTranslation();
  const { setFieldInConfigState } = useContext(ServerStatusContext) || {};
  const [content, setContent] = useDraft(initialValue ?? '');
  const [status, setStatus] = useSubmitStatus();
  const hasChanged = content !== (initialValue ?? '');

  useUnsavedChanges(hasChanged);

  const save = async () => {
    setStatus(STATUS_PROCESSING);
    await postConfigUpdateToAPI({
      apiPath,
      data: { value: content },
      onSuccess: () => {
        setFieldInConfigState({ fieldName, value: content, path: 'instanceDetails' });
        setStatus(STATUS_SUCCESS);
      },
      onError: (message: string) => setStatus(STATUS_ERROR, message),
    });
  };

  return (
    <>
      <CodeEditor {...editorProps} aria-label={label} value={content} onChange={setContent} />
      <FieldFooter open={hasChanged || !!status || !!extra}>
        <FormStatusIndicator status={status} />
        {extra}
        {hasChanged && (
          <>
            <Button size="small" type="text" onClick={() => setContent(initialValue ?? '')}>
              {t(Localization.Admin.Form.reset)}
            </Button>
            <Button
              size="small"
              type="primary"
              onClick={save}
              loading={status?.type === STATUS_PROCESSING}
            >
              {t(Localization.Admin.Form.save)}
            </Button>
          </>
        )}
      </FieldFooter>
    </>
  );
};
