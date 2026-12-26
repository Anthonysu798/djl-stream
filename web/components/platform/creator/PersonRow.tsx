import { FC, ReactNode } from 'react';
import { ChannelPerson } from '../../../interfaces/platform';
import { Avatar } from '../Avatar/Avatar';
import { LevelBadge } from '../LevelBadge/LevelBadge';
import { ChannelLink } from '../links';
import styles from './PersonRow.module.scss';

export type PersonRowProps = {
  person: ChannelPerson;
  // A second line: the reason of a ban.
  note?: ReactNode;
  // At the end: since when or until when.
  time?: ReactNode;
  action?: ReactNode;
};

// Somebody of the community, as an entry of a list.
export const PersonRow: FC<PersonRowProps> = ({ person, note, time, action }) => (
  <li className={styles.row}>
    <Avatar name={person.username} src={person.avatarUrl} size={32} />
    <div className={styles.who}>
      <span className={styles.name}>
        <ChannelLink handle={person.username}>{person.username}</ChannelLink>
        <LevelBadge level={person.level} />
      </span>
      {note && <span className={styles.note}>{note}</span>}
    </div>
    {time && <span className={styles.time}>{time}</span>}
    {action}
  </li>
);
