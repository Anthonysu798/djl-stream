import { FC, useEffect, useState } from 'react';
import { ChannelPerson } from '../../../interfaces/platform';
import { platformApi } from '../../../services/platform-api';
import { Localization } from '../../../types/localization';
import { useTranslation } from '../../../utils/useTranslation';
import { Panel } from '../../admin/ui/AdminPage';
import { PersonRow } from './PersonRow';
import { useFormats } from './useFormats';
import styles from './LatestFollowers.module.scss';

const { Creator } = Localization.Platform;

const SHOWN = 5;

// Who followed last. followerCount says when to look again.
export const LatestFollowers: FC<{ followerCount: number }> = ({ followerCount }) => {
  const { t } = useTranslation();
  const formats = useFormats();
  const [people, setPeople] = useState<ChannelPerson[] | null>(null);

  useEffect(() => {
    let isCurrent = true;
    platformApi
      .getCreatorFollowers({ limit: SHOWN })
      .then(answer => isCurrent && setPeople(answer.people))
      .catch(() => undefined);
    return () => {
      isCurrent = false;
    };
  }, [followerCount]);

  if (!people) return null;
  return (
    <Panel title={t(Creator.latestFollowers)} flush={people.length > 0}>
      {people.length === 0 ? (
        <p className={styles.nobody}>
          <strong>{t(Creator.noFollowers)}</strong> {t(Creator.noFollowersHint)}
        </p>
      ) : (
        <ul className={styles.list}>
          {people.map(person => (
            <PersonRow
              key={person.username}
              person={person}
              time={<time dateTime={person.since}>{formats.ago(person.since)}</time>}
            />
          ))}
        </ul>
      )}
    </Panel>
  );
};
