import { FC, useContext, useState } from 'react';
import { Alert, Button, Form, Input, Modal, Popconfirm, Tooltip } from 'antd';
import { useTranslation } from '../../../../utils/i18n';
import {
  Delete02Icon,
  Key01Icon,
  PlusSignIcon,
  ViewIcon,
  ViewOffIcon,
} from '@hugeicons/core-free-icons';
import { ServerStatusContext } from '../../../../utils/server-status-context';
import { fetchData, UPDATE_STREAM_KEYS } from '../../../../utils/apis';
import { STREAM_KEY_COMPLEXITY_RULES, REGEX_STREAM_KEY } from '../../../../utils/config-constants';
import { Localization } from '../../../../types/localization';
import { CopyButton } from '../../../arc/copy-button/copy-button';
import { Icon } from '../../../ui/Icon/Icon';
import { Translation } from '../../../ui/Translation/Translation';
import { EmptyState, Panel } from '../../ui/AdminPage';
import styles from './StreamKeys.module.scss';

const { StreamKeys: Text } = Localization.Admin;

type StreamKey = { key: string; comment: string };

export const generateRndKey = () => {
  let defaultKey = '';
  let isValidStreamKey = false;
  const s = 'abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789';

  while (!isValidStreamKey) {
    const temp = Array.apply(20, Array(30))
      .map(() => s.charAt(Math.floor(Math.random() * s.length)))
      .join('');
    if (REGEX_STREAM_KEY.test(temp)) {
      isValidStreamKey = true;
      defaultKey = temp;
    }
  }
  return defaultKey;
};

type AddKeyDialogProps = {
  keys: StreamKey[];
  onAdd: (key: StreamKey) => Promise<boolean>;
  onClose: () => void;
};

const AddKeyDialog: FC<AddKeyDialogProps> = ({ keys, onAdd, onClose }) => {
  const { t } = useTranslation();
  const [form] = Form.useForm<StreamKey>();
  const [isSaving, setIsSaving] = useState(false);
  const [initialKey] = useState(generateRndKey);

  const submit = async (value: StreamKey) => {
    setIsSaving(true);
    const saved = await onAdd({ key: value.key, comment: value.comment?.trim() ?? '' });
    setIsSaving(false);
    if (saved) onClose();
  };

  return (
    <Modal
      open
      width={480}
      title={t(Text.addTitle)}
      okText={t(Text.add)}
      cancelText={t(Localization.Common.cancel)}
      confirmLoading={isSaving}
      onOk={form.submit}
      onCancel={onClose}
    >
      <Form
        form={form}
        layout="vertical"
        autoComplete="off"
        requiredMark={false}
        initialValues={{ key: initialKey, comment: '' }}
        onFinish={submit}
      >
        <Form.Item label={t(Text.comment)} name="comment" extra={t(Text.commentTip)}>
          <Input autoFocus placeholder={t(Text.commentPlaceholder)} />
        </Form.Item>
        <Form.Item
          label={t(Text.key)}
          name="key"
          extra={t(Text.keyTip)}
          rules={[
            ...STREAM_KEY_COMPLEXITY_RULES,
            {
              validator: (_, value) =>
                keys.some(({ key }) => key === value)
                  ? Promise.reject(new Error(t(Text.duplicate)))
                  : Promise.resolve(),
            },
          ]}
        >
          <Input className={styles.keyInput} spellCheck={false} />
        </Form.Item>
        <Button
          size="small"
          onClick={() => {
            form.setFieldValue('key', generateRndKey());
            form.validateFields(['key']);
          }}
        >
          {t(Text.generate)}
        </Button>
      </Form>
    </Modal>
  );
};

const StreamKeyRow: FC<{ streamKey: StreamKey; isLast: boolean; onDelete: () => void }> = ({
  streamKey: { key, comment },
  isLast,
  onDelete,
}) => {
  const { t } = useTranslation();
  const [isShown, setIsShown] = useState(false);
  const name = comment || t(Text.unnamed);

  return (
    <li className={styles.item}>
      <span className={styles.icon}>
        <Icon icon={Key01Icon} size={18} />
      </span>
      <span className={styles.text}>
        <strong>{name}</strong>
        <code>{isShown ? key : '\u2022'.repeat(16)}</code>
      </span>
      <span className={styles.actions}>
        <Tooltip title={t(isShown ? Text.hide : Text.show)}>
          <Button
            type="text"
            aria-label={`${t(isShown ? Text.hide : Text.show)}: ${name}`}
            aria-pressed={isShown}
            icon={<Icon icon={isShown ? ViewOffIcon : ViewIcon} size={18} />}
            onClick={() => setIsShown(!isShown)}
          />
        </Tooltip>
        <CopyButton value={key} label={t(Text.copy)} iconOnly variant="plain" />
        {/* No tooltip unless disabled: it would cover the confirmation's buttons. */}
        <Popconfirm
          title={t(Text.deleteConfirm)}
          okText={t(Text.delete)}
          cancelText={t(Localization.Common.cancel)}
          okButtonProps={{ danger: true }}
          onConfirm={onDelete}
          disabled={isLast}
          placement="topRight"
        >
          <Tooltip title={isLast && t(Text.lastKey)}>
            <Button
              type="text"
              danger
              disabled={isLast}
              aria-label={`${t(Text.delete)}: ${name}`}
              icon={<Icon icon={Delete02Icon} size={18} />}
            />
          </Tooltip>
        </Popconfirm>
      </span>
    </li>
  );
};

const StreamKeys = () => {
  const { t } = useTranslation();
  const { serverConfig, setFieldInConfigState } = useContext(ServerStatusContext) || {};
  const streamKeys = serverConfig.streamKeys as StreamKey[];
  const [isAdding, setIsAdding] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const saveKeys = async (keys: StreamKey[]) => {
    setError(null);
    try {
      await fetchData(UPDATE_STREAM_KEYS, { method: 'POST', auth: true, data: { value: keys } });
      setFieldInConfigState({ fieldName: 'streamKeys', value: keys });
      return true;
    } catch (e) {
      setError(e.message);
      return false;
    }
  };

  const addButton = (
    <Button icon={<Icon icon={PlusSignIcon} size={16} />} onClick={() => setIsAdding(true)}>
      {t(Text.add)}
    </Button>
  );

  return (
    <Panel
      title={t(Text.title)}
      description={
        <Translation
          translationKey={Text.description}
          defaultText="Your broadcasting software uses a key to connect."
        />
      }
      actions={streamKeys.length > 0 && addButton}
    >
      {error && (
        <Alert
          type="error"
          showIcon
          title={t(Localization.Admin.StatusMessages.failed)}
          description={error}
        />
      )}
      {streamKeys.length === 0 ? (
        <EmptyState
          icon={<Icon icon={Key01Icon} size={22} />}
          title={t(Text.emptyTitle)}
          action={addButton}
        >
          {t(Text.emptyText)}
        </EmptyState>
      ) : (
        <ul className={styles.list}>
          {streamKeys.map(streamKey => (
            <StreamKeyRow
              key={streamKey.key}
              streamKey={streamKey}
              isLast={streamKeys.length === 1}
              onDelete={() => saveKeys(streamKeys.filter(other => other !== streamKey))}
            />
          ))}
        </ul>
      )}
      {isAdding && (
        <AddKeyDialog
          keys={streamKeys}
          onAdd={newKey => saveKeys([...streamKeys, newKey])}
          onClose={() => setIsAdding(false)}
        />
      )}
    </Panel>
  );
};
export default StreamKeys;
