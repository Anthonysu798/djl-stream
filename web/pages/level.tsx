import { ReactElement } from 'react';
import { LevelPage } from '../components/platform/account/level/LevelPage';
import { PlatformLayout } from '../components/platform/Shell/PlatformLayout';

export default function Level() {
  return <LevelPage />;
}

Level.getLayout = function getLayout(page: ReactElement) {
  return <PlatformLayout>{page}</PlatformLayout>;
};
