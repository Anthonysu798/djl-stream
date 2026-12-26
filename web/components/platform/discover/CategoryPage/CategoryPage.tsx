import { FC } from 'react';
import cn from 'classnames';
import { platformApi } from '../../../../services/platform-api';
import { Localization } from '../../../../types/localization';
import { useTranslation } from '../../../../utils/useTranslation';
import { Button } from '../../Button/Button';
import { PageHead } from '../../info/PageHead';
import { useAddressName } from '../../links';
import { useCategoryName } from '../../useCategoryName';
import { useNumbers } from '../../useNumbers';
import { CategoryCover } from '../CategoryCover/CategoryCover';
import { ChannelPages } from '../ChannelPages/ChannelPages';
import { LoadFailed, Notice } from '../Notice/Notice';
import { StreamGridSkeleton } from '../StreamCard/StreamGrid';
import { useChannelPages } from '../useChannelPages';
import { useFirstStep } from '../useFirstStep';
import { useLoaded } from '../useLoaded';
import styles from './CategoryPage.module.scss';

const { Discover, Shell } = Localization.Platform;

export const CategoryPage: FC = () => {
  const { t } = useTranslation();
  const numbers = useNumbers();
  const categoryName = useCategoryName();
  const slug = useAddressName();
  const step = useFirstStep();
  const { data, error, retry } = useLoaded('categories', platformApi.getCategories, 60_000);
  const category = data?.find(entry => entry.slug === slug);
  const pages = useChannelPages(category ? { category: slug, sort: 'viewers' } : null);

  if (error) {
    return (
      <>
        <PageHead title={t(Discover.categories)} />
        <LoadFailed error={error} retry={retry} />
      </>
    );
  }
  if (slug && data && !category) {
    return (
      <>
        <PageHead title={t(Discover.categoryNotFound)} />
        <Notice
          as="h1"
          picture={slug}
          title={t(Discover.categoryNotFound)}
          actions={<Button href="/browse">{t(Discover.allCategories)}</Button>}
        >
          {t(Discover.categoryNotFoundText)}
        </Notice>
      </>
    );
  }

  if (!category) {
    return (
      <>
        <PageHead title={t(Discover.categories)} />
        <div className={styles.head} aria-hidden="true">
          {slug ? (
            <CategoryCover slug={slug} className={styles.cover} />
          ) : (
            <span className={cn(styles.cover, styles.blank)} />
          )}
          <div>
            <span className={cn(styles.line, styles.blank)} />
            <span className={cn(styles.line, styles.blank)} />
          </div>
        </div>
        <StreamGridSkeleton />
      </>
    );
  }

  const name = categoryName(category);
  // Nothing else than the list below says, once it is there: the category was counted
  // at another moment.
  const channels = pages.channels ? pages.total : category.channels;
  const seen = (pages.channels ?? []).reduce((sum, channel) => sum + channel.viewers, 0);
  const viewers = Math.max(category.viewers, seen);
  return (
    <>
      <PageHead title={name} />
      <header className={styles.head}>
        <CategoryCover slug={slug} className={styles.cover} />
        <div>
          <h1>{name}</h1>
          <p>
            <span>
              {t(viewers === 1 ? Shell.viewers_one : Shell.viewers, {
                count: numbers.exact(viewers),
              })}
            </span>
            <span>
              {t(channels === 1 ? Discover.channelCount_one : Discover.channelCount, {
                count: numbers.exact(channels),
              })}
            </span>
          </p>
        </div>
      </header>
      <ChannelPages
        pages={pages}
        hideCategory
        expected={category.channels}
        empty={{
          title: t(Discover.categoryEmpty, { category: name }),
          text: t(step.guestText ?? Discover.categoryEmptyText),
          action: (
            <>
              <Button href={step.href}>{t(step.label)}</Button>
              <Button href="/browse" variant="quiet">
                {t(Discover.allCategories)}
              </Button>
            </>
          ),
        }}
      />
    </>
  );
};
