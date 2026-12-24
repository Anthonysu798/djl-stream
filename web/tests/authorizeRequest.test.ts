import { readAuthorizeRequest } from '../utils/authorizeRequest';

const search = (changes: Record<string, string> = {}) =>
  `?${new URLSearchParams({
    client_id: 'https://forum.example/',
    redirect_uri: 'https://forum.example/callback',
    code_challenge: 'challenge',
    state: 'a&b',
    ...changes,
  })}`;

describe('readAuthorizeRequest', () => {
  test('names the website that asks', () => {
    expect(readAuthorizeRequest(search())).toMatchObject({ site: 'forum.example', state: 'a&b' });
  });

  test('shows lookalike letters for what they are', () => {
    const fake = 'https://f\u043Erum.example';
    expect(
      readAuthorizeRequest(search({ client_id: fake, redirect_uri: `${fake}/callback` })).site,
    ).toMatch(/^xn--/);
  });

  test.each([
    ['nothing', ''],
    ['another website to return to', search({ redirect_uri: 'https://other.example/' })],
    ['a script to return to', search({ redirect_uri: 'javascript:alert(1)' })],
    ['no challenge', search({ code_challenge: '' })],
    ['no state', search({ state: '' })],
  ])('refuses %s', (_, value) => {
    expect(readAuthorizeRequest(value)).toBeNull();
  });
});
