'use client';

import { useLive } from '@/components/live/live-provider';

// Lights the headline from above. On air, the frame below it takes over.
export const Lamp = () => {
  const { status } = useLive();
  return <div aria-hidden="true" className="lamp" data-live={status === 'live' || undefined} />;
};
