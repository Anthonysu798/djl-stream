import { FC, Fragment, useState } from 'react';
import { Dropdown, MenuProps } from 'antd';
import {
  DashboardSquare01Icon,
  Flag01Icon,
  KeyboardIcon,
  MoreHorizontalIcon,
  Share08Icon,
  UserIcon,
} from '@hugeicons/core-free-icons';
import { ChannelPage } from '../../../interfaces/platform';
import { Localization } from '../../../types/localization';
import { intlLocale } from '../../../utils/format';
import { useSelectedLanguage } from '../../../utils/i18n';
import { returnMenuFocus } from '../../../utils/returnMenuFocus';
import { shareLink } from '../../../utils/shareLink';
import { setShortcutsOn, useShortcutsOn } from '../../../utils/shortcuts';
import { useTranslation } from '../../../utils/useTranslation';
import { ShareButton } from '../../action-buttons/ShareButton/ShareButton';
import { useToastStack } from '../../arc/toast-stack/toast-stack';
import { Icon } from '../../ui/Icon/Icon';
import { Avatar } from '../Avatar/Avatar';
import { Button } from '../Button/Button';
import { OnAirClock } from '../creator/OnAirClock';
import { CategoryLink } from '../links';
import { useCategoryName } from '../useCategoryName';
import { useNumbers } from '../useNumbers';
import { FollowButton } from './FollowButton';
import { ReportDialog } from './ReportDialog';
import { Follow } from './useFollow';
import styles from './ChannelIdentity.module.scss';

const { Account, Channel, Shell } = Localization.Platform;
const { Page } = Localization.Frontend;

export type ChannelIdentityProps = {
  page: ChannelPage;
  follow: Follow;
  // For phones, where the name and the title need the room of the buttons.
  compact?: boolean;
};

const languageName = (code: string, lang: string) => {
  try {
    return new Intl.DisplayNames([intlLocale(lang)], { type: 'language' }).of(code);
  } catch {
    return code;
  }
};

// Lets a long name go on in a second line after an underscore, not within a word.
const breakable = (name: string) =>
  name.match(/[^_]*_|[^_]+$/g).map((part, index) => (
    // eslint-disable-next-line react/no-array-index-key
    <Fragment key={index}>
      {part}
      <wbr />
    </Fragment>
  ));

// Whose stream this is, what it is about, and what a visitor can do about it.
export const ChannelIdentity: FC<ChannelIdentityProps> = ({ page, follow, compact = false }) => {
  const { t } = useTranslation();
  const { lang } = useSelectedLanguage();
  const numbers = useNumbers();
  const categoryName = useCategoryName();
  const { toast } = useToastStack();
  const [isReporting, setIsReporting] = useState(false);
  const hasShortcuts = useShortcutsOn();
  const { channel, viewer } = page;
  const { handle, name, avatarUrl, title, category, language, tags, mature, isLive } = channel;

  const share = async () => {
    if (await shareLink()) toast({ type: 'success', title: t(Page.linkCopied) });
  };

  const switchShortcuts = () => {
    setShortcutsOn(!hasShortcuts);
    toast({ type: 'success', title: t(Account.saved) });
  };

  const menuItems: MenuProps['items'] = [
    ...(compact
      ? [
          {
            key: 'share',
            icon: <Icon icon={Share08Icon} size={16} />,
            label: t(Page.share),
            onClick: share,
          },
        ]
      : []),
    ...(viewer.isOwner
      ? []
      : [
          {
            key: 'report',
            icon: <Icon icon={Flag01Icon} size={16} />,
            label: t(Channel.report),
            onClick: () => setIsReporting(true),
          },
        ]),
    {
      key: 'shortcuts',
      icon: <Icon icon={KeyboardIcon} size={16} />,
      label: t(hasShortcuts ? Channel.shortcutsOff : Channel.shortcutsOn),
      onClick: switchShortcuts,
    },
  ];

  const audience = isLive && (
    <div className={styles.numbers}>
      <span className={styles.viewers}>
        <Icon icon={UserIcon} size={compact ? 14 : 16} />
        <span aria-hidden="true">{numbers.exact(channel.viewers)}</span>
        <span className="visually-hidden">
          {t(channel.viewers === 1 ? Shell.viewers_one : Shell.viewers, {
            count: numbers.exact(channel.viewers),
          })}
        </span>
      </span>
      {channel.startedAt && (
        <span className={styles.uptime} title={t(Channel.uptime)}>
          <span className="visually-hidden">{t(Channel.uptime)}: </span>
          <OnAirClock since={channel.startedAt} />
        </span>
      )}
    </div>
  );

  const dashboard = compact ? (
    <Button
      variant="primary"
      href="/dashboard"
      icon={DashboardSquare01Icon}
      aria-label={t(Shell.dashboard)}
    />
  ) : (
    <Button variant="primary" href="/dashboard">
      {t(Shell.dashboard)}
    </Button>
  );

  return (
    <div
      className={styles.identity}
      data-compact={compact || undefined}
      data-live={isLive || undefined}
    >
      <Avatar
        name={name}
        src={avatarUrl}
        size={compact ? 40 : 56}
        live={isLive}
        className={styles.avatar}
      />
      <div className={styles.words}>
        <h1 className={styles.name}>
          <bdi>{breakable(name)}</bdi>
        </h1>
        {title && (
          <p className={styles.title} title={title}>
            <bdi>{title}</bdi>
          </p>
        )}
        <div className={styles.about}>
          {category && (
            <CategoryLink slug={category.slug} className={styles.category}>
              {categoryName(category)}
            </CategoryLink>
          )}
          {mature && (
            <span className={styles.mature} title={t(Channel.matureHint)}>
              {t(Channel.mature)}
            </span>
          )}
          {compact ? (
            audience
          ) : (
            <>
              {language && <span className={styles.tag}>{languageName(language, lang)}</span>}
              {tags.map(tag => (
                <bdi key={tag} className={styles.tag}>
                  {tag}
                </bdi>
              ))}
            </>
          )}
        </div>
      </div>
      <div className={styles.end}>
        <div className={styles.actions}>
          {viewer.isOwner ? (
            dashboard
          ) : (
            <FollowButton handle={handle} name={name} follow={follow} compact={compact} />
          )}
          {!compact && <ShareButton />}
          <Dropdown
            autoFocus
            onOpenChange={returnMenuFocus}
            trigger={['click']}
            placement="bottomRight"
            menu={{ items: menuItems }}
          >
            <Button variant="quiet" icon={MoreHorizontalIcon} aria-label={t(Page.moreActions)} />
          </Dropdown>
        </div>
        {!compact && audience}
      </div>
      <ReportDialog
        handle={handle}
        name={name}
        open={isReporting}
        onClose={() => setIsReporting(false)}
      />
    </div>
  );
};
