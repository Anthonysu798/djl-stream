import { FC, useContext } from 'react';
import {
  Alert02Icon,
  AlertCircleIcon,
  CheckmarkCircle02Icon,
  Clock01Icon,
} from '@hugeicons/core-free-icons';
import { useTranslation } from '../../utils/useTranslation';
import { Localization } from '../../types/localization';
import { ServerStatusContext } from '../../utils/server-status-context';
import { Icon } from '../ui/Icon/Icon';
import { LinkButton } from './shell/LinkButton';
import { readVerdict } from './overview/health';
import styles from './StreamHealthOverview.module.scss';

export type StreamHealthOverviewProps = {
  showTroubleshootButton?: Boolean;
};

const TICKS = 40;
const icons = {
  ok: CheckmarkCircle02Icon,
  warning: Alert02Icon,
  error: AlertCircleIcon,
  quiet: Clock01Icon,
};

// Says whether the show is fine in one line, then why, then what to do.
export const StreamHealthOverview: FC<StreamHealthOverviewProps> = ({
  showTroubleshootButton = true,
}) => {
  const { t } = useTranslation();
  const { health, online, reconnecting, serverConfig, viewerCount } =
    useContext(ServerStatusContext);
  const { tone, title, reason, fix } = readVerdict(
    health,
    online,
    t,
    viewerCount,
    reconnecting ? serverConfig.videoSettings.reconnectWait : 0,
  );
  const { Health } = Localization.Admin;
  const lit = health ? Math.round((health.healthPercentage / 100) * TICKS) : 0;

  return (
    <div className={styles.verdict} data-tone={tone}>
      <div className={styles.statement} role="status">
        <span className={styles.icon}>
          <Icon icon={icons[tone]} size={22} />
        </span>
        <div className={styles.words}>
          <p className={styles.title}>{title}</p>
          <p className={styles.reason}>{reason}</p>
        </div>
      </div>

      {online && health && (
        <div className={styles.score}>
          <div className={styles.scoreHead}>
            <span>{t(Health.playersHealthy)}</span>
            <span className={styles.scoreValue}>{health.healthPercentage}%</span>
          </div>
          <div className={styles.ticks} aria-hidden="true">
            {Array.from({ length: TICKS }, (_, index) => (
              <span key={index} data-lit={index < lit || undefined} />
            ))}
          </div>
          {health.representation > 0 && health.representation < 100 && (
            <p className={styles.note}>
              {t(Health.representation, { percent: health.representation })}
            </p>
          )}
        </div>
      )}

      {online && (fix || showTroubleshootButton) && (
        <div className={styles.actions}>
          {fix && (
            <LinkButton type="primary" href={fix.href}>
              {fix.label}
            </LinkButton>
          )}
          {showTroubleshootButton && (
            <LinkButton href="/admin/stream-health">{t(Health.investigate)}</LinkButton>
          )}
        </div>
      )}
    </div>
  );
};
