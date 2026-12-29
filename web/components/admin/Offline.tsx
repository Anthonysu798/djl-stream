import { FC, ReactNode, useContext, useState } from 'react';
import Link from 'next/link';
import {
  ArrowRight01Icon,
  CodeIcon,
  Megaphone01Icon,
  Tick02Icon,
  ViewIcon,
  ViewOffSlashIcon,
} from '@hugeicons/core-free-icons';
import { useTranslation } from '../../utils/useTranslation';
import { Localization } from '../../types/localization';
import { ConfigDetails } from '../../types/config-section';
import { ServerStatusContext } from '../../utils/server-status-context';
import { CopyButton } from '../arc/copy-button/copy-button';
import { DotField } from '../ui/DotField/DotField';
import { Icon } from '../ui/Icon/Icon';
import { LogTable } from './LogTable';
import { streamUrl } from './shell/streamUrl';
import { Panel } from './ui/AdminPage';
import { RefusedKeyNote } from './warnings/ServerWarnings';
import styles from './Offline.module.scss';

export type OfflineProps = {
  logs: any[];
  config: ConfigDetails;
};

const { Offline: O, Home } = Localization.Admin;
const DEFAULT_KEY = 'abc123';

const Secret: FC<{ value: string }> = ({ value }) => {
  const { t } = useTranslation();
  const [shown, setShown] = useState(false);
  const label = t(shown ? O.hideKey : O.showKey);
  return (
    <>
      <code className={styles.value}>{shown ? value : '•'.repeat(12)}</code>
      <button
        type="button"
        className={styles.reveal}
        aria-label={label}
        aria-pressed={shown}
        title={label}
        onClick={() => setShown(!shown)}
      >
        <Icon icon={shown ? ViewOffSlashIcon : ViewIcon} size={16} />
      </button>
      <CopyButton iconOnly variant="plain" value={value} label={t(O.copyKey)} />
    </>
  );
};

type CheckProps = { done: boolean; title: string; hint: string; href: string };

const Check: FC<CheckProps> = ({ done, title, hint, href }) => {
  const { t } = useTranslation();
  return (
    <li>
      <Link href={href} className={styles.check} data-done={done || undefined}>
        <span className={styles.box} role="img" aria-label={t(done ? O.done : O.toDo)}>
          {done && <Icon icon={Tick02Icon} size={14} />}
        </span>
        <span className={styles.checkText}>
          <span className={styles.checkTitle}>{title}</span>
          {!done && <span className={styles.checkHint}>{hint}</span>}
        </span>
        <Icon icon={ArrowRight01Icon} size={16} className={styles.arrow} mirrors />
      </Link>
    </li>
  );
};

type ReachProps = { icon: ReactNode; title: string; children: string; action: ReactNode };

const Reach: FC<ReachProps> = ({ icon, title, children, action }) => (
  <li className={styles.reach}>
    <span className={styles.reachIcon}>{icon}</span>
    <div>
      <h3>{title}</h3>
      <p>{children}</p>
      {action}
    </div>
  </li>
);

export const Offline: FC<OfflineProps> = ({ logs = [], config }) => {
  const { t } = useTranslation();
  const { serverConfig } = useContext(ServerStatusContext);
  const {
    rtmpServerPort,
    streamKeyOverridden,
    streamKeys,
    instanceDetails,
    adminPasswordIsDefault,
    adminPasswordIsShort,
    logoIsDefault,
  } = serverConfig;
  const url = streamUrl(rtmpServerPort);
  const key = streamKeys?.[0]?.key;

  const isOnlyShort = adminPasswordIsShort && !adminPasswordIsDefault;

  // Compared with the defaults a new server starts with, in config/defaults.go.
  const checks: CheckProps[] = [
    {
      done:
        !!instanceDetails?.name &&
        !['New DJL Stream server', 'New DJL Stream Server'].includes(instanceDetails.name),
      title: t(O.checkName),
      hint: t(O.checkNameHint),
      href: '/admin/config/general',
    },
    {
      done: !logoIsDefault,
      title: t(O.checkLogo),
      hint: t(O.checkLogoHint),
      href: '/admin/config/general',
    },
    adminPasswordIsDefault !== undefined && {
      done: !adminPasswordIsDefault && !adminPasswordIsShort,
      title: t(isOnlyShort ? O.checkPasswordShort : O.checkPassword),
      hint: t(isOnlyShort ? O.checkPasswordShortHint : O.checkPasswordHint),
      href: '/admin/config/server',
    },
    {
      done: streamKeyOverridden || (streamKeys ?? []).every(item => item.key !== DEFAULT_KEY),
      title: t(O.checkKey),
      hint: t(O.checkKeyHint),
      href: '/admin/config/server',
    },
    {
      done:
        !!instanceDetails?.extraPageContent?.trim() &&
        !/^\s*# Welcome to DJL Stream/.test(instanceDetails.extraPageContent),
      title: t(O.checkContent),
      hint: t(O.checkContentHint),
      href: '/admin/config/general',
    },
  ].filter(Boolean);
  const doneCount = checks.filter(check => check.done).length;

  return (
    <>
      <section className={styles.hero}>
        <DotField />
        <div className={styles.intro}>
          <span className={styles.listening}>
            <span className={styles.pulse} aria-hidden="true" />
            {t(O.listening, { port: rtmpServerPort || 1935 })}
          </span>
          <h1>{t(O.title)}</h1>
          <p>{t(O.intro)}</p>
        </div>

        <div className={styles.connect}>
          <div>
            <dl className={styles.fields}>
              <div className={styles.fieldRow}>
                <dt>{t(O.streamUrl)}</dt>
                <dd className={styles.field}>
                  <code className={styles.value}>{url || t(Home.unknown)}</code>
                  {url && <CopyButton iconOnly variant="plain" value={url} label={t(O.copyUrl)} />}
                </dd>
              </div>
              <div className={styles.fieldRow}>
                <dt>{t(O.streamKey)}</dt>
                <dd className={styles.field}>
                  {streamKeyOverridden && (
                    <span className={styles.plain}>{t(O.keyOverridden)}</span>
                  )}
                  {!streamKeyOverridden && key && <Secret value={key} />}
                  {!streamKeyOverridden && !key && (
                    <span className={styles.plain}>{t(O.noKey)}</span>
                  )}
                </dd>
                {!streamKeyOverridden && (
                  <Link href="/admin/config/server" className={styles.quiet}>
                    {t(O.manageKeys)}
                  </Link>
                )}
              </div>
            </dl>
            <div className={styles.refused}>
              <RefusedKeyNote />
            </div>
          </div>

          <div className={styles.guide}>
            <h2>{t(O.obsTitle)}</h2>
            <ol>
              {[O.obsOpen, O.obsService, O.obsPaste, O.obsStart].map(step => (
                <li key={step}>{t(step)}</li>
              ))}
            </ol>
            <a
              className={styles.quiet}
              href="https://github.com/Anthonysu798/djl-stream/blob/develop/docs/guide.md#going-live"
              target="_blank"
              rel="noopener noreferrer"
            >
              {t(O.otherSoftware)}
            </a>
          </div>
        </div>
      </section>

      <div className={styles.columns}>
        <Panel
          title={t(O.checklist)}
          flush
          actions={
            <span className={styles.progress}>
              <svg viewBox="0 0 20 20" width="18" height="18" aria-hidden="true">
                <circle cx="10" cy="10" r="8" pathLength="1" />
                <circle
                  cx="10"
                  cy="10"
                  r="8"
                  pathLength="1"
                  strokeDasharray={`${doneCount / checks.length} 1`}
                />
              </svg>
              {t(O.checklistProgress, { done: doneCount, total: checks.length })}
            </span>
          }
        >
          <ul className={styles.checks}>
            {checks.map(check => (
              <Check key={check.title} {...check} />
            ))}
          </ul>
          {!config?.chatDisabled && <p className={styles.chatNote}>{t(O.chatNote)}</p>}
        </Panel>

        <Panel title={t(O.reach)}>
          <ul className={styles.reachList}>
            {!config?.federation?.enabled && (
              <Reach
                icon={<Icon icon={Megaphone01Icon} />}
                title={t(O.federationTitle)}
                action={<Link href="/admin/config-federation/">{t(O.federationAction)}</Link>}
              >
                {t(O.federation)}
              </Reach>
            )}
            <Reach
              icon={<Icon icon={CodeIcon} />}
              title={t(O.embedTitle)}
              action={
                <a
                  href="https://github.com/Anthonysu798/djl-stream/blob/develop/docs/guide.md#embedding-a-stream"
                  target="_blank"
                  rel="noopener noreferrer"
                >
                  {t(O.embedAction)}
                </a>
              }
            >
              {t(O.embed)}
            </Reach>
          </ul>
        </Panel>
      </div>

      {logs?.length > 0 && (
        <Panel
          title={t(Home.warnings)}
          flush
          actions={
            <Link href="/admin/logs" className={styles.quiet}>
              {t(Home.allLogs)}
            </Link>
          }
        >
          <LogTable logs={logs} initialPageSize={5} compact />
        </Panel>
      )}
    </>
  );
};
