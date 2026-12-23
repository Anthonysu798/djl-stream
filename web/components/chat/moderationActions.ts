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
