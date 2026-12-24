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

export async function getUserDetails(userId: string, accessToken: string): Promise<UserDetails> {
  const response = await fetch(`/api/moderation/chat/user/${userId}?accessToken=${accessToken}`);
  const details = await response.json();
  if (!response.ok || !details?.user) {
    throw new Error(details?.message || `User details responded with ${response.status}`);
  }
  return {
    ...details,
    connectedClients: details.connectedClients ?? [],
    messages: details.messages ?? [],
  };
}
