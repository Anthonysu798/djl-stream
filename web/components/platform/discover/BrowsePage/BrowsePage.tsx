import { FC, useMemo } from 'react';
import { useRouter } from 'next/router';
import { Select } from 'antd';
import { languageOf } from '../../../../i18n/languages';
import { platformApi } from '../../../../services/platform-api';
import { Localization } from '../../../../types/localization';
import { useSelectedLanguage } from '../../../../utils/i18n';
import { useAddressReady } from '../../../../utils/useAddressReady';
import { useTranslation } from '../../../../utils/useTranslation';
import SegmentedControl from '../../../arc/segmented-control/segmented-control';
import { Button } from '../../Button/Button';
import { useNumbers } from '../../useNumbers';
import { CategoryTiles, CategoryTilesSkeleton } from '../CategoryTiles/CategoryTiles';
import { ChannelPages } from '../ChannelPages/ChannelPages';
import { LoadFailed } from '../Notice/Notice';
import { ChannelFilter, useChannelPages } from '../useChannelPages';
import { useFirstStep } from '../useFirstStep';
import { useLoaded } from '../useLoaded';
import { languageOptions, searchable } from './languageOptions';
import styles from './BrowsePage.module.scss';

const { Discover, Shell } = Localization.Platform;

type Tab = 'categories' | 'live';

const one = (value: string | string[] | undefined) => (Array.isArray(value) ? value[0] : value);

// What is chosen stands in the address, so that "back" and a shared link work.
const useBrowseAddress = () => {
  const { query, push } = useRouter();
  const isReady = useAddressReady();
  const tab: Tab = one(query.tab) === 'live' ? 'live' : 'categories';
  const language = languageOf(one(query.language))?.code;
  const sort: ChannelFilter['sort'] = one(query.sort) === 'recent' ? 'recent' : 'viewers';

  const change = (next: { tab?: Tab; language?: string; sort?: ChannelFilter['sort'] }) => {
    const { tab: to, language: only, sort: by } = { tab, language, sort, ...next };
    push(
      {
        pathname: '/browse',
        query: {
          ...(to === 'live' && { tab: to }),
          ...(to === 'live' && only && { language: only }),
          ...(to === 'live' && by === 'recent' && { sort: by }),
        },
      },
      undefined,
      { shallow: true, scroll: false },
    );
  };
  return { isReady, tab, language, sort, change };
};

const CategoryList: FC = () => {
  const { data, error, retry } = useLoaded('categories', platformApi.getCategories, 60_000);
  if (error) return <LoadFailed error={error} retry={retry} />;
  return data ? <CategoryTiles categories={data} /> : <CategoryTilesSkeleton count={16} />;
};

type LiveListProps = Pick<ReturnType<typeof useBrowseAddress>, 'language' | 'sort' | 'change'>;

const LiveList: FC<LiveListProps> = ({ language, sort, change }) => {
  const { t } = useTranslation();
  const step = useFirstStep();
  const numbers = useNumbers();
  const pages = useChannelPages({ language, sort });
  const { lang } = useSelectedLanguage();
  const languages = useMemo(
    () => [{ value: '', label: t(Discover.allLanguages), search: '' }, ...languageOptions(lang)],
    [t, lang],
  );

  return (
    <>
      <div className={styles.filters}>
        <Select
          className={styles.language}
          value={language ?? ''}
          options={languages}
          showSearch={{
            filterOption: (words, option) => option.search.includes(searchable(words)),
          }}
          onChange={value => change({ language: value || undefined })}
          aria-label={t(Shell.language)}
        />
        <Select
          className={styles.sort}
          value={sort}
          options={[
            { value: 'viewers', label: t(Discover.mostViewers) },
            { value: 'recent', label: t(Discover.newestFirst) },
          ]}
          onChange={value => change({ sort: value })}
          aria-label={t(Discover.sortBy)}
        />
        {(language || sort !== 'viewers') && (
          <Button
            variant="quiet"
            size="small"
            className={styles.clear}
            onClick={() => change({ language: undefined, sort: 'viewers' })}
          >
            {t(Discover.clearFilters)}
          </Button>
        )}
        <span className={styles.count} role="status">
          {pages.channels &&
            t(pages.total === 1 ? Discover.channelCount_one : Discover.channelCount, {
              count: numbers.exact(pages.total),
            })}
        </span>
      </div>
      <ChannelPages
        pages={pages}
        empty={
          language
            ? {
                title: t(Discover.noMatches),
                text: t(Discover.noMatchesText),
                action: (
                  <Button onClick={() => change({ language: undefined })}>
                    {t(Discover.allLanguages)}
                  </Button>
                ),
              }
            : {
                title: t(Discover.nobodyLive),
                text: step.guestText && t(step.guestText),
                action: <Button href={step.href}>{t(step.label)}</Button>,
              }
        }
      />
    </>
  );
};

export const BrowsePage: FC = () => {
  const { t } = useTranslation();
  const { isReady, tab, language, sort, change } = useBrowseAddress();
  return (
    <>
      <h1 className={styles.title}>{t(Shell.browse)}</h1>
      <SegmentedControl
        className={styles.tabs}
        label={t(Shell.browse)}
        // None until the address is known, or the choice would slide over on arrival.
        value={isReady ? tab : ''}
        options={[
          { value: 'categories', label: t(Discover.categories) },
          { value: 'live', label: t(Shell.recommended) },
        ]}
        onValueChange={value => change({ tab: value as Tab })}
      />
      {isReady && tab === 'categories' && <CategoryList />}
      {isReady && tab === 'live' && <LiveList language={language} sort={sort} change={change} />}
      {!isReady && <CategoryTilesSkeleton count={16} />}
    </>
  );
};
