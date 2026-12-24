import type { ReactNode } from 'react';
import { cn } from '@/lib/cn';

type Props = {
  id: string;
  title: string;
  lead?: ReactNode;
  align?: 'left' | 'center';
  className?: string;
  children: ReactNode;
};

export const Section = ({ id, title, lead, align = 'left', className, children }: Props) => (
  <section
    id={id}
    aria-labelledby={`${id}-title`}
    className={cn('shell py-20 md:py-32', className)}
  >
    <div className={cn('mb-10 max-w-2xl md:mb-14', align === 'center' && 'mx-auto text-center')}>
      <h2
        id={`${id}-title`}
        className="text-[clamp(1.875rem,1.3rem+2.4vw,3.25rem)] leading-[1.08] tracking-[-0.03em]"
      >
        {title}
      </h2>
      {lead && <p className="mt-4 text-[1.0625rem] text-text-2 md:text-lg">{lead}</p>}
    </div>
    {children}
  </section>
);
