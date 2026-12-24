import { FC, useContext } from 'react';
import Link from 'next/link';
import { Button } from 'antd';
import { Alert02Icon, AlertCircleIcon, InformationCircleIcon } from '@hugeicons/core-free-icons';
import { useTranslation } from '../../../utils/useTranslation';
import { Localization } from '../../../types/localization';
import { ServerStatusContext } from '../../../utils/server-status-context';
import { Icon } from '../../ui/Icon/Icon';
import { LinkButton } from '../shell/LinkButton';
import { useStreamEnd } from '../shell/useStreamEnd';
import { Panel } from '../ui/AdminPage';
import { describeWarning, WarningText } from './describeWarning';
import styles from './ServerWarnings.module.scss';

const { Warnings: W, EndStream } = Localization.Admin;

const icons = { error: AlertCircleIcon, warning: Alert02Icon, quiet: InformationCircleIcon };

type Warning = WarningText & { code: string };

const useWarnings = (): Warning[] => {
  const { t } = useTranslation();
  const { warnings } = useContext(ServerStatusContext);
  return (warnings ?? []).flatMap(warning => {
    const text = describeWarning(warning, t);
    return text ? [{ ...text, code: warning.code }] : [];
  });
};

const Row: FC<{ warning: Warning }> = ({ warning }) => {
  const { t } = useTranslation();
  const { allowStream } = useStreamEnd();
  const { code, tone, title, advice, fix } = warning;
  return (
    <div className={styles.row} data-tone={tone}>
      <span className={styles.icon}>
        <Icon icon={icons[tone]} size={18} />
      </span>
      <div className={styles.words}>
        <p className={styles.title}>{title}</p>
        <p className={styles.advice}>{advice}</p>
      </div>
      {fix && (
        <LinkButton size="small" href={fix.href}>
          {fix.label}
        </LinkButton>
      )}
      {code === 'streamHeld' && (
        <Button size="small" onClick={allowStream}>
          {t(EndStream.allow)}
        </Button>
      )}
    </div>
  );
};

// A stranger can cause it as well as the streamer, so it only appears where the
// streamer looks for a reason, and never in place of something else.
const isStreamKey = ({ code }: Warning) => code === 'refusedStreamKey';

// What needs attention right now, at the top of every admin page. Shows the most
// pressing problem and says how many more there are.
export const ServerWarningBanner: FC = () => {
  const { t } = useTranslation();
  const [first, ...others] = useWarnings().filter(warning => !isStreamKey(warning));

  return (
    // Always there, so that a screen reader announces what appears in it.
    <div className={styles.banner} role="status">
      {first && (
        <div className={styles.inner}>
          <Row warning={first} />
          {others.length > 0 && (
            <Link href="/admin/stream-health" className={styles.more}>
              {t(W.more, { count: others.length })}
            </Link>
          )}
        </div>
      )}
    </div>
  );
};

// All of it, for the Stream health page.
export const ServerWarningList: FC = () => {
  const { t } = useTranslation();
  const warnings = useWarnings();
  if (warnings.length === 0) return null;

  return (
    <Panel title={warnings.every(isStreamKey) ? undefined : t(W.title)}>
      <ul className={styles.list} role="status">
        {warnings.map(warning => (
          <li key={warning.code}>
            <Row warning={warning} />
          </li>
        ))}
      </ul>
    </Panel>
  );
};

// For the page that explains how to connect, next to the stream key.
export const RefusedKeyNote: FC = () => {
  const warning = useWarnings().find(isStreamKey);
  if (!warning) return null;

  return (
    <div className={styles.note}>
      {/* The link to the stream keys is right above. */}
      <Row warning={{ ...warning, fix: undefined }} />
    </div>
  );
};
