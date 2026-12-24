import { cn } from '@/lib/cn';

export const LiveBadge = ({ live, className }: { live: boolean; className?: string }) => (
  <span
    className={cn(
      'inline-flex h-[1.625rem] items-center gap-[0.4375rem] rounded-full pr-[0.6875rem] pl-[0.5625rem] text-[0.8125rem] leading-none font-semibold whitespace-nowrap transition-colors duration-300',
      live ? 'bg-live text-on-live' : 'bg-white/10 text-text-2',
      className,
    )}
  >
    <span className="relative size-[0.4375rem] rounded-full bg-current">
      {live && <span className="absolute inset-0 animate-ping-slow rounded-full bg-live" />}
    </span>
    {live ? 'Live' : 'Offline'}
  </span>
);
