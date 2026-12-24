import { FC, useContext, useState } from 'react';
import { Alert, Button, Input, Popconfirm } from 'antd';
import { fetchData, SERVER_CONFIG_UPDATE_URL } from '../../../../utils/apis';
import { STATUS_ERROR, STATUS_PROCESSING, STATUS_SUCCESS } from '../../../../utils/input-statuses';
import { PRIVATE_PAGE } from '../../../../utils/privateStream';
import { ServerStatusContext } from '../../../../utils/server-status-context';
import { useSubmitStatus } from '../../../../utils/useSubmitStatus';
import { useTranslation } from '../../../../utils/useTranslation';
import { useUnsavedChanges } from '../../../../utils/unsavedChanges';
import { PrivateStreamSettings } from '../../../../types/config-section';
import { Localization } from '../../../../types/localization';
import { CopyButton } from '../../../arc/copy-button/copy-button';
import { FormStatusIndicator } from '../../FormStatusIndicator';
import { ToggleSwitch } from '../../ToggleSwitch';
import { Panel } from '../../ui/AdminPage';
import { Field, FieldFooter } from '../../ui/Field';
import { Reveal } from '../../ui/Reveal';
import styles from './PrivateStream.module.scss';

const API = `${SERVER_CONFIG_UPDATE_URL}/privatestream`;
const GUEST_LINK_API = `${API}/guestlink`;
// The server insists on the same.
const MIN_PASSWORD_LENGTH = 8;

const { PrivateStream: Text } = Localization.Admin;

type Setting = 'enabled' | 'password' | 'showLiveState' | 'guestLink';

// Who may watch: everyone, or people with a password.
export const PrivateStream: FC = () => {
  const { t } = useTranslation();
  const { serverConfig, setFieldInConfigState } = useContext(ServerStatusContext);
  const { privateStream, s3, videoServingEndpoint, socketHostOverride, yp } = serverConfig;
  const { enabled, hasPassword, showLiveState, guestKey } = privateStream;

  // Switched on, and waiting for its first password.
  const [isAsking, setIsAsking] = useState(false);
  const [password, setPassword] = useState('');
  const [status, setStatus] = useSubmitStatus();
  // Which setting the status belongs to.
  const [saved, setSaved] = useState<Setting>();
  const statusOf = (setting: Setting) => (saved === setting ? status : null);

  useUnsavedChanges(password !== '');

  const save = async (setting: Setting, url: string, method: string, value?: object) => {
    setSaved(setting);
    setStatus(STATUS_PROCESSING);
    try {
      const answer = await fetchData<{ privateStream: PrivateStreamSettings }>(url, {
        method,
        data: value && { value },
      });
      setFieldInConfigState({ fieldName: 'privateStream', value: answer.privateStream });
      setStatus(STATUS_SUCCESS);
      return true;
    } catch (error) {
      setStatus(
        STATUS_ERROR,
        t(Localization.Admin.StatusMessages.thereWasAnError, { message: error.message }),
      );
      return false;
    }
  };

  const toggle = (isOn: boolean) => {
    if (isOn && !hasPassword) {
      setIsAsking(true);
      return;
    }
    setIsAsking(false);
    if (enabled !== isOn) save('enabled', API, 'POST', { enabled: isOn });
  };

  const savePassword = async () => {
    if ([...password.trim()].length < MIN_PASSWORD_LENGTH) {
      setSaved('password');
      setStatus(STATUS_ERROR, t(Text.passwordShort));
      return;
    }
    if (await save('password', API, 'POST', { password, ...(isAsking && { enabled: true }) })) {
      setPassword('');
      setIsAsking(false);
    }
  };

  const address = yp.instanceUrl || global.window?.location.origin || '';
  const passwordStatus = statusOf('password');

  return (
    <Panel title={t(Text.title)} description={t(Text.description)}>
      {enabled && s3.enabled && <Alert type="warning" showIcon title={t(Text.storageWarning)} />}
      {enabled && (videoServingEndpoint || socketHostOverride) && (
        <Alert type="warning" showIcon title={t(Text.otherAddressWarning)} />
      )}
      <ToggleSwitch
        fieldName="privateStream"
        label={t(Text.enable)}
        tip={t(Text.enableTip)}
        checked={enabled || isAsking}
        status={statusOf('enabled')}
        onChange={toggle}
      />
      <Reveal open={enabled || isAsking}>
        <Field
          label={t(Text.password)}
          tip={t(hasPassword ? Text.passwordSetTip : Text.passwordTip)}
          htmlFor="private-stream-password"
          footer={
            <FieldFooter open={password !== '' || !!passwordStatus}>
              <FormStatusIndicator status={passwordStatus} />
              {password !== '' && (
                <Button
                  type="primary"
                  size="small"
                  loading={passwordStatus?.type === STATUS_PROCESSING}
                  onClick={savePassword}
                >
                  {t(Localization.Admin.Form.save)}
                </Button>
              )}
            </FieldFooter>
          }
        >
          <Input.Password
            id="private-stream-password"
            // Not the admin's own, which a password manager would offer.
            autoComplete="new-password"
            maxLength={200}
            value={password}
            placeholder={hasPassword ? '\u2022'.repeat(12) : undefined}
            status={passwordStatus?.type === STATUS_ERROR ? 'error' : undefined}
            onChange={event => {
              setPassword(event.target.value);
              if (passwordStatus) setStatus(null);
            }}
            onPressEnter={savePassword}
          />
        </Field>
        <ToggleSwitch
          fieldName="showLiveState"
          label={t(Text.showLive)}
          tip={t(Text.showLiveTip)}
          checked={showLiveState}
          status={statusOf('showLiveState')}
          onChange={value => save('showLiveState', API, 'POST', { showLiveState: value })}
        />
        {enabled && (
          <>
            <Field label={t(Text.guestLink)} tip={t(Text.guestLinkTip)}>
              <div className={styles.link}>
                <FormStatusIndicator status={statusOf('guestLink')} />
                {guestKey ? (
                  <>
                    <CopyButton
                      value={`${address}${PRIVATE_PAGE}#${guestKey}`}
                      label={t(Text.copyLink)}
                      className={styles.copy}
                    />
                    <Popconfirm
                      title={t(Text.linkEnds)}
                      okText={t(Text.replaceLink)}
                      cancelText={t(Localization.Common.cancel)}
                      onConfirm={() => save('guestLink', GUEST_LINK_API, 'POST')}
                    >
                      <Button>{t(Text.replaceLink)}</Button>
                    </Popconfirm>
                    <Popconfirm
                      title={t(Text.linkEnds)}
                      okText={t(Text.removeLink)}
                      cancelText={t(Localization.Common.cancel)}
                      okButtonProps={{ danger: true }}
                      onConfirm={() => save('guestLink', GUEST_LINK_API, 'DELETE')}
                    >
                      <Button danger>{t(Text.removeLink)}</Button>
                    </Popconfirm>
                  </>
                ) : (
                  <Button onClick={() => save('guestLink', GUEST_LINK_API, 'POST')}>
                    {t(Text.createLink)}
                  </Button>
                )}
              </div>
            </Field>
            <Field label={t(Text.players)} tip={t(Text.playersTip)}>
              <div className={styles.link}>
                <CopyButton
                  value={`${address}/hls/stream.m3u8`}
                  label={t(Text.copyAddress)}
                  className={styles.copy}
                />
              </div>
            </Field>
          </>
        )}
      </Reveal>
    </Panel>
  );
};
