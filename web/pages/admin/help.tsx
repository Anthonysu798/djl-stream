import { useContext, useEffect, useMemo, useState } from 'react';
import type { ReactElement } from 'react';
import { Button } from 'antd';
import Link from 'next/link';
import { ArrowRight01Icon, Book02Icon, Wrench01Icon } from '@hugeicons/core-free-icons';
import { useTranslation } from '../../utils/useTranslation';
import type { VideoVariant } from '../../types/config-section';
import { Localization } from '../../types/localization';
import { ServerStatusContext } from '../../utils/server-status-context';
import { LOGS_WARN, fetchData, upgradeVersionAvailable } from '../../utils/apis';
import { CopyButton } from '../../components/arc/copy-button/copy-button';
import { SafeLink } from '../../components/admin/data/SafeLink';
import { PageHeader, Panel } from '../../components/admin/ui/AdminPage';
import { LinkButton } from '../../components/admin/ui/LinkButton';
import { AdminLayout } from '../../components/layouts/AdminLayout';
import { Icon } from '../../components/ui/Icon/Icon';
import styles from '../../components/admin/data/support.module.scss';

const { Help: H } = Localization.Admin;

const GUIDE = 'https://github.com/Anthonysu798/djl-stream/blob/develop/docs/guide.md';
const RELEASES = 'https://github.com/Anthonysu798/djl-stream/releases';

const guideUrl = (section: string): string => `${GUIDE}#${section}`;

type LogEntry = {
  time: string;
  level: string;
  message: string;
};

type HelpTask = {
  title: string;
  adminPage?: string;
  guide?: string;
};

const describeVariant = (variant: VideoVariant): string => {
  if (variant.videoPassthrough) {
    return 'video passthrough';
  }
  const size =
    variant.scaledWidth || variant.scaledHeight
      ? `${variant.scaledWidth || 'auto'}x${variant.scaledHeight || 'auto'} `
      : '';
  return `${size}${variant.videoBitrate}kbps ${variant.framerate}fps cpu:${variant.cpuUsageLevel}`;
};

export default function Help() {
  const { t } = useTranslation();
  const serverStatus = useContext(ServerStatusContext);
  const { online, versionNumber, overallPeakViewerCount, health, serverConfig } = serverStatus;
  const { videoSettings, videoCodec } = serverConfig;

  const [upgradeVersion, setUpgradeVersion] = useState('');
  const [releaseString, setReleaseString] = useState('');
  const [recentErrors, setRecentErrors] = useState<LogEntry[]>([]);

  useEffect(() => {
    if (!versionNumber || versionNumber === '0.0.0') {
      return;
    }
    upgradeVersionAvailable(versionNumber)
      .then(result => setUpgradeVersion(result || ''))
      .catch(() => {
        // Not being able to check for updates is not a problem worth surfacing
        // on the help page.
      });
  }, [versionNumber]);

  useEffect(() => {
    // The public config carries the full release string, including the build
    // platform, which the admin status API does not.
    fetch('/api/config')
      .then(response => response.json())
      .then(config => setReleaseString(config?.version || ''))
      .catch(() => {});

    fetchData(LOGS_WARN)
      .then(logs => {
        if (Array.isArray(logs)) {
          setRecentErrors(logs.slice(0, 20));
        }
      })
      .catch(() => {});
  }, []);

  // The support info is assembled from an explicit allowlist of safe fields.
  // The server config held client-side also contains secrets (stream keys,
  // admin password, S3 credentials) that must never end up in text people
  // paste into public issues and chat rooms.
  const supportInfo = useMemo(() => {
    const lines = [
      releaseString || `DJL Stream v${versionNumber}`,
      `Stream status: ${online ? 'online' : 'offline'}`,
    ];
    if (online && health?.message) {
      lines.push(`Stream health: ${health.healthPercentage}% ${health.message}`);
    }
    lines.push(`Latency level: ${videoSettings.latencyLevel}`);
    if (videoCodec) {
      lines.push(`Video codec: ${videoCodec}`);
    }
    videoSettings.videoQualityVariants.forEach((variant, index) => {
      lines.push(`Output ${index + 1}: ${describeVariant(variant)}`);
    });
    if (recentErrors.length > 0) {
      lines.push('', 'Recent warnings and errors:');
      recentErrors.forEach(entry => {
        lines.push(`[${entry.time}] ${entry.level}: ${entry.message}`);
      });
    }
    return lines.join('\n');
  }, [releaseString, versionNumber, online, health, videoSettings, videoCodec, recentErrors]);

  const helpActions = [
    {
      icon: Wrench01Icon,
      title: t(H.fixTitle),
      description: t(H.fixDescription),
      button: t(H.fixButton),
      href: guideUrl('troubleshooting'),
    },
    {
      icon: Book02Icon,
      title: t(H.guideTitle),
      description: t(H.guideDescription),
      button: t(H.guideButton),
      href: GUIDE,
    },
  ];

  const taskGroups: { title: string; tasks: HelpTask[] }[] = [
    {
      title: t(H.groupSetup),
      tasks: [
        {
          title: t(H.taskBroadcasting),
          adminPage: '/admin/config/server',
          guide: 'going-live',
        },
        {
          title: t(H.taskVideoQuality),
          adminPage: '/admin/config-video',
          guide: 'video',
        },
        {
          title: t(H.taskStorage),
          adminPage: '/admin/config/server',
          guide: 'storage',
        },
        {
          title: t(H.taskSsl),
          guide: 'https',
        },
      ],
    },
    {
      title: t(H.groupCustomize),
      tasks: [
        {
          title: t(H.taskWebsite),
          adminPage: '/admin/config/general',
          guide: 'your-channel',
        },
        {
          title: t(H.taskChat),
          adminPage: '/admin/config-chat',
          guide: 'chat',
        },
        {
          title: t(H.taskNotifications),
          adminPage: '/admin/config-notify',
          guide: 'notifications',
        },
      ],
    },
    {
      title: t(H.groupGrow),
      tasks: [
        {
          title: t(H.taskFediverse),
          adminPage: '/admin/config-federation',
          guide: 'fediverse',
        },
        {
          title: t(H.taskEmbed),
          guide: 'embedding-a-stream',
        },
      ],
    },
    {
      title: t(H.groupExtend),
      tasks: [
        {
          title: t(H.taskPlugins),
          adminPage: '/admin/plugins',
          guide: 'plugins',
        },
        {
          title: t(H.taskApis),
          guide: 'integrations',
        },
      ],
    },
  ];

  const moreResources = [
    { title: t(H.documentation), href: GUIDE },
    { title: t(H.releaseNotes), href: RELEASES },
  ];

  return (
    <div className="help-page">
      <PageHeader title={t(H.pageTitle)} description={t(H.pageDescription)} />

      {upgradeVersion && (
        <Panel>
          <div className={styles.notice}>
            <p>{t(H.upgradeTo, { version: upgradeVersion })}</p>
            <LinkButton type="primary" size="small" href="/admin/upgrade">
              {t(H.upgradeLink)}
            </LinkButton>
          </div>
        </Panel>
      )}

      {!online && overallPeakViewerCount === 0 && (
        <Panel>
          <div className={styles.notice}>
            <p>{t(H.gettingStarted)}</p>
            <Button
              type="primary"
              size="small"
              href={guideUrl('quick-start')}
              target="_blank"
              rel="noopener noreferrer"
            >
              {t(H.gettingStartedLink)}
            </Button>
          </div>
        </Panel>
      )}

      <div className={styles.answers}>
        {helpActions.map(action => (
          <a
            key={action.href}
            href={action.href}
            target="_blank"
            rel="noopener noreferrer"
            className={styles.answer}
          >
            <Icon icon={action.icon} size={22} />
            <span className={styles.answerTitle}>{action.title}</span>
            <span className={styles.answerText}>{action.description}</span>
            <span className={styles.go}>
              {action.button}
              <Icon icon={ArrowRight01Icon} size={15} mirrors />
            </span>
          </a>
        ))}
      </div>

      <h2 className={styles.heading}>{t(H.commonTasks)}</h2>
      <div className={styles.groups}>
        {taskGroups.map(group => (
          <Panel key={group.title} title={group.title}>
            <ul className={styles.tasks}>
              {group.tasks.map(task => (
                <li key={task.title} className={styles.task}>
                  <span>{task.title}</span>
                  <span className={styles.taskLinks}>
                    {task.adminPage && (
                      <Link
                        href={task.adminPage}
                        aria-label={t(H.linkFor, { link: t(H.openSettings), task: task.title })}
                      >
                        {t(H.openSettings)}
                      </Link>
                    )}
                    {task.guide && (
                      <a
                        href={guideUrl(task.guide)}
                        target="_blank"
                        rel="noopener noreferrer"
                        aria-label={t(H.linkFor, { link: t(H.learnMore), task: task.title })}
                      >
                        {t(H.learnMore)}
                      </a>
                    )}
                  </span>
                </li>
              ))}
            </ul>
          </Panel>
        ))}
      </div>

      <Panel
        title={t(H.supportInfo)}
        description={t(H.supportInfoDescription)}
        actions={<CopyButton value={supportInfo} label={t(H.copySupportInfo)} variant="outline" />}
      >
        <pre className={styles.info}>{supportInfo}</pre>
      </Panel>

      <Panel title={t(H.moreResources)}>
        <ul className={styles.more}>
          {moreResources.map(resource => (
            <li key={resource.href}>
              <SafeLink href={resource.href}>{resource.title}</SafeLink>
            </li>
          ))}
        </ul>
      </Panel>
    </div>
  );
}

Help.getLayout = function getLayout(page: ReactElement) {
  return <AdminLayout page={page} />;
};
