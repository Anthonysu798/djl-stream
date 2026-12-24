import type { ComponentProps, ReactNode } from 'react';
import { cn } from '@/lib/cn';
import { SectionLink } from './section-link';

type Look = { variant?: 'primary' | 'secondary' | 'quiet'; size?: 'md' | 'lg' };

const look = ({ variant = 'primary', size = 'md' }: Look) =>
  cn(
    'inline-flex shrink-0 select-none items-center justify-center gap-2 rounded-full font-medium whitespace-nowrap',
    'transition-[background-color,color,box-shadow,transform] duration-150 ease-enter active:scale-[0.97]',
    'disabled:opacity-50 disabled:active:scale-100 aria-disabled:opacity-60 aria-disabled:active:scale-100',
    size === 'lg' ? 'h-12 px-6 text-base' : 'h-11 px-5 text-[0.9375rem] md:h-10',
    variant === 'primary' && 'bg-text text-bg hover:bg-white',
    variant === 'secondary' &&
      'bg-raised text-text shadow-[inset_0_0_0_1px_var(--color-line),var(--shadow-edge)] hover:bg-[#312f29]',
    variant === 'quiet' && 'text-text-2 hover:bg-wash hover:text-text',
  );

export const Button = ({ variant, size, className, ...props }: ComponentProps<'button'> & Look) => (
  <button type="button" className={cn(look({ variant, size }), className)} {...props} />
);

type LinkProps = Look & { href: string; className?: string; children: ReactNode };

export const ButtonLink = ({ variant, size, className, href, children }: LinkProps) =>
  href.startsWith('http') ? (
    <a href={href} className={cn(look({ variant, size }), className)}>
      {children}
    </a>
  ) : (
    <SectionLink href={href} className={cn(look({ variant, size }), className)}>
      {children}
    </SectionLink>
  );
