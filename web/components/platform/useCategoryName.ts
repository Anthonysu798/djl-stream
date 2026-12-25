import { useCallback } from 'react';
import { Category } from '../../interfaces/platform';
import translation from '../../i18n/en/translation.json';
import { Localization } from '../../types/localization';
import { useTranslation } from '../../utils/useTranslation';

const { Categories } = Localization.Platform.Discover;

type Named = Pick<Category, 'slug' | 'name'>;

// Whether it is one of the categories that every new server has, still under
// the name it came with.
const isOurs = ({ slug, name }: Named) =>
  Object.hasOwn(Categories, slug) &&
  translation.Platform.Discover.Categories[slug as keyof typeof Categories] === name;

// Names a category in the language of the visitor. The ones that an operator
// added or renamed keep the name they were given.
export const useCategoryName = () => {
  const { t } = useTranslation();
  return useCallback(
    (category: Named): string =>
      isOurs(category) ? t(Categories[category.slug as keyof typeof Categories]) : category.name,
    [t],
  );
};
