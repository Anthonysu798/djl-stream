import { HugeiconsIcon, type IconSvgElement } from '@hugeicons/react';

type Props = { icon: IconSvgElement; size?: number; className?: string };

// Always beside a word or inside a labelled control, so never read out.
export const Icon = ({ icon, size = 18, className }: Props) => (
  <HugeiconsIcon
    icon={icon}
    size={size}
    strokeWidth={1.5}
    className={className}
    aria-hidden="true"
  />
);
