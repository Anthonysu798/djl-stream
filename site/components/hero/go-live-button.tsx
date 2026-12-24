'use client';

import { useLive } from '@/components/live/live-provider';
import { Button } from '@/components/ui/button';

export const GoLiveButton = () => {
  const { status, goLive, end } = useLive();
  const live = status === 'live';
  return (
    <Button
      size="lg"
      variant="secondary"
      onClick={() => {
        if (live) {
          end();
          return;
        }
        document.getElementById('stage')?.scrollIntoView({ block: 'nearest' });
        void goLive('camera');
      }}
    >
      {live ? 'End stream' : 'Go live on this page'}
    </Button>
  );
};
