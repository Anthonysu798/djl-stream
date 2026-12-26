import { ButtonHTMLAttributes, forwardRef, ReactNode } from 'react';
import Link, { LinkProps } from 'next/link';
import cn from 'classnames';
import type { HugeiconsIconProps } from '@hugeicons/react';
import { Icon } from '../../ui/Icon/Icon';
import styles from './Button.module.scss';

export type ButtonProps = Omit<ButtonHTMLAttributes<HTMLButtonElement>, 'children'> & {
  // At most one primary button per screen.
  variant?: 'primary' | 'secondary' | 'quiet' | 'danger';
  size?: 'small' | 'medium' | 'large';
  icon?: HugeiconsIconProps['icon'];
  // Leave the text out for an icon alone, and give aria-label instead.
  children?: ReactNode;
  // Makes it a link to another page.
  href?: LinkProps['href'];
  // The address to show for it, when that is not the address of the page. For
  // channels and categories spread channelRoute or categoryRoute of links.tsx.
  as?: string;
  // Keeps the width, shows that something is going on and ignores clicks.
  busy?: boolean;
  block?: boolean;
};

export const Button = forwardRef<HTMLButtonElement, ButtonProps>(
  (
    {
      variant = 'secondary',
      size = 'medium',
      icon,
      children,
      href,
      as,
      busy = false,
      block = false,
      className,
      onClick,
      type = 'button',
      disabled,
      ...rest
    },
    ref,
  ) => {
    const classes = cn(styles.button, className);
    const looks = {
      'data-variant': variant,
      'data-size': size,
      'data-block': block || undefined,
      'data-icon-only': children ? undefined : true,
    };
    const content = (
      <>
        {icon && <Icon icon={icon} size={size === 'large' ? 20 : 18} />}
        {children && <span className={styles.label}>{children}</span>}
      </>
    );

    if (href) {
      return (
        <Link href={href} as={as} className={classes} aria-label={rest['aria-label']} {...looks}>
          {content}
        </Link>
      );
    }
    return (
      <button
        ref={ref}
        // eslint-disable-next-line react/button-has-type
        type={type}
        className={classes}
        disabled={disabled}
        aria-busy={busy || undefined}
        onClick={busy ? undefined : onClick}
        {...looks}
        {...rest}
      >
        {content}
      </button>
    );
  },
);
Button.displayName = 'Button';
