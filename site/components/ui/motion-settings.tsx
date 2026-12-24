'use client';

import { MotionConfig } from 'motion/react';
import type { ReactNode } from 'react';

// Whoever asked for less motion gets fades, and nothing that moves.
export const MotionSettings = ({ children }: { children: ReactNode }) => (
  <MotionConfig reducedMotion="user">{children}</MotionConfig>
);
