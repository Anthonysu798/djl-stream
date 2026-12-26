import { FC, useCallback, useEffect, useRef, useState } from 'react';
import { ComputerIcon, SmartPhone01Icon, Tablet01Icon } from '@hugeicons/core-free-icons';
import { AccountSession } from '../../../../interfaces/platform';
import { platformApi } from '../../../../services/platform-api';
import { Localization } from '../../../../types/localization';
import { formatTimeAgo } from '../../../../utils/format';
import { useSelectedLanguage } from '../../../../utils/i18n';
import { useTranslation } from '../../../../utils/useTranslation';
import { useToastStack } from '../../../arc/toast-stack/toast-stack';
import { Icon } from '../../../ui/Icon/Icon';
import { Button } from '../../Button/Button';
import { errorKey } from '../../errors';
import { useSession } from '../../session';
import { deviceOf } from '../deviceOf';
import styles from './settings.module.scss';

const { Account } = Localization.Platform;

const ICONS = { computer: ComputerIcon, phone: SmartPhone01Icon, tablet: Tablet01Icon };

const useDeviceName = () => {
  const { t } = useTranslation();
  return (session: AccountSession) => {
    const { browser, system } = deviceOf(session.userAgent);
    if (browser && system) return t(Account.browserOnSystem, { browser, system });
    return browser || system || t(Account.unknownDevice);
  };
};

// The browsers that somebody is signed in with, this one first.
export const SessionList: FC = () => {
  const { t } = useTranslation();
  const { lang } = useSelectedLanguage();
  const { toast } = useToastStack();
  const { refresh } = useSession();
  const nameOf = useDeviceName();
  const [sessions, setSessions] = useState<AccountSession[]>();
  const [error, setError] = useState<unknown>();
  // The id of the one that is being signed out, or "all".
  const [ending, setEnding] = useState('');
  const items = useRef<HTMLUListElement>(null);

  const load = useCallback(async () => {
    setError(undefined);
    try {
      const list = await platformApi.getAccountSessions();
      setSessions([...list].sort((a, b) => Number(b.current) - Number(a.current)));
    } catch (reason) {
      setError(reason);
    }
  }, []);
  useEffect(() => {
    load();
  }, [load]);

  const end = async (id: string) => {
    setEnding(id);
    try {
      await (id === 'all' ? platformApi.endOtherSessions() : platformApi.endAccountSession(id));
      setSessions(list =>
        list.filter(({ current, id: each }) => current || (id !== 'all' && each !== id)),
      );
      toast({ type: 'success', title: t(Account.signedOutThere) });
      // The button is gone together with its row.
      items.current?.focus();
      // The chat has a new token now.
      refresh();
    } catch (reason) {
      toast({ type: 'error', title: t(errorKey(reason)) });
      load();
    }
    setEnding('');
  };

  if (error) {
    return (
      <div className={styles.line} role="alert">
        <span>{t(errorKey(error))}</span>
        <Button size="small" onClick={load}>
          {t(Account.tryAgain)}
        </Button>
      </div>
    );
  }

  const others = sessions?.filter(({ current }) => !current) ?? [];
  return (
    <>
      <ul
        ref={items}
        tabIndex={-1}
        aria-label={t(Account.sessions)}
        className={styles.sessions}
        aria-busy={!sessions}
      >
        {/* This device is always there. */}
        {!sessions && (
          <li className={styles.waitingRow} aria-hidden="true">
            <span />
            <span />
          </li>
        )}
        {sessions?.map(session => {
          const name = nameOf(session);
          return (
            <li key={session.id}>
              <Icon icon={ICONS[deviceOf(session.userAgent).kind]} size={22} />
              <div className={styles.device}>
                <span className={styles.deviceName}>{name}</span>
                <p className={styles.deviceMeta}>
                  <bdi dir="ltr">{session.ipAddress}</bdi>
                  {!session.current && (
                    <span>
                      {t(Account.lastActive, { time: formatTimeAgo(session.lastSeenAt, lang) })}
                    </span>
                  )}
                </p>
              </div>
              {session.current ? (
                <span className={styles.here}>{t(Account.thisDevice)}</span>
              ) : (
                <Button
                  size="small"
                  busy={ending === session.id}
                  aria-label={`${t(Account.signOut)}: ${name}`}
                  onClick={() => end(session.id)}
                >
                  {t(Account.signOut)}
                </Button>
              )}
            </li>
          );
        })}
      </ul>
      {others.length > 1 && (
        <Button
          className={styles.others}
          size="small"
          busy={ending === 'all'}
          onClick={() => end('all')}
        >
          {t(Account.signOutOthers)}
        </Button>
      )}
    </>
  );
};
