import { FC, FormEvent, useState } from 'react';
import { useRouter } from 'next/router';
import { platformApi } from '../../../../services/platform-api';
import { Localization } from '../../../../types/localization';
import { useTranslation } from '../../../../utils/useTranslation';
import { useToastStack } from '../../../arc/toast-stack/toast-stack';
import { Modal } from '../../../ui/Modal/Modal';
import { Button } from '../../Button/Button';
import { Field, TextInput } from '../../Field/Field';
import { useSession } from '../../session';
import { FormProblem } from '../FormProblem';
import { isolate } from '../isolate';
import { PasswordInput } from '../PasswordInput/PasswordInput';
import { useFormErrors } from '../useFormErrors';
import formStyles from '../forms/forms.module.scss';
import styles from './settings.module.scss';

const { Account } = Localization.Platform;

const LOST = [Account.deleteChannel, Account.deleteFollowers, Account.deleteLevel];

export const DeleteDialog: FC<{ onClose: () => void }> = ({ onClose }) => {
  const { t } = useTranslation();
  const router = useRouter();
  const { toast } = useToastStack();
  const { account, update } = useSession();
  const { form, errors, show, fail, clear } = useFormErrors('password');
  const [typed, setTyped] = useState('');
  const [password, setPassword] = useState('');
  const [isBusy, setIsBusy] = useState(false);
  const isSame = typed.trim().toLowerCase() === account.username.toLowerCase();

  const submit = async (event: FormEvent) => {
    event.preventDefault();
    if (isBusy || !isSame) return;
    if (!password) {
      show({ password: t(Account.required) });
      return;
    }
    setIsBusy(true);
    try {
      await platformApi.deleteAccount({ password });
    } catch (error) {
      fail(error);
      setIsBusy(false);
      return;
    }
    // Leaves first, or the page would ask to sign in again.
    await router.push('/');
    update(null);
    toast({ type: 'success', title: t(Account.accountDeleted) });
  };

  return (
    <Modal open title={t(Account.deleteTitle)} handleCancel={onClose} maskClosable={false}>
      <p className={styles.dialogText}>{t(Account.deleteText)}</p>
      <ul className={styles.lost}>
        {LOST.map(key => (
          <li key={key}>{t(key)}</li>
        ))}
      </ul>
      <form ref={form} onSubmit={submit} className={formStyles.form} noValidate>
        <FormProblem>{errors.form}</FormProblem>
        <Field label={t(Account.typeUsername, { username: isolate(account.username) })}>
          {control => (
            <TextInput
              {...control}
              name="confirm"
              autoComplete="off"
              autoCapitalize="none"
              spellCheck={false}
              data-autofocus
              value={typed}
              onChange={event => setTyped(event.target.value)}
            />
          )}
        </Field>
        <PasswordInput
          label={t(Account.password)}
          value={password}
          error={errors.password}
          onChange={value => {
            setPassword(value);
            clear('password', 'form');
          }}
        />
        <div className={styles.dialogButtons}>
          <Button variant="quiet" onClick={onClose}>
            {t(Account.cancel)}
          </Button>
          <Button type="submit" variant="danger" disabled={!isSame} busy={isBusy}>
            {t(Account.deleteAccount)}
          </Button>
        </div>
      </form>
    </Modal>
  );
};
