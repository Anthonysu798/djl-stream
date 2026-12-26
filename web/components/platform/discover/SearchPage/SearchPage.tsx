import { FC } from 'react';
import { useRouter } from 'next/router';
import { platformApi } from '../../../../services/platform-api';
import { Localization } from '../../../../types/localization';
import { useAddressReady } from '../../../../utils/useAddressReady';
import { useTranslation } from '../../../../utils/useTranslation';
import { Button } from '../../Button/Button';
import { PageHead } from '../../info/PageHead';
import { useCategoryName } from '../../useCategoryName';
import { searchable } from '../BrowsePage/languageOptions';
import { CategoryTiles } from '../CategoryTiles/CategoryTiles';
import { ChannelRows } from '../ChannelRows/ChannelRows';
import { LoadFailed, Notice } from '../Notice/Notice';
import { Section } from '../Section/Section';
import { StreamGrid, StreamGridSkeleton } from '../StreamCard/StreamGrid';
import { useLoaded } from '../useLoaded';
import styles from './SearchPage.module.scss';

const { Discover, Shell } = Localization.Platform;

const FEWEST_CHARACTERS = 2;

const Results: FC<{ words: string }> = ({ words }) => {
  const { t } = useTranslation();
  const { data, error, retry } = useLoaded(`search:${words.toLowerCase()}`, () =>
    platformApi.searchPlatform({ q: words }),
  );
  // The server knows the categories by the names they are stored with. The visitor
  // sees them in another language, and looks for what is on the page.
  const all = useLoaded('categories', platformApi.getCategories);
  const categoryName = useCategoryName();
  if (error) return <LoadFailed error={error} retry={retry} />;
  if (!data || !(all.data || all.error)) {
    return (
      <>
        <h1 className={styles.title}>{t(Discover.resultsFor, { query: words })}</h1>
        <StreamGridSkeleton count={4} />
      </>
    );
  }

  const found = new Set(data.categories.map(({ slug }) => slug));
  const wanted = searchable(words);
  const byName = (all.data ?? []).filter(
    category => !found.has(category.slug) && searchable(categoryName(category)).includes(wanted),
  );
  const categories = [...data.categories, ...byName];
  const live = data.channels.filter(({ isLive }) => isLive);
  const others = data.channels.filter(({ isLive }) => !isLive);
  if (data.channels.length + categories.length === 0) {
    return (
      <Notice
        as="h1"
        title={t(Discover.noResults, { query: words })}
        actions={<Button href="/browse">{t(Shell.browse)}</Button>}
      >
        {t(Discover.noResultsText)}
      </Notice>
    );
  }
  return (
    <>
      <h1 className={styles.title}>{t(Discover.resultsFor, { query: words })}</h1>
      {live.length > 0 && (
        <Section title={t(Discover.liveNow)}>
          <StreamGrid channels={live} />
        </Section>
      )}
      {categories.length > 0 && (
        <Section title={t(Discover.categories)}>
          <CategoryTiles categories={categories} />
        </Section>
      )}
      {others.length > 0 && (
        <Section title={t(live.length > 0 ? Shell.offline : Shell.channels)}>
          <ChannelRows channels={others} />
        </Section>
      )}
    </>
  );
};

export const SearchPage: FC = () => {
  const { t } = useTranslation();
  const { query } = useRouter();
  const isReady = useAddressReady();
  const words = (Array.isArray(query.q) ? query.q[0] : (query.q ?? '')).trim();
  // The same way the server counts them.
  const isLongEnough = Array.from(words).length >= FEWEST_CHARACTERS;

  return (
    <>
      <PageHead title={isLongEnough ? t(Discover.resultsFor, { query: words }) : t(Shell.search)} />
      {isReady && isLongEnough && <Results key={words} words={words} />}
      {isReady && !isLongEnough && (
        <Notice as="h1" title={t(Discover.tooShort)}>
          {t(Discover.tooShortText)}
        </Notice>
      )}
    </>
  );
};
