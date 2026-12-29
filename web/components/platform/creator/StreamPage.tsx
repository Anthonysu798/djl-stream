import { FC, ReactNode, useEffect, useState } from 'react';
import cn from 'classnames';
import { Alert02Icon, StopCircleIcon, Tick02Icon } from '@hugeicons/core-free-icons';
import { CreatorChannel, CreatorStatus } from '../../../interfaces/platform';
import { PlatformApiError, platformApi } from '../../../services/platform-api';
import { Localization, LocalizationKey } from '../../../types/localization';
import { useTranslation } from '../../../utils/useTranslation';
import { PageHeader, Panel } from '../../admin/ui/AdminPage';
import { useToastStack } from '../../arc/toast-stack/toast-stack';
import { DotField } from '../../ui/DotField/DotField';
import { Icon } from '../../ui/Icon/Icon';
import { Loader } from '../../ui/Loader/Loader';
import { withNext } from '../account/nextPath';
import { Button } from '../Button/Button';
import { LoadFailed } from '../discover/Notice/Notice';
import { errorKey } from '../errors';
import { usePlatformInfo, useSession } from '../session';
import { useNumbers } from '../useNumbers';
import { ConfirmDialog } from './ConfirmDialog';
import { ConnectionFields } from './ConnectionFields';
import { LatestFollowers } from './LatestFollowers';
import { LivePreview } from './LivePreview';
import { Notice } from './Notice';
import { OnAirClock } from './OnAirClock';
import { OwnChat } from './OwnChat';
import { SearchEngines } from './SearchEngines';
import { SetupAdvice } from './SetupAdvice';
import { StreamDetails, StreamDetailsProps } from './StreamDetails';
import { useCreatorStatus } from './useCreatorStatus';
import { useOwnPage } from './useOwnPage';
import { VideoHealth } from './VideoHealth';
import styles from './StreamPage.module.scss';

const { Creator, Errors, Shell } = Localization.Platform;
const { EndStream } = Localization.Admin;

type Refusal = NonNullable<CreatorStatus['refused']>;
type Explanation = {
  title: LocalizationKey;
  hint: LocalizationKey;
  action?: { href: string; label: LocalizationKey };
};

const REFUSALS: Record<Refusal, Explanation> = {
  server_full: { title: Creator.fullTitle, hint: Creator.fullHint },
  suspended: {
    title: Creator.suspendedTitle,
    hint: Creator.suspendedHint,
    action: { href: '/help', label: Shell.help },
  },
  blocked: {
    title: Errors.blocked,
    hint: Creator.suspendedHint,
    action: { href: '/help', label: Shell.help },
  },
  email_unverified: {
    title: Errors.email_unverified,
    hint: Creator.unverifiedHint,
    action: { href: withNext('/verify', '/dashboard'), label: Creator.enterCode },
  },
  no_video: { title: Creator.noVideoTitle, hint: Creator.noVideoHint },
  already_live: {
    title: Creator.twiceTitle,
    hint: Creator.twiceHint,
    action: { href: '/dashboard/setup', label: Creator.setup },
  },
};

const RefusalNotice: FC<{ reason: Refusal }> = ({ reason }) => {
  const { t } = useTranslation();
  const { title, hint, action } = REFUSALS[reason];
  return (
    <Notice
      title={t(title)}
      action={
        action && (
          <Button href={action.href} size="small">
            {t(action.label)}
          </Button>
        )
      }
    >
      {t(hint)}
    </Notice>
  );
};

const Step: FC<{ number: number; title: string; isDone?: boolean; children?: ReactNode }> = ({
  number,
  title,
  isDone = false,
  children,
}) => (
  <li className={styles.step} data-done={isDone || undefined}>
    <span className={styles.number} aria-hidden="true">
      {isDone ? <Icon icon={Tick02Icon} size={16} /> : number}
    </span>
    <h2>{title}</h2>
    {children && <div className={styles.stepBody}>{children}</div>}
  </li>
);

type OfflineProps = {
  serverUrl: string;
  about: StreamDetailsProps;
  // False while the server would refuse the stream for sure.
  isWaiting: boolean;
};

const Offline: FC<OfflineProps> = ({ serverUrl, about, isWaiting }) => {
  const { t } = useTranslation();
  return (
    <div className={styles.offline}>
      <Panel>
        <ol className={styles.steps}>
          <Step number={1} title={t(Creator.describeTitle)} isDone={!!about.details.title}>
            <StreamDetails {...about} />
          </Step>
          <Step number={2} title={t(Creator.connectTitle)}>
            <p className={styles.hint}>{t(Creator.connectHint)}</p>
            <ConnectionFields serverUrl={serverUrl} />
          </Step>
          <Step number={3} title={t(Creator.waitTitle)}>
            {isWaiting && (
              <>
                <div className={styles.waiting}>
                  <DotField origin="center" />
                  <Loader size={20}>{t(Creator.waitHint)}</Loader>
                </div>
                <p className={styles.hint}>{t(Creator.waitHelp)}</p>
              </>
            )}
          </Step>
        </ol>
      </Panel>
      <Panel title={t(Creator.adviceTitle)} className={styles.advice}>
        <SetupAdvice />
      </Panel>
    </div>
  );
};

type LiveProps = { status: CreatorStatus; username: string; about: StreamDetailsProps };

// What a glance is for comes first: how many are watching, for how long, and
// whether the video is fine.
const Live: FC<LiveProps> = ({ status, username, about }) => {
  const { t } = useTranslation();
  const numbers = useNumbers();
  const page = useOwnPage(username, status.startedAt);
  return (
    <div className={styles.live}>
      <Panel className={styles.onAir}>
        <dl className={styles.numbers}>
          <div>
            <dt>{t(Creator.watchingNow)}</dt>
            <dd>{numbers.exact(status.viewers)}</dd>
          </div>
          <div>
            <dt>{t(Creator.peak)}</dt>
            <dd>{numbers.exact(status.peakViewers)}</dd>
          </div>
          <div>
            <dt>{t(Creator.onAir)}</dt>
            <dd>{status.startedAt && <OnAirClock since={status.startedAt} />}</dd>
          </div>
        </dl>
        <section className={styles.health} aria-label={t(Creator.health)}>
          {status.reconnecting ? (
            // The server still has the numbers from before while nothing arrives.
            <p className={styles.lost}>
              <Icon icon={Alert02Icon} size={18} />
              {t(Creator.reconnectingHint)}
            </p>
          ) : (
            <VideoHealth video={status.video} />
          )}
        </section>
        <LivePreview page={page} reconnecting={status.reconnecting} />
      </Panel>
      <OwnChat channel={page?.channel} />
      <div className={styles.rest}>
        <Panel title={t(Creator.streamInfo)}>
          <StreamDetails {...about} />
        </Panel>
        <LatestFollowers followerCount={status.followerCount} />
      </div>
    </div>
  );
};

// Offline, a notice says more than how easy it is to go live.
const headline = ({ isLive, reconnecting }: CreatorStatus, hasNotice: boolean) => {
  if (!isLive) return { title: Creator.offlineTitle, hint: !hasNotice && Creator.offlineHint };
  return { title: reconnecting ? Creator.reconnectingTitle : Creator.liveTitle };
};

// The first page of the dashboard: how to go live, and once that worked, how it
// is going.
export const StreamPage: FC = () => {
  const { t } = useTranslation();
  const { toast } = useToastStack();
  const { account } = useSession();
  const info = usePlatformInfo();
  const { status, error, refresh } = useCreatorStatus();
  const [details, setDetails] = useState<CreatorChannel | null>(null);
  const [draft, setDraft] = useState<CreatorChannel | null>(null);
  const [detailsError, setDetailsError] = useState<unknown>(null);
  const [isAsking, setIsAsking] = useState(false);
  // Ended with the button here. The software does not know, and what it sends is
  // ignored until it is stopped and started again.
  const [hasEnded, setHasEnded] = useState(false);

  const loadDetails = () => {
    setDetailsError(null);
    platformApi
      .getCreatorChannel()
      .then(answer => {
        setDetails(answer);
        // There is nothing to sum up yet.
        if (!answer.title) setDraft(answer);
      })
      .catch(setDetailsError);
  };
  useEffect(loadDetails, []);

  // Neither the question nor what came of it is about the next stream.
  const isLive = !!status?.isLive;
  useEffect(() => {
    if (isLive) setHasEnded(false);
    else setIsAsking(false);
  }, [isLive]);

  const end = async () => {
    try {
      await platformApi.endCreatorStream();
      setHasEnded(true);
    } catch (problem) {
      // It ended by itself in the meantime, which is what was wanted.
      if (!(problem instanceof PlatformApiError && problem.code === 'not_live')) {
        toast({
          type: 'error',
          title: t(EndStream.failed),
          description: t(errorKey(problem)),
        });
        return false;
      }
    }
    await refresh();
    return true;
  };

  if (detailsError || (error && !status)) {
    return (
      <LoadFailed
        error={detailsError ?? error}
        retry={() => {
          refresh();
          loadDetails();
        }}
      />
    );
  }
  if (!status || !details) {
    return (
      <div className={styles.loading}>
        <Loader />
      </div>
    );
  }

  // An address can also be changed during a stream, which then goes on.
  const isUnverified = !isLive && info?.emailEnabled && !account.emailVerified;
  const refused = status.refused ?? (isUnverified ? 'email_unverified' : undefined);
  const { title, hint } = headline(status, !!refused || hasEnded);
  const about = { details, draft, onDraft: setDraft, onSaved: setDetails };

  return (
    <>
      <div role="status" className={styles.head}>
        <PageHeader
          title={
            <span
              className={cn(styles.state, isLive && styles.isLive)}
              data-lost={status.reconnecting}
            >
              {t(title)}
            </span>
          }
          description={hint && t(hint)}
          actions={
            isLive && (
              <Button variant="danger" icon={StopCircleIcon} onClick={() => setIsAsking(true)}>
                {t(EndStream.action)}
              </Button>
            )
          }
        />
      </div>
      {error && <Notice title={t(errorKey(error))} />}
      {refused && <RefusalNotice reason={refused} />}
      {hasEnded && !isLive && (
        <Notice tone="neutral" title={t(EndStream.done)}>
          {t(EndStream.doneHint)} {t(EndStream.again)}
        </Notice>
      )}
      {isLive && <Live status={status} username={account.username} about={about} />}
      {!isLive && refused !== 'suspended' && (
        <Offline
          serverUrl={status.serverUrl}
          about={about}
          isWaiting={refused !== 'email_unverified'}
        />
      )}
      <div className={styles.searchEngines}>
        <SearchEngines details={details} onSaved={setDetails} />
      </div>
      <ConfirmDialog
        open={isAsking && isLive}
        title={t(EndStream.title)}
        confirmLabel={t(EndStream.action)}
        cancelLabel={t(EndStream.cancel)}
        onClose={() => setIsAsking(false)}
        onConfirm={end}
      >
        {t(EndStream.viewers)} {t(EndStream.again)}
      </ConfirmDialog>
    </>
  );
};
