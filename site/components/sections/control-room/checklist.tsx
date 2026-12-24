import { Tick02Icon } from '@hugeicons/core-free-icons';
import { Icon } from '@/components/ui/icon';
import { cn } from '@/lib/cn';
import type { Step } from './state';

const steps: { id: Step; label: string }[] = [
  { id: 'send', label: 'Send a message' },
  { id: 'hide', label: 'Hide a message' },
  { id: 'rename', label: 'Rename the stream' },
  { id: 'restart', label: 'End the stream and start again' },
];

type Props = { done: Step[]; onPick: (step: Step) => void };

// Each step takes the visitor to the control that does it.
export const Checklist = ({ done, onPick }: Props) => (
  <ol
    aria-label="Things to try"
    className="-mx-2 flex flex-col sm:flex-row sm:flex-wrap sm:gap-x-3"
  >
    {steps.map(({ id, label }) => {
      const ticked = done.includes(id);
      return (
        <li key={id}>
          <button
            type="button"
            onClick={() => onPick(id)}
            className={cn(
              'flex min-h-11 items-center gap-2.5 rounded-control px-2 text-left text-[0.9375rem] transition-colors duration-150 hover:bg-wash md:min-h-10',
              ticked ? 'text-text-3' : 'text-text',
            )}
          >
            <span
              className={cn(
                'grid size-5 shrink-0 place-items-center rounded-full transition-[background-color,box-shadow,color] duration-200',
                ticked
                  ? 'bg-ok/18 text-ok'
                  : 'text-transparent shadow-[inset_0_0_0_1.5px_var(--color-text-3)] forced-colors:border',
              )}
            >
              <Icon
                icon={Tick02Icon}
                size={14}
                className={cn(
                  'transition-[opacity,scale] duration-200 ease-enter',
                  ticked ? 'scale-100 opacity-100' : 'scale-50 opacity-0',
                )}
              />
            </span>
            {label}
            <span className="sr-only">{ticked ? ', done' : ', to do'}</span>
          </button>
        </li>
      );
    })}
  </ol>
);
