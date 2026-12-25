import { ReactElement } from 'react';
import { CategoryPage } from '../components/platform/discover/CategoryPage/CategoryPage';
import { PlatformLayout } from '../components/platform/Shell/PlatformLayout';

export default function Category() {
  return <CategoryPage />;
}

Category.getLayout = function getLayout(page: ReactElement) {
  return <PlatformLayout>{page}</PlatformLayout>;
};
