import { Button, Tooltip } from 'antd';
import { FC, useEffect, useRef, useState } from 'react';
import { useTranslation } from 'next-export-i18n';
import cn from 'classnames';
import { Share08Icon, Tick02Icon } from '@hugeicons/core-free-icons';
import { Localization } from '../../../types/localization';
import { writeClipboard } from '../../arc/lib/use-copy-feedback';
import { Icon } from '../../ui/Icon/Icon';
import styles from './ShareButton.module.scss';

// Opens the system share sheet on touch devices and copies the link elsewhere.
export const ShareButton: FC = () => {
  const { t } = useTranslation();
  const [copied, setCopied] = useState(false);
  const timer = useRef<ReturnType<typeof setTimeout>>(undefined);

  useEffect(() => () => clearTimeout(timer.current), []);

  const share = async () => {
    const url = window.location.href;
    if (navigator.share && window.matchMedia('(pointer: coarse)').matches) {
      try {
        await navigator.share({ title: document.title, url });
      } catch {
        // The viewer closed the sheet.
      }
      return;
    }
    try {
      await writeClipboard(url);
    } catch {
      return;
    }
    setCopied(true);
    clearTimeout(timer.current);
    timer.current = setTimeout(() => setCopied(false), 1800);
  };

  const label = t(
    copied ? Localization.Frontend.Page.linkCopied : Localization.Frontend.Page.share,
  );

  return (
    <Tooltip title={label} open={copied || undefined}>
      <Button
        shape="circle"
        className={cn(styles.share, copied && styles.copied)}
        onClick={share}
        aria-label={label}
      >
        <span className={styles.icons} aria-hidden="true">
          <Icon icon={Share08Icon} size={18} />
          <Icon icon={Tick02Icon} size={18} />
        </span>
      </Button>
    </Tooltip>
  );
};
