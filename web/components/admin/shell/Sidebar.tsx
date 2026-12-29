import { FC, useLayoutEffect, useEffect, useId, useRef, useState } from 'react';
import Link from 'next/link';
import cn from 'classnames';
import { Tooltip } from 'antd';
import { useAtomValue } from 'jotai';
import { ArrowUpRight01Icon, Logout01Icon } from '@hugeicons/core-free-icons';
import { useTranslation } from '../../../utils/i18n';
import { Localization } from '../../../types/localization';
import { BrandMark } from '../../common/BrandMark/BrandMark';
import { textDirectionAtom } from '../../theme/uiTheme';
import { Icon } from '../../ui/Icon/Icon';
import { NavGroup, NavItem } from './navigation';
import { ThemeToggle } from './ThemeToggle';
import styles from './Sidebar.module.scss';

export type SidebarProps = {
  groups: NavGroup[];
  activeKey: string;
  // Icons only, with the labels moved into tooltips.
  rail?: boolean;
  onNavigate?: () => void;
  onSignOut?: () => void;
  testId?: string;
};

const useIsomorphicLayoutEffect = typeof window === 'undefined' ? useEffect : useLayoutEffect;

type Bounds = { top: number; height: number };

export const Sidebar: FC<SidebarProps> = ({
  groups,
  activeKey,
  rail = false,
  onNavigate,
  onSignOut,
  testId = 'admin-nav',
}) => {
  const { t } = useTranslation();
  const beside = useAtomValue(textDirectionAtom) === 'rtl' ? 'left' : 'right';
  const signOut = t(Localization.Admin.SignIn.signOut);
  // The mobile menu holds a second sidebar, so ids are per instance.
  const id = useId();
  const list = useRef<HTMLDivElement>(null);
  const [bounds, setBounds] = useState<Bounds | null>(null);
  // The first placement is not a move, so it does not slide.
  const [settled, setSettled] = useState(false);
  const shape = groups.map(group => group.items.map(item => item.key).join()).join('|');

  useIsomorphicLayoutEffect(() => {
    const node = list.current;
    if (!node) return undefined;
    const measure = () => {
      const active = node.querySelector<HTMLElement>('[aria-current="page"]');
      setBounds(active ? { top: active.offsetTop, height: active.offsetHeight } : null);
    };
    measure();
    if (typeof ResizeObserver === 'undefined') return undefined;
    const observer = new ResizeObserver(measure);
    observer.observe(node.firstElementChild);
    return () => observer.disconnect();
  }, [activeKey, rail, shape]);

  useEffect(() => {
    list.current
      ?.querySelector('[aria-current="page"]')
      ?.scrollIntoView?.({ block: 'nearest', behavior: 'instant' });
  }, [activeKey]);

  useEffect(() => {
    if (!bounds || settled) return undefined;
    const frame = requestAnimationFrame(() => setSettled(true));
    return () => cancelAnimationFrame(frame);
  }, [bounds, settled]);

  const renderItem = (item: NavItem) => {
    const active = item.key === activeKey;
    return (
      <li key={item.key} className={styles.row}>
        <Tooltip title={rail ? item.label : null} placement={beside} mouseEnterDelay={0.05}>
          <Link
            href={item.href}
            className={cn(styles.item, item.prominent && styles.prominent)}
            aria-current={active ? 'page' : undefined}
            onClick={onNavigate}
          >
            <span className={styles.icon}>{item.icon}</span>
            <span className={styles.label}>{item.label}</span>
            {item.count > 0 && (
              <span className={styles.count} title={item.countLabel}>
                <span aria-hidden="true">{item.count > 99 ? '99+' : item.count}</span>
                <span className={styles.srOnly}>{item.countLabel}</span>
              </span>
            )}
          </Link>
        </Tooltip>
      </li>
    );
  };

  return (
    <div className={styles.sidebar} data-rail={rail || undefined}>
      <Link href="/admin" className={styles.brand} onClick={onNavigate} aria-label="DJL Stream">
        <BrandMark size={36} />
        <span className={styles.brandName} aria-hidden="true">
          Stream
        </span>
      </Link>

      <nav
        className={styles.scroller}
        aria-label={t(Localization.Admin.Nav.label)}
        data-testid={testId}
        ref={list}
      >
        <div className={styles.groups}>
          <span
            className={styles.indicator}
            aria-hidden="true"
            data-shown={bounds ? '' : undefined}
            data-settled={settled || undefined}
            style={
              bounds
                ? { transform: `translateY(${bounds.top}px)`, height: bounds.height }
                : undefined
            }
          />
          {groups.map(group => (
            <div key={group.key} className={styles.group}>
              <div className={styles.groupLabel} id={`${id}-${group.key}`}>
                <span>{group.label}</span>
              </div>
              <ul className={styles.items} aria-labelledby={`${id}-${group.key}`}>
                {group.items.map(renderItem)}
              </ul>
            </div>
          ))}
        </div>
      </nav>

      <div className={styles.foot}>
        <Tooltip
          title={rail ? t(Localization.Admin.Shell.viewPage) : null}
          placement={beside}
          mouseEnterDelay={0.05}
        >
          <a href="/" target="_blank" rel="noopener noreferrer" className={styles.item}>
            <span className={styles.icon}>
              <Icon icon={ArrowUpRight01Icon} mirrors />
            </span>
            <span className={styles.label}>{t(Localization.Admin.Shell.viewPage)}</span>
          </a>
        </Tooltip>
        <ThemeToggle placement={rail ? beside : 'top'} />
        {onSignOut && (
          <Tooltip title={rail ? signOut : null} placement={beside} mouseEnterDelay={0.05}>
            <button type="button" className={cn(styles.item, styles.signOut)} onClick={onSignOut}>
              <span className={styles.icon}>
                <Icon icon={Logout01Icon} mirrors />
              </span>
              <span className={styles.label}>{signOut}</span>
            </button>
          </Tooltip>
        )}
      </div>
    </div>
  );
};
