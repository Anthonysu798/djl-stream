import { FC } from 'react';
import Link from 'next/link';
import { Localization } from '../../../types/localization';
import { useTranslation } from '../../../utils/useTranslation';
import { Button } from '../Button/Button';
import { HELP_TOPICS, HelpArticle, HelpBlock, articleBySlug } from './articles';
import { StillStuck } from './StillStuck';
import styles from './Help.module.scss';

const { Info, Shell } = Localization.Platform;

const Block: FC<{ block: HelpBlock }> = ({ block }) => {
  const { t } = useTranslation();
  if (typeof block === 'string') return <p>{t(block)}</p>;
  if ('steps' in block) {
    return (
      <ol className={styles.steps}>
        {block.steps.map(step => (
          <li key={step}>{t(step)}</li>
        ))}
      </ol>
    );
  }
  return (
    <ul className={styles.points}>
      {block.list.map(point => (
        <li key={point}>{t(point)}</li>
      ))}
    </ul>
  );
};

export const HelpArticlePage: FC<{ article: HelpArticle }> = ({ article }) => {
  const { t } = useTranslation();
  const topic = HELP_TOPICS.find(({ topic: name }) => name === article.topic);
  return (
    <div className={styles.page}>
      <div className={styles.columns}>
        <article className={styles.article}>
          <p className={styles.trail}>
            <Link href="/help">{t(Shell.help)}</Link>
            <span aria-hidden="true">/</span>
            <span>{t(topic.title)}</span>
          </p>
          <h1>{t(article.title)}</h1>
          {article.body.map((block, index) => (
            // The blocks of an article never change places.
            // eslint-disable-next-line react/no-array-index-key
            <Block key={index} block={block} />
          ))}
          {article.action && (
            <Button href={article.action.href} className={styles.action}>
              {t(article.action.label)}
            </Button>
          )}
        </article>
        <aside className={styles.aside} aria-labelledby="related">
          <h2 id="related">{t(Info.related)}</h2>
          <ul>
            {article.related.map(articleBySlug).map(related => (
              <li key={related.slug}>
                <Link href={`/help/${related.slug}`}>{t(related.title)}</Link>
              </li>
            ))}
          </ul>
        </aside>
      </div>
      <StillStuck />
    </div>
  );
};
