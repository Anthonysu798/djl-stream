import { FC, FormEvent, useDeferredValue, useEffect, useState } from 'react';
import Link from 'next/link';
import { useRouter } from 'next/router';
import { Search01Icon } from '@hugeicons/core-free-icons';
import { Localization } from '../../../types/localization';
import { useTranslation } from '../../../utils/useTranslation';
import { Icon } from '../../ui/Icon/Icon';
import { useNumbers } from '../useNumbers';
import { HELP_ARTICLES, HELP_TOPICS, TOP_ARTICLES, articleBySlug, leadOf } from './articles';
import { searchArticles } from './searchArticles';
import { StillStuck } from './StillStuck';
import styles from './Help.module.scss';

const { Info } = Localization.Platform;

// How long somebody stops typing before the address remembers the search.
// Browsers refuse an address that changes with every key.
const REMEMBER_AFTER = 400;

// Keeps the search in the address, so that it is still there on the way back
// from an article. The search of the site already uses "q".
const useSearch = () => {
  const router = useRouter();
  const asked = typeof router.query.find === 'string' ? router.query.find : '';
  const [typed, setTyped] = useState<string | null>(null);
  const query = typed ?? asked;

  useEffect(() => {
    if (typed === null || typed === asked) return undefined;
    const timer = setTimeout(() => {
      router.replace(typed ? { query: { find: typed } } : { query: {} }, undefined, {
        shallow: true,
        scroll: false,
      });
    }, REMEMBER_AFTER);
    return () => clearTimeout(timer);
  }, [typed, asked, router]);

  return [query, setTyped] as const;
};

// On a phone the keyboard covers the results until it is told to go.
const hideKeyboard = (event: FormEvent<HTMLFormElement>) => {
  event.preventDefault();
  if (window.matchMedia('(pointer: coarse)').matches)
    event.currentTarget.querySelector('input').blur();
};

const SearchResults: FC<{ query: string }> = ({ query }) => {
  const { t } = useTranslation();
  const { exact } = useNumbers();
  const found = searchArticles(query, t);
  const count = found.length;
  const summary =
    count === 0
      ? t(Info.noResults)
      : t(count === 1 ? Info.results_one : Info.results, { count: exact(count) });
  return (
    <section className={styles.results}>
      <p role="status" className={styles.count}>
        {summary}
      </p>
      <ul>
        {found.map(({ article, title, excerpt }) => (
          <li key={article.slug}>
            <Link href={`/help/${article.slug}`}>
              <strong>{title}</strong>
              <span>{excerpt}</span>
            </Link>
          </li>
        ))}
      </ul>
    </section>
  );
};

const Topics: FC = () => {
  const { t } = useTranslation();
  return (
    <>
      <section className={styles.top}>
        <h2>{t(Info.topArticles)}</h2>
        <ul>
          {TOP_ARTICLES.map(articleBySlug).map(article => (
            <li key={article.slug}>
              <Link href={`/help/${article.slug}`}>
                <strong>{t(article.title)}</strong>
                <span>{t(leadOf(article))}</span>
              </Link>
            </li>
          ))}
        </ul>
      </section>
      <div className={styles.topics}>
        {HELP_TOPICS.map(({ topic, title }) => (
          <section key={topic}>
            <h2>{t(title)}</h2>
            <ul>
              {HELP_ARTICLES.filter(article => article.topic === topic).map(article => (
                <li key={article.slug}>
                  <Link href={`/help/${article.slug}`}>{t(article.title)}</Link>
                </li>
              ))}
            </ul>
          </section>
        ))}
      </div>
    </>
  );
};

export const HelpHome: FC = () => {
  const { t } = useTranslation();
  const [query, setQuery] = useSearch();
  // Typing stays fast while the results follow.
  const searched = useDeferredValue(query);
  return (
    <div className={styles.home}>
      <header className={styles.head}>
        <h1>{t(Info.helpTitle)}</h1>
        <form role="search" className={styles.search} onSubmit={hideKeyboard}>
          <Icon icon={Search01Icon} size={20} />
          <input
            type="search"
            enterKeyHint="search"
            autoComplete="off"
            aria-label={t(Info.searchLabel)}
            placeholder={t(Info.searchLabel)}
            value={query}
            onChange={event => setQuery(event.target.value)}
          />
        </form>
      </header>
      {searched.trim() ? <SearchResults query={searched} /> : <Topics />}
      <StillStuck />
    </div>
  );
};
