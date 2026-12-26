import { FC, ReactNode, useEffect, useRef, useState } from 'react';
import {
  Copy01Icon,
  RefreshIcon,
  Tick02Icon,
  ViewIcon,
  ViewOffSlashIcon,
} from '@hugeicons/core-free-icons';
import { StreamKeyDetails } from '../../../interfaces/platform';
import { PlatformApiError, platformApi } from '../../../services/platform-api';
import { Localization } from '../../../types/localization';
import { useTranslation } from '../../../utils/useTranslation';
import { useToastStack } from '../../arc/toast-stack/toast-stack';
import { withNext } from '../account/nextPath';
import { Button } from '../Button/Button';
import { errorKey } from '../errors';
import { ConfirmDialog } from './ConfirmDialog';
import { copyWhenThere } from './copyWhenThere';
import { Notice } from './Notice';
import styles from './ConnectionFields.module.scss';

const { Creator, Errors } = Localization.Platform;
const { StreamKeys } = Localization.Admin;

// Always as long, so that it says nothing about the key.
const MASK = '•'.repeat(24);
const COPIED_FOR = 1800;

type Name = 'serverUrl' | 'streamKey';

const Value: FC<{ label: string; children: ReactNode; actions: ReactNode }> = ({
  label,
  children,
  actions,
}) => (
  <div className={styles.field} role="group" aria-label={label}>
    <span className={styles.label} aria-hidden="true">
      {label}
    </span>
    <div className={styles.box}>
      <span className={styles.value}>{children}</span>
      {actions}
    </div>
  </div>
);

export type ConnectionFieldsProps = {
  // Missing until the server has said it.
  serverUrl?: string;
  // Offers to replace the key, on the page that is about nothing else.
  canReset?: boolean;
};

// Server address and stream key for the broadcasting software. The key is fetched
// when it is shown or copied and not before, and a copied key never enters the
// page.
export const ConnectionFields: FC<ConnectionFieldsProps> = ({ serverUrl, canReset = false }) => {
  const { t } = useTranslation();
  const { toast } = useToastStack();
  const [streamKey, setStreamKey] = useState('');
  const [copied, setCopied] = useState<Name | null>(null);
  // What the key is being fetched for.
  const [fetching, setFetching] = useState<'show' | 'copy' | null>(null);
  const [needsCode, setNeedsCode] = useState(false);
  const [isAsking, setIsAsking] = useState(false);
  const timer = useRef<ReturnType<typeof setTimeout>>(undefined);
  useEffect(() => () => clearTimeout(timer.current), []);

  const take = async (request: Promise<StreamKeyDetails>) => {
    const details = await request;
    setNeedsCode(false);
    return details.streamKey;
  };

  const fetchKey = async (reason: 'show' | 'copy') => {
    setFetching(reason);
    try {
      return await take(platformApi.getCreatorStreamKey());
    } finally {
      setFetching(null);
    }
  };

  const explain = (error: unknown) => {
    if (error instanceof PlatformApiError && error.code === 'email_unverified') {
      setNeedsCode(true);
      return;
    }
    toast({
      type: 'error',
      title: t(
        error instanceof PlatformApiError ? errorKey(error) : Localization.Common.copyFailed,
      ),
    });
  };

  const show = async () => {
    try {
      setStreamKey(await fetchKey('show'));
    } catch (error) {
      explain(error);
    }
  };

  const copy = async (name: Name) => {
    try {
      const known = name === 'serverUrl' ? serverUrl : streamKey;
      await copyWhenThere(known ? Promise.resolve(known) : fetchKey('copy'));
      setCopied(name);
      clearTimeout(timer.current);
      timer.current = setTimeout(() => setCopied(null), COPIED_FOR);
    } catch (error) {
      explain(error);
    }
  };

  const reset = async () => {
    try {
      const newKey = await take(platformApi.resetCreatorStreamKey());
      // Stays hidden unless the old one was in view.
      if (streamKey) setStreamKey(newKey);
      toast({
        type: 'success',
        title: t(Creator.resetDone),
        description: t(Creator.resetDoneHint),
      });
      return true;
    } catch (error) {
      explain(error);
      return false;
    }
  };

  const copyButton = (name: Name, label: string, disabled = false) => (
    <Button
      size="small"
      className={styles.copy}
      icon={copied === name ? Tick02Icon : Copy01Icon}
      aria-label={label}
      disabled={disabled}
      busy={name === 'streamKey' && fetching === 'copy'}
      onClick={() => copy(name)}
    >
      {/* One over the other, so that the width stays. */}
      <span data-hidden={copied === name || undefined}>{label}</span>
      <span data-hidden={copied !== name || undefined}>{t(Localization.Common.copied)}</span>
    </Button>
  );

  return (
    <div className={styles.fields}>
      {needsCode && (
        <Notice
          title={t(Errors.email_unverified)}
          action={
            <Button href={withNext('/verify', '/dashboard')} size="small">
              {t(Creator.enterCode)}
            </Button>
          }
        >
          {t(Creator.unverifiedHint)}
        </Notice>
      )}
      <Value
        label={t(Creator.serverAddress)}
        actions={copyButton('serverUrl', t(Creator.copyAddress), !serverUrl)}
      >
        {serverUrl && <code dir="ltr">{serverUrl}</code>}
      </Value>
      <Value
        label={t(Creator.streamKey)}
        actions={
          <>
            <Button
              size="small"
              variant="quiet"
              icon={streamKey ? ViewOffSlashIcon : ViewIcon}
              aria-label={t(streamKey ? StreamKeys.hide : StreamKeys.show)}
              title={t(streamKey ? StreamKeys.hide : StreamKeys.show)}
              busy={fetching === 'show'}
              onClick={streamKey ? () => setStreamKey('') : show}
            />
            {copyButton('streamKey', t(Creator.copyKey))}
          </>
        }
      >
        {streamKey ? (
          <code dir="ltr" translate="no">
            {streamKey}
          </code>
        ) : (
          <>
            <code aria-hidden="true">{MASK}</code>
            <span className="visually-hidden">{t(Creator.keyHidden)}</span>
          </>
        )}
      </Value>
      <div className={styles.foot}>
        <p>{t(Creator.keyWarning)}</p>
        {canReset && (
          <Button size="small" icon={RefreshIcon} onClick={() => setIsAsking(true)}>
            {t(Creator.resetKey)}
          </Button>
        )}
      </div>
      <span className="visually-hidden" role="status">
        {copied &&
          `${t(copied === 'serverUrl' ? Creator.serverAddress : Creator.streamKey)}: ${t(Localization.Common.copied)}`}
      </span>
      <ConfirmDialog
        open={isAsking}
        title={t(Creator.resetTitle)}
        confirmLabel={t(Creator.resetKey)}
        onClose={() => setIsAsking(false)}
        onConfirm={reset}
      >
        {t(Creator.resetBody)}
      </ConfirmDialog>
    </div>
  );
};
