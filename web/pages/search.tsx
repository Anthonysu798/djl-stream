import { ReactElement } from 'react';
import { SearchPage } from '../components/platform/discover/SearchPage/SearchPage';
import { PlatformLayout } from '../components/platform/Shell/PlatformLayout';

export default function Search() {
  return <SearchPage />;
}

Search.getLayout = function getLayout(page: ReactElement) {
  return <PlatformLayout>{page}</PlatformLayout>;
};
