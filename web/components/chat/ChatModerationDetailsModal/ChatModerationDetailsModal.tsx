import { Avatar, Button, Skeleton, message as toast } from 'antd';
import { FC, ReactNode, useEffect, useRef, useState } from 'react';
import { format } from 'date-fns';
import cn from 'classnames';
import { useAtomValue } from 'jotai';
import { Interweave } from 'interweave';
import {
  ComputerIcon,
  SmartPhone01Icon,
  UndoIcon,
  ViewOffSlashIcon,
} from '@hugeicons/core-free-icons';
import { ErrorBoundary, getErrorMessage } from 'react-error-boundary';
import { useTranslation } from '../../../utils/useTranslation';
import styles from './ChatModerationDetailsModal.module.scss';
import { timeoutEnd } from '../../../utils/chatTimeout';
import { formatUAstring } from '../../../utils/format';
import { clockSkewAtom } from '../../stores/ClientConfigStore';
import { ComponentError } from '../../ui/ComponentError/ComponentError';
import { Icon } from '../../ui/Icon/Icon';
import { AuthedUserBadge } from '../ChatUserBadge/AuthedUserBadge';
import { BotUserBadge } from '../ChatUserBadge/BotUserBadge';
import { ModerationBadge } from '../ChatUserBadge/ModerationBadge';
import {
  getUserDetails,
  Message,
  setMessageVisibility,
  timeOutUser,
  UserDetails,
} from '../moderationActions';
import { TimeoutControl } from '../TimeoutControl/TimeoutControl';
import { authorStyle, useAuthorGround } from '../useAuthorGround';
import { Localization } from '../../../types/localization';

const copy = Localization.Frontend.Moderation;
const DATE_FORMAT = 'PP, p';

export type ChatModerationDetailsModalProps = {
  userId: string;
  accessToken: string;
};

const Fact = ({ label, children }: { label: string; children: ReactNode }) => (
  <div className={styles.fact}>
    <dt>{label}</dt>
    <dd>{children}</dd>
  </div>
);

const HistoryRow = ({ message, accessToken }: { message: Message; accessToken: string }) => {
  const { t } = useTranslation();
  const [hidden, setHidden] = useState(false);
  const [saving, setSaving] = useState(false);

  const toggle = async () => {
    setSaving(true);
    try {
      await setMessageVisibility(message.id, hidden, accessToken);
      setHidden(!hidden);
    } catch (error) {
      console.error(error);
      toast.error(t(copy.failed));
    }
    setSaving(false);
  };

  return (
    <li className={cn(styles.row, hidden && styles.hidden)}>
      <div className={styles.rowText}>
        <Interweave className={styles.body} content={message.body} />
        <time className={styles.meta} dateTime={new Date(message.timestamp).toISOString()}>
          {format(new Date(message.timestamp), DATE_FORMAT)}
          {hidden && `, ${t(copy.hidden).toLowerCase()}`}
        </time>
      </div>
      <Button
        size="small"
        type="text"
        loading={saving}
        icon={<Icon icon={hidden ? UndoIcon : ViewOffSlashIcon} size={15} />}
        onClick={toggle}
      >
        {t(hidden ? copy.restore : copy.hideMessage)}
      </Button>
    </li>
  );
};

type DetailsProps = {
  details: UserDetails;
  accessToken: string;
  // Called after the user was timed out, or a timeout ended.
  onChanged: () => Promise<void>;
};

const Details = ({ details, accessToken, onChanged }: DetailsProps) => {
  const { t } = useTranslation();
  const ref = useRef<HTMLDivElement>(null);
  const ground = useAuthorGround(ref);
  const clockSkew = useAtomValue(clockSkewAtom);
  const { user, connectedClients, messages } = details;
  const { displayName, displayColor, createdAt, previousNames, scopes, isBot, authenticated } =
    user;

  const totalMessagesSent = connectedClients.reduce((acc, client) => acc + client.messageCount, 0);
  const canBeTimedOut = !scopes?.includes('MODERATOR') && !isBot && !user.disabledAt;
  const timeOut = async (minutes: number) => {
    try {
      await timeOutUser(user.id, minutes, accessToken);
      await onChanged();
    } catch (error) {
      console.error(error);
      toast.error(t(copy.failed));
    }
  };

  const otherNames = (previousNames ?? []).filter(name => name && name !== displayName);

  return (
    <div ref={ref} style={{ ...ground, ...authorStyle(displayColor) }}>
      <div className={styles.identity}>
        <Avatar size={44} className={styles.avatar}>
          {displayName.charAt(0).toUpperCase()}
        </Avatar>
        <div>
          <div className={styles.name}>
            {displayName}
            {scopes?.includes('MODERATOR') && <ModerationBadge userColor={displayColor} />}
            {authenticated && <AuthedUserBadge userColor={displayColor} />}
            {isBot && <BotUserBadge userColor={displayColor} />}
          </div>
          <div className={styles.meta}>
            {t(copy.firstSeen)} {format(new Date(createdAt), DATE_FORMAT)}
          </div>
        </div>
      </div>

      <dl className={styles.facts}>
        <Fact label={t(copy.messagesSent)}>
          <span className={styles.number}>{totalMessagesSent}</span>
        </Fact>
        {otherNames.length > 0 && <Fact label={t(copy.knownAs)}>{otherNames.join(', ')}</Fact>}
      </dl>

      {canBeTimedOut && (
        <TimeoutControl
          endsAt={timeoutEnd(user.timeoutUntil, Number(clockSkew))}
          onChange={timeOut}
        />
      )}

      <h3 className={styles.heading}>{t(copy.connections)}</h3>
      {connectedClients.length === 0 && <p className={styles.none}>{t(copy.noConnections)}</p>}
      <ul className={styles.list}>
        {connectedClients.map(({ id, userAgent, connectedAt, geo }) => (
          <li key={`${id}-${connectedAt}`} className={styles.row}>
            <span className={styles.device}>
              <Icon
                icon={/mobile|android|iphone/i.test(userAgent) ? SmartPhone01Icon : ComputerIcon}
                size={18}
              />
            </span>
            <div className={styles.rowText}>
              <div>{userAgent ? formatUAstring(userAgent) : null}</div>
              <div className={styles.meta}>
                {t(copy.connectedSince, { date: format(new Date(connectedAt), DATE_FORMAT) })}
                {geo && geo !== 'N/A' && `, ${geo}`}
              </div>
            </div>
          </li>
        ))}
      </ul>

      <h3 className={styles.heading}>{t(copy.recentMessages)}</h3>
      {messages.length === 0 && <p className={styles.none}>{t(copy.noMessages)}</p>}
      <ul className={cn(styles.list, styles.history)}>
        {messages.map(message => (
          <HistoryRow key={message.id} message={message} accessToken={accessToken} />
        ))}
      </ul>
    </div>
  );
};

export const ChatModerationDetailsModal: FC<ChatModerationDetailsModalProps> = ({
  userId,
  accessToken,
}) => {
  const { t } = useTranslation();
  const [userDetails, setUserDetails] = useState<UserDetails | null>(null);
  const [failed, setFailed] = useState(false);

  const getDetails = async () => {
    setFailed(false);
    try {
      setUserDetails(await getUserDetails(userId, accessToken));
    } catch (e) {
      console.error(e);
      setFailed(true);
    }
  };

  useEffect(() => {
    getDetails();
  }, []);

  if (failed) {
    return (
      <div className={styles.failed} role="alert">
        <span>{t(copy.loadFailed)}</span>
        <Button onClick={getDetails}>{t(copy.retry)}</Button>
      </div>
    );
  }

  if (!userDetails) {
    return (
      <div aria-busy="true" aria-label={t(copy.loading)}>
        <Skeleton active avatar={{ size: 44 }} title={{ width: '40%' }} paragraph={{ rows: 5 }} />
      </div>
    );
  }

  return (
    <ErrorBoundary
      // eslint-disable-next-line react/no-unstable-nested-components
      fallbackRender={({ error, resetErrorBoundary }) => (
        <ComponentError
          componentName="ChatModerationDetailsModal"
          message={getErrorMessage(error)}
          retryFunction={resetErrorBoundary}
        />
      )}
    >
      <Details details={userDetails} accessToken={accessToken} onChanged={getDetails} />
    </ErrorBoundary>
  );
};
