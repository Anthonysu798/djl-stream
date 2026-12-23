import { FC } from 'react';
import { HugeiconsIcon, HugeiconsIconProps } from '@hugeicons/react';

export type IconProps = {
  icon: HugeiconsIconProps['icon'];
  size?: number;
  className?: string;
  // Set only when the icon stands alone without visible text beside it.
  label?: string;
};

// The one way to draw an icon: a single library, a single stroke weight.
export const Icon: FC<IconProps> = ({ icon, size = 18, className, label }) => (
  <HugeiconsIcon
    icon={icon}
    size={size}
    strokeWidth={1.6}
    color="currentColor"
    className={className}
    aria-hidden={label ? undefined : true}
    aria-label={label}
    role={label ? 'img' : undefined}
    style={{ flex: 'none', display: 'block' }}
  />
);
