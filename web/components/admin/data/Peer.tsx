import { FC, ReactNode } from 'react';
import { SafeLink } from './SafeLink';
import { UserAvatar } from './UserAvatar';
import styles from './Peer.module.scss';

export type PeerProps = {
  name: string;
  href?: string;
  image?: string;
  // The address or handle under the name.
  detail?: ReactNode;
};

// Someone, or some server, elsewhere on the network.
export const Peer: FC<PeerProps> = ({ name, href, image, detail }) => (
  <span className={styles.peer}>
    <UserAvatar name={name} image={image} size="md" />
    <span className={styles.text}>
      <span className={styles.name}>
        <SafeLink href={href}>{name}</SafeLink>
      </span>
      {detail && <span className={styles.detail}>{detail}</span>}
    </span>
  </span>
);
