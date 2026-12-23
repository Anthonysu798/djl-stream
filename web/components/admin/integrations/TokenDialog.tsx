import { FC, useEffect, useRef, useState } from 'react';
import { Button, Input, Modal } from 'antd';
import { useTranslation } from '../../../utils/useTranslation';
import { Localization } from '../../../types/localization';
import { CheckRows } from '../data/CheckRows';
import { DialogField } from '../data/DialogField';
import { Pill } from '../data/Pill';
import { SecretValue } from '../data/SecretValue';
import { tokenScopes } from './scopes';
import styles from './integrations.module.scss';

export type TokenDialogProps = {
  open: boolean;
  onClose: () => void;
  // Creates the token and resolves to it. A rejection is shown in the dialog.
  onCreate: (name: string, scopes: string[]) => Promise<string>;
};

const { AccessTokens: A, Data } = Localization.Admin;

// Asks what a token is for, then hands it over.
export const TokenDialog: FC<TokenDialogProps> = ({ open, onClose, onCreate }) => {
  const { t } = useTranslation();
  const [name, setName] = useState('');
  const [scopes, setScopes] = useState<string[]>([]);
  const [tried, setTried] = useState(false);
  const [busy, setBusy] = useState(false);
  const [failure, setFailure] = useState('');
  const [token, setToken] = useState('');

  useEffect(() => {
    if (!open) return;
    setName('');
    setScopes([]);
    setTried(false);
    setFailure('');
    setToken('');
  }, [open]);

  // The form this focus was in is gone. Copying is what comes next.
  const created = useRef<HTMLDivElement>(null);
  useEffect(() => {
    if (token) created.current?.querySelector<HTMLElement>('button:last-of-type')?.focus();
  }, [token]);

  const nameError = tried && !name.trim() ? t(A.nameMissing) : undefined;
  const scopeError = tried && scopes.length === 0 ? t(A.scopesMissing) : undefined;

  const create = async () => {
    if (busy) return;
    setTried(true);
    if (!name.trim() || scopes.length === 0) {
      if (!name.trim()) document.getElementById('token-name')?.focus();
      return;
    }
    setBusy(true);
    setFailure('');
    try {
      setToken(await onCreate(name.trim(), scopes));
    } catch (error) {
      setFailure(error?.message || t(A.createFailed));
    }
    setBusy(false);
  };

  return (
    <Modal
      destroyOnHidden
      width={520}
      open={open}
      onCancel={onClose}
      title={t(token ? A.createdTitle : A.newToken)}
      footer={
        token ? (
          <Button type="primary" onClick={onClose}>
            {t(Data.done)}
          </Button>
        ) : (
          <>
            <Button onClick={onClose}>{t(Data.cancel)}</Button>
            <Button type="primary" loading={busy} onClick={create}>
              {t(A.create)}
            </Button>
          </>
        )
      }
    >
      {token ? (
        <div className={styles.created} ref={created}>
          <p>{t(A.createdHint)}</p>
          <div className={styles.token}>
            <SecretValue defaultVisible value={token} copyLabel={t(A.copyToken, { name })} />
          </div>
        </div>
      ) : (
        <form
          onSubmit={event => {
            event.preventDefault();
            create();
          }}
        >
          <DialogField id="token-name" label={t(A.name)} hint={t(A.nameHint)} error={nameError}>
            <Input
              autoFocus
              id="token-name"
              value={name}
              status={nameError ? 'error' : undefined}
              aria-describedby="token-name-error"
              placeholder={t(A.namePlaceholder)}
              onChange={event => setName(event.target.value)}
            />
          </DialogField>
          <CheckRows
            legend={t(A.allowed)}
            value={scopes}
            onChange={setScopes}
            error={scopeError}
            rows={tokenScopes.map(scope => ({
              value: scope.value,
              label: t(scope.name),
              description: t(scope.description),
              badge: scope.sensitive && <Pill tone="warning">{t(A.fullAccess)}</Pill>,
            }))}
          />
          {failure && (
            <p className={styles.failure} role="alert">
              {failure}
            </p>
          )}
        </form>
      )}
    </Modal>
  );
};
