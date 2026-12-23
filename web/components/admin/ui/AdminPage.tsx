import { FC, ReactNode } from 'react';
import cn from 'classnames';
import styles from './AdminPage.module.scss';

export type PageHeaderProps = {
  title: ReactNode;
  description?: ReactNode;
  // Page-level actions, primary action last.
  actions?: ReactNode;
};

export const PageHeader: FC<PageHeaderProps> = ({ title, description, actions }) => (
  <div className={styles.header}>
    <div className={styles.heading}>
      <h1 className={styles.title}>{title}</h1>
      {description && <div className={styles.description}>{description}</div>}
    </div>
    {actions && <div className={styles.actions}>{actions}</div>}
  </div>
);

export type PanelProps = {
  title?: ReactNode;
  description?: ReactNode;
  actions?: ReactNode;
  // Seats the content in an inset well, the double-edged frame used for charts,
  // video and other things to look at rather than fill in.
  inset?: boolean;
  // Lets a table or chart run to the panel's edges.
  flush?: boolean;
  className?: string;
  id?: string;
  children?: ReactNode;
};

export const Panel: FC<PanelProps> = ({
  title,
  description,
  actions,
  flush = false,
  inset = false,
  className,
  id,
  children,
}) => (
  <section
    id={id}
    className={cn(styles.panel, flush && styles.flush, inset && styles.inset, className)}
  >
    {(title || actions) && (
      <div className={styles.panelHeader}>
        <div className={styles.heading}>
          {title && <h2 className={styles.panelTitle}>{title}</h2>}
          {description && <div className={styles.description}>{description}</div>}
        </div>
        {actions && <div className={styles.actions}>{actions}</div>}
      </div>
    )}
    {children && <div className={styles.panelBody}>{children}</div>}
  </section>
);

export type MetricProps = {
  label: ReactNode;
  // Use RollingNumber for figures that change while the page is open.
  value: ReactNode;
  // Context that makes the number mean something: a peak, a limit, a trend.
  note?: ReactNode;
  tone?: 'ok' | 'warning' | 'error';
  // A Sparkline, usually.
  chart?: ReactNode;
};

export const Metric: FC<MetricProps> = ({ label, value, note, tone, chart }) => (
  <div className={styles.metric} data-tone={tone}>
    <div className={styles.metricLabel}>{label}</div>
    <div className={styles.metricValue}>{value}</div>
    {(note || chart) && (
      <div className={styles.metricFoot}>
        {note && <span className={styles.metricNote}>{note}</span>}
        {chart}
      </div>
    )}
  </div>
);

// A row of related figures sharing one surface, split by hairlines.
export const MetricGroup: FC<{ children: ReactNode }> = ({ children }) => (
  <div className={styles.metrics}>{children}</div>
);

export type EmptyStateProps = {
  icon?: ReactNode;
  title: ReactNode;
  // Says what fills this space and how to make that happen.
  children?: ReactNode;
  action?: ReactNode;
};

export const EmptyState: FC<EmptyStateProps> = ({ icon, title, children, action }) => (
  <div className={styles.empty}>
    {icon && <div className={styles.emptyIcon}>{icon}</div>}
    <div className={styles.emptyTitle}>{title}</div>
    {children && <div className={styles.emptyText}>{children}</div>}
    {action && <div className={styles.emptyAction}>{action}</div>}
  </div>
);
