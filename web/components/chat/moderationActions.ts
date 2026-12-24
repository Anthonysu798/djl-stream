export interface UserDetails {
  user: User;
  connectedClients: Client[];
  messages: Message[];
}

export interface Client {
  messageCount: number;
  userAgent: string;
  connectedAt: Date;
  geo: string;
  id: number;
}

export interface Message {
  id: string;
  timestamp: Date;
  user: null;
  body: string;
}

export interface User {
  id: string;
  displayName: string;
  displayColor: number;
  createdAt: Date;
  previousNames: string[];
  scopes: string[];
  isBot: boolean;
  authenticated: boolean;
  disabledAt?: string;
  // When they can write again. Missing unless they are timed out.
  timeoutUntil?: string;
}

// Calls behind the moderator's menu. Every one of them rejects when the server
// turned it down, so the interface can say so instead of pretending it worked.
async function post(path: string, accessToken: string, body: object) {
  const url = new URL(path, window.location.origin);
  url.searchParams.set('accessToken', accessToken);
  const response = await fetch(url.toString(), {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(body),
  });
  if (!response.ok) {
    throw new Error(`${path} responded with ${response.status}`);
  }
  const result = await response.json().catch(() => null);
  if (result?.success === false) {
    throw new Error(result.message || `${path} was refused`);
  }
}

export const setMessageVisibility = (id: string, visible: boolean, accessToken: string) =>
  post('/api/chat/messagevisibility', accessToken, { idArray: [id], visible });

export const banUser = (userId: string, accessToken: string) =>
  post('/api/chat/users/setenabled', accessToken, { userId, enabled: false });

// 0 minutes ends a timeout.
export const timeOutUser = (userId: string, minutes: number, accessToken: string) =>
  post('/api/chat/users/settimeout', accessToken, { userId, minutes });

async function get(path: string, accessToken: string) {
  const response = await fetch(`${path}?accessToken=${accessToken}`);
  if (!response.ok) throw new Error(`${path} responded with ${response.status}`);
  return response.json();
}

// When somebody can write again. Undefined unless they are timed out.
export const getUserTimeout = async (
  userId: string,
  accessToken: string,
): Promise<string | undefined> =>
  (await get(`/api/moderation/chat/user/${userId}/timeout`, accessToken)).timeoutUntil;

export async function getUserDetails(userId: string, accessToken: string): Promise<UserDetails> {
  const details = await get(`/api/moderation/chat/user/${userId}`, accessToken);
  if (!details?.user) throw new Error('no user details');
  return {
    ...details,
    connectedClients: details.connectedClients ?? [],
    messages: details.messages ?? [],
  };
}
