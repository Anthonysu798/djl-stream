import { User } from '../../../types/chat';

// The username of somebody who chats under another name, which can be that of
// somebody else.
export const otherUsernameOf = ({ displayName, account }: User): string | undefined =>
  account && account.username !== displayName ? account.username : undefined;

// Who this is, for a question or an answer about them.
export const nameOf = (user: User): string => {
  const username = otherUsernameOf(user);
  return username ? `${user.displayName} (${username})` : user.displayName;
};
