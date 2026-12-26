import { deviceOf } from '../components/platform/account/deviceOf';
import { lastDays, nextDay } from '../components/platform/account/level/days';
import { parseLink } from '../components/platform/account/linkPlatform';
import { safeNext, withNext } from '../components/platform/account/nextPath';
import { passwordStrength } from '../components/platform/account/passwordStrength';
import { clampCrop, cropArea } from '../components/platform/account/pictures/pictures';
import {
  searchLanguages,
  suggestedLanguages,
} from '../components/platform/account/searchLanguages';
import { LANGUAGES } from '../i18n/languages';
import { Localization } from '../types/localization';

const { Account } = Localization.Platform;

describe('where to go after signing in', () => {
  test.each([
    ['/settings/', '/settings/'],
    ['/hana?tab=about#bio', '/hana?tab=about#bio'],
    ['/browse/../following/', '/following/'],
  ])('follows a path on this site: %s', (next, expected) => {
    expect(safeNext(next)).toBe(expected);
  });

  test.each([
    'https://evil.com',
    '//evil.com',
    '///evil.com',
    '/\\evil.com',
    '\\\\evil.com',
    '/\t/evil.com',
    '/\n/evil.com',
    '/.//evil.com',
    '/x/..//evil.com',
    '/%2e//evil.com',
    'javascript:alert(1)',
    ' javascript:alert(1)',
    'data:text/html,hi',
    'evil.com',
    '',
    undefined,
    ['/a', '/b'],
  ])('goes home instead of to %p', next => {
    expect(safeNext(next)).toBe('/');
  });

  it('does not come back to a page for signing in, but to where that leads', () => {
    expect(safeNext('/signin/?next=/signin/')).toBe('/');
    expect(safeNext('/signinfan')).toBe('/signinfan');
    expect(safeNext('/signup/?next=%2Fhana%2F')).toBe('/hana/');
    expect(safeNext('/reset?next=%2Fforgot%3Fnext%3D%252Fhana')).toBe('/hana');
    expect(safeNext('/signin?next=//evil.com')).toBe('/');
    expect(safeNext('/signin?next=%2F%2Fevil.com')).toBe('/');
  });

  it('comes back to the page for the code, which does not lead to itself', () => {
    expect(withNext('/signin', '/verify/?next=/hana')).toBe(
      '/signin?next=%2Fverify%2F%3Fnext%3D%2Fhana',
    );
    expect(safeNext('/verify/?next=/hana', '/verify')).toBe('/hana');
    expect(safeNext('/verify/', '/verify')).toBe('/');
    expect(withNext('/verify', '/verify/?next=/hana')).toBe('/verify?next=%2Fhana');
  });

  it('hands the way back on', () => {
    expect(withNext('/signin', '/hana?a=1&b=2')).toBe('/signin?next=%2Fhana%3Fa%3D1%26b%3D2');
    expect(withNext('/signin', '/')).toBe('/signin');
    expect(withNext('/signup', '//evil.com')).toBe('/signup');
  });
});

describe('password strength', () => {
  test.each([
    ['', 0, undefined],
    ['short', 1, Account.missingLength],
    ['password1', 1, Account.missingVariety],
    ['abcdefgh1234', 1, Account.missingVariety],
    ['aaaaaaaaaaaa', 1, Account.missingVariety],
    ['x'.repeat(40) + 'abcde'.repeat(8), 1, Account.tooLong],
    ['plumtree', 2, Account.missingMore],
    ['plumtreecow', 3, undefined],
    ['lamp-over-the-decks', 4, undefined],
  ])('rates %p as %i', (password, step, missing) => {
    expect(passwordStrength(password)).toEqual({ step, missing });
  });

  it('refuses the username and the email address', () => {
    const personal = ['nightowl_dj', 'mara.costa@example.com'];
    expect(passwordStrength('NightOwl_DJ1', personal).missing).toBe(Account.missingPersonal);
    expect(passwordStrength('mara.costa!', personal).missing).toBe(Account.missingPersonal);
    expect(passwordStrength('river mara otter', personal).step).toBe(4);
  });
});

describe('the list of languages', () => {
  const codes = (text: string) => searchLanguages(text).map(({ code }) => code);

  it('finds a language by either name, without accents and capitals', () => {
    expect(codes('turkce')).toEqual(['tr']);
    expect(codes('TÜRKÇE')).toEqual(['tr']);
    expect(codes('german')).toEqual(['de']);
    expect(codes('tieng viet')).toEqual(['vi']);
    expect(codes('العرب')).toEqual(['ar']);
    expect(codes('日本')).toEqual(['ja']);
    expect(codes('brasil')).toEqual(['pt-BR']);
  });

  it('puts names that begin with the text first', () => {
    expect(codes('ar').slice(0, 2)).toEqual(['ar', 'hy']);
  });

  it('shows all of them for an empty search, and none for nonsense', () => {
    expect(codes('  ')).toHaveLength(LANGUAGES.length);
    expect(codes('qqqq')).toEqual([]);
  });

  it('suggests the current one and what the browser asks for, once each', () => {
    const suggested = (current: string) =>
      suggestedLanguages(current, ['de-AT', 'de', 'pt-BR', 'xx']).map(({ code }) => code);
    expect(suggested('ar')).toEqual(['ar', 'de', 'pt-BR']);
    expect(suggested('pt-BR')).toEqual(['pt-BR', 'de']);
  });
});

describe('links on a profile', () => {
  it('knows the site and adds what people leave out', () => {
    expect(parseLink('www.youtube.com/@anna')).toEqual({
      platform: 'youtube',
      url: 'https://www.youtube.com/@anna',
    });
    expect(parseLink('https://open.spotify.com/x').platform).toBe('spotify');
    expect(parseLink('http://anna.example/')).toEqual({
      platform: 'anna.example',
      url: 'http://anna.example/',
    });
    expect(parseLink('notyoutube.com').platform).toBe('notyoutube.com');
  });

  test.each([
    'javascript:alert(1)',
    'data:text/html,x',
    'mailto:anna@example.com',
    'not a link',
    'localhost',
    'https://user:secret@example.com',
    `https://example.com/${'a'.repeat(400)}`,
    '',
  ])('refuses %p', typed => {
    expect(parseLink(typed)).toBeNull();
  });
});

describe('cutting a picture', () => {
  const picture = { width: 1600, height: 1000 };

  it('takes the largest part of the right shape', () => {
    expect(cropArea(picture, 1, { x: 800, y: 500, zoom: 1 })).toEqual({
      left: 300,
      top: 0,
      width: 1000,
      height: 1000,
    });
    const banner = cropArea(picture, 3, { x: 800, y: 500, zoom: 1 });
    expect(banner.width).toBe(1600);
    expect(banner.height).toBeCloseTo(533.33, 1);
  });

  it('never leaves the picture', () => {
    expect(clampCrop(picture, 1, { x: -500, y: 5000, zoom: 2 })).toEqual({
      x: 250,
      y: 750,
      zoom: 2,
    });
  });
});

describe('devices and days', () => {
  it('names a browser in words', () => {
    expect(
      deviceOf(
        'Mozilla/5.0 (iPhone; CPU iPhone OS 19_1 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/19.1 Mobile/15E148 Safari/604.1',
      ),
    ).toEqual({ browser: 'Safari', system: 'iOS', kind: 'phone' });
    expect(deviceOf('')).toEqual({ kind: 'computer' });
  });

  it('counts days in UTC, like the server', () => {
    const now = Date.parse('2026-03-01T23:30:00Z');
    expect(lastDays(now)).toEqual([
      '2026-02-23',
      '2026-02-24',
      '2026-02-25',
      '2026-02-26',
      '2026-02-27',
      '2026-02-28',
      '2026-03-01',
    ]);
    expect(nextDay(now).toISOString()).toBe('2026-03-02T00:00:00.000Z');
  });
});
