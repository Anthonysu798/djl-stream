import { FC, Ref, useContext } from 'react';
import { Tooltip } from 'antd';
import {
  Menu02Icon,
  PencilEdit02Icon,
  Search01Icon,
  SidebarLeftIcon,
  StopCircleIcon,
  ViewIcon,
} from '@hugeicons/core-free-icons';
import cn from 'classnames';
import { useTranslation } from '../../../utils/useTranslation';
import { Localization } from '../../../types/localization';
import { ServerStatusContext } from '../../../utils/server-status-context';
import { Kbd } from '../../arc/kbd/kbd';
import { Icon } from '../../ui/Icon/Icon';
import { LiveBadge } from '../../ui/LiveBadge/LiveBadge';
import { RollingNumber } from '../../ui/RollingNumber/RollingNumber';
import { StreamTitle, StreamTitleHandle } from './StreamTitle';
import { Uptime } from './Uptime';
import { useStreamEnd } from './useStreamEnd';
import styles from './TopBar.module.scss';

export type TopBarProps = {
  rail: boolean;
  onToggleRail: () => void;
  onOpenMenu: () => void;
  menuOpen: boolean;
  onOpenSearch: () => void;
  // Absent while federation is off.
  onCompose?: () => void;
  titleRef?: Ref<StreamTitleHandle>;
};

export const TopBar: FC<TopBarProps> = ({
  rail,
  onToggleRail,
  onOpenMenu,
  menuOpen,
  onOpenSearch,
  onCompose,
  titleRef,
}) => {
  const { t } = useTranslation();
  const { online, reconnecting, broadcaster, viewerCount } = useContext(ServerStatusContext);
  const { endStream } = useStreamEnd();
  const { EndStream, Shell } = Localization.Admin;
  const railLabel = t(rail ? Shell.expandSidebar : Shell.collapseSidebar);

  return (
    <header className={styles.bar}>
      <button
        type="button"
        className={cn(styles.iconButton, styles.menuButton)}
        aria-label={t(Shell.openMenu)}
        aria-expanded={menuOpen}
        onClick={onOpenMenu}
      >
        <Icon icon={Menu02Icon} size={20} />
      </button>
      <Tooltip title={railLabel} placement="bottom">
        <button
          type="button"
          className={cn(styles.iconButton, styles.railButton)}
          aria-label={railLabel}
          aria-pressed={rail}
          onClick={onToggleRail}
        >
          <Icon icon={SidebarLeftIcon} mirrors />
        </button>
      </Tooltip>

      <div
        className={cn('online-status-indicator', styles.status)}
        data-reconnecting={reconnecting || undefined}
      >
        <LiveBadge online={online} />
        {online && broadcaster && (
          <span className={styles.uptime} title={t(Shell.uptime)}>
            <Uptime since={broadcaster.time} />
          </span>
        )}
        {online && (
          <span
            className={styles.viewers}
            title={t(Shell.viewersNow, { count: viewerCount })}
            aria-label={t(Shell.viewersNow, { count: viewerCount })}
            role="img"
          >
            <Icon icon={ViewIcon} size={16} />
            <RollingNumber value={viewerCount} />
          </span>
        )}
        {reconnecting && <span className={styles.reconnecting}>{t(Shell.reconnecting)}</span>}
        {broadcaster && (
          <button
            type="button"
            className={styles.end}
            onClick={endStream}
            aria-label={t(EndStream.action)}
          >
            <Icon icon={StopCircleIcon} size={16} />
            <span>{t(EndStream.action)}</span>
          </button>
        )}
      </div>

      <StreamTitle ref={titleRef} className={styles.title} />

      <div className={styles.tools}>
        <button
          type="button"
          className={styles.search}
          onClick={onOpenSearch}
          aria-label={t(Shell.search)}
          aria-keyshortcuts="Meta+K Control+K"
        >
          <Icon icon={Search01Icon} size={16} />
          <span className={styles.searchLabel}>{t(Shell.search)}</span>
          <Kbd keys="mod+k" size="sm" className={styles.kbd} aria-hidden="true" />
        </button>
        {onCompose && (
          <button type="button" className={styles.compose} onClick={onCompose}>
            <Icon icon={PencilEdit02Icon} size={16} />
            <span>{t(Shell.composePost)}</span>
          </button>
        )}
      </div>
    </header>
  );
};
