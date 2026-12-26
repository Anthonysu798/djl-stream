import { FC } from 'react';
import { Broadcast } from '../../../interfaces/platform';
import { Localization } from '../../../types/localization';
import { useTranslation } from '../../../utils/useTranslation';
import { useFormats } from '../creator/useFormats';
import { Notice } from '../discover/Notice/Notice';
import { CategoryLink } from '../links';
import { useCategoryName } from '../useCategoryName';
import { useNumbers } from '../useNumbers';
import styles from './PastStreams.module.scss';

const { Channel } = Localization.Platform;

const minutesOf = ({ startedAt, endedAt }: Broadcast) =>
  Math.max(1, Math.round((new Date(endedAt).getTime() - new Date(startedAt).getTime()) / 60_000));

export type PastStreamsProps = {
  name: string;
  broadcasts: Broadcast[];
};

// A log, not a library: there is nothing to play, so nothing looks like it.
export const PastStreams: FC<PastStreamsProps> = ({ name, broadcasts }) => {
  const { t } = useTranslation();
  const formats = useFormats();
  const numbers = useNumbers();
  const categoryName = useCategoryName();
  const ended = broadcasts.filter(({ endedAt }) => endedAt);

  if (!ended.length) {
    return <Notice title={t(Channel.noPast)}>{t(Channel.noPastText, { name })}</Notice>;
  }

  return (
    <div className={styles.past}>
      <p className={styles.note}>{t(Channel.pastNote)}</p>
      <ol>
        {ended.map(broadcast => (
          <li key={broadcast.id}>
            <time dateTime={broadcast.startedAt}>{formats.date(broadcast.startedAt)}</time>
            <div className={styles.what}>
              <h3>
                <bdi>{broadcast.title || t(Channel.untitled)}</bdi>
              </h3>
              {broadcast.category && (
                <CategoryLink slug={broadcast.category.slug}>
                  {categoryName(broadcast.category)}
                </CategoryLink>
              )}
            </div>
            <div className={styles.numbers}>
              <span>{formats.minutes(minutesOf(broadcast))}</span>
              <span>
                {t(
                  broadcast.averageViewers === 1
                    ? Channel.averageViewers_one
                    : Channel.averageViewers,
                  { count: numbers.exact(broadcast.averageViewers) },
                )}
              </span>
            </div>
          </li>
        ))}
      </ol>
    </div>
  );
};
