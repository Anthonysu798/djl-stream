import type { RefObject } from 'react';
import { Button } from '@/components/ui/button';
import { cn } from '@/lib/cn';
import { cueRing } from './admin';
import type { Phase, Step } from './state';

const states: Record<Phase, string> = {
  live: 'Sending to your server.',
  lost: 'Lost the connection and tries again.',
  back: 'Sending to your server.',
  ended: 'Still sending, but nobody sees it.',
  returning: 'Connects again.',
  off: 'Stopped.',
};

type Props = {
  phase: Phase;
  cue: Step | null;
  onCut: () => void;
  onToggle: () => void;
  cutButton: RefObject<HTMLButtonElement | null>;
  streamButton: RefObject<HTMLButtonElement | null>;
};

// OBS in a real show. It is above both sides, because they follow what it does.
export const Software = ({ phase, cue, onCut, onToggle, cutButton, streamButton }: Props) => {
  const mayToggle = phase === 'live' || phase === 'back' || phase === 'ended' || phase === 'off';
  return (
    <div
      role="group"
      aria-labelledby="control-software"
      className="mb-4 flex flex-wrap items-center justify-between gap-x-6 gap-y-3 rounded-panel py-3 pr-3 pl-4 shadow-[inset_0_0_0_1px_var(--color-line)] lg:mb-5"
    >
      <p className="text-[0.9375rem] leading-snug max-sm:w-full">
        <span id="control-software" className="font-semibold">
          Your broadcast software
        </span>{' '}
        <span className="text-text-2 max-sm:block">{states[phase]}</span>
      </p>
      <div className="flex gap-2 max-sm:w-full">
        {/* Never disabled for real: that would drop the focus of who pressed it. */}
        <Button
          ref={cutButton}
          variant="quiet"
          aria-disabled={phase !== 'live'}
          onClick={() => phase === 'live' && onCut()}
          className={cn('px-4 max-sm:flex-1 max-sm:px-2', cue === 'cut' && cueRing)}
        >
          Cut the connection
        </Button>
        <Button
          ref={streamButton}
          variant={phase === 'off' ? 'primary' : 'secondary'}
          aria-disabled={!mayToggle}
          onClick={() => mayToggle && onToggle()}
          className={cn('w-22 px-0', cue === 'restart' && phase === 'off' && cueRing)}
        >
          {phase === 'off' ? 'Start' : 'Stop'}
        </Button>
      </div>
    </div>
  );
};
