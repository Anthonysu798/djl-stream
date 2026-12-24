export type AuthorizeRequest = {
  clientId: string;
  redirectUri: string;
  codeChallenge: string;
  state: string;
  me: string;
  // The website that asks, as a person would recognize it.
  site: string;
};

const webUrl = (value: string): URL | null => {
  try {
    const url = new URL(value);
    return ['http:', 'https:'].includes(url.protocol) ? url : null;
  } catch {
    return null;
  }
};

// Reads the request another website sent the admin here with. Null when it is
// not one that could be approved; the server checks it again.
export function readAuthorizeRequest(search: string): AuthorizeRequest | null {
  const query = new URLSearchParams(search);
  const get = (name: string) => query.get(name) ?? '';
  const client = webUrl(get('client_id'));
  const redirect = webUrl(get('redirect_uri'));
  if (!client || !redirect || client.hostname !== redirect.hostname) return null;
  if (!get('code_challenge') || !get('state')) return null;
  return {
    clientId: get('client_id'),
    redirectUri: get('redirect_uri'),
    codeChallenge: get('code_challenge'),
    state: get('state'),
    me: get('me'),
    site: client.host,
  };
}
