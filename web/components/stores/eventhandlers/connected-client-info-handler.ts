import { ConnectedClientInfoEvent } from '../../../interfaces/socket-events';
import { timeoutEnd } from '../../../utils/chatTimeout';

export function handleConnectedClientInfoMessage(
  message: ConnectedClientInfoEvent,
  setChatAuthenticated: (boolean) => void,
  setCurrentUser: (CurrentUser) => void,
  setChatTimeoutEnd: (end: number | null) => void,
) {
  const { user, timeoutUntil, timestamp } = message;
  const { id, displayName, displayColor, scopes, authenticated } = user;
  setChatAuthenticated(authenticated);
  // The server just sent this, so its time tells how wrong the clock here is.
  setChatTimeoutEnd(timeoutEnd(timeoutUntil, new Date(timestamp).getTime() - Date.now()));

  setCurrentUser({
    id: id.toString(),
    displayName,
    displayColor,
    isModerator: scopes?.includes('MODERATOR'),
  });
}
