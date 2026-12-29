import fs from 'fs';
import path from 'path';
import { act, render, screen } from '@testing-library/react';
import {
  formatDateOnly,
  formatNumber,
  formatTimeSince,
  formatWhen,
} from '../components/admin/data/formatWhen';
import {
  ChatEventMessage,
  ChatEventType,
} from '../components/chat/ChatEventMessage/ChatEventMessage';
import { AntdProvider } from '../components/theme/AntdProvider';
import LoginPage from '../pages/admin/login';
import { showLanguage, withFallbackTranslations } from '../utils/i18n';
import { useTranslation } from '../utils/useTranslation';

jest.mock('next/router', () => ({ useRouter: () => ({ query: {}, isReady: true }) }));

const speak = (code: string) =>
  act(async () => {
    await showLanguage(code);
  });
afterEach(() => speak('en'));

describe('the admin on a page that runs from right to left', () => {
  test.each(['ar', 'he', 'fa', 'ur', 'ckb'])('is mirrored in %s', async code => {
    await speak(code);
    const { unmount } = render(
      <AntdProvider>
        <LoginPage />
      </AntdProvider>,
    );
    expect(document.documentElement.dir).toBe('rtl');
    // Ant Design has classes of its own for it.
    expect(document.querySelector('[class*="-rtl"]')).not.toBeNull();
    unmount();
    expect(document.documentElement.dir).toBe('');
  });

  test('keeps a text without a translation in one piece', () => {
    const mark = (text: string) => `[${text}]`;
    const catalog = withFallbackTranslations({ a: 'أ' }, { a: 'A.', b: { c: 'C.' } }, mark);
    expect(catalog).toEqual({ a: 'أ', b: { c: '[C.]' } });
  });

  test('keeps a name in one piece within a text', async () => {
    const Text = () => (
      <p>{useTranslation().t('Platform.Channel.offlineTitle', { name: 'ada_' })}</p>
    );
    await speak('ar');
    render(<Text />);
    expect(screen.getByText(/ada_/).textContent).toContain('\u2068ada_\u2069');
    await speak('de');
    expect(screen.getByText(/ada_/).textContent).not.toMatch(/[\u2066-\u2069]/);
  });
});

describe('dates and numbers of the admin', () => {
  const now = new Date();
  const lastYear = `${now.getFullYear() - 1}-06-25T12:00:00`;

  test('are in the language of the page', async () => {
    expect(formatDateOnly(lastYear)).toBe(`Jun 25, ${now.getFullYear() - 1}`);
    expect(formatNumber(1234.5)).toBe('1,234.5');
    await speak('de');
    expect(formatDateOnly(lastYear)).toBe(`25.06.${now.getFullYear() - 1}`);
    expect(formatWhen(lastYear)).toBe(`25.06.${now.getFullYear() - 1}`);
    expect(formatWhen(now)).toMatch(/^\d\d:\d\d$/);
    expect(formatNumber(1234.5)).toBe('1.234,5');
    expect(formatTimeSince(Date.now() - 5 * 60_000)).toBe('5 Minuten');
    await speak('ja');
    expect(formatDateOnly(lastYear)).toBe(`${now.getFullYear() - 1}/06/25`);
    expect(formatTimeSince(Date.now() - 3 * 86_400_000)).toBe('3 日');
  });
});

test('who joins the chat is named apart from the text around it', async () => {
  await speak('ar');
  render(
    <ChatEventMessage
      type={ChatEventType.Join}
      displayName="ada_dj"
      userColor={1}
      isAuthorModerator={false}
    />,
  );
  expect(screen.getByText('ada_dj').tagName).toBe('BDI');
});

// Stylelint does not see these. "left: 50%" is the middle, and the player is not mirrored.
// A crescent is a crescent, and a message has a side whatever language it is in.
const ON_PURPOSE = /VideoJS|status-dot|ChatUserMessage/;
test('styles have a start and an end, not a left and a right', () => {
  const root = path.join(__dirname, '..');
  const files = ['components', 'pages', 'styles'].flatMap(folder =>
    fs
      .readdirSync(path.join(root, folder), { recursive: true, encoding: 'utf8' })
      .map(name => path.join(folder, name))
      .filter(name => /\.(scss|module\.css)$/.test(name) && !ON_PURPOSE.test(name)),
  );
  expect(files.length).toBeGreaterThan(100);
  const PHYSICAL =
    /(?:^|[\s{;])((?:margin|padding|border)-(?:left|right)\b[^;]*;|(?:left|right): (?!50%|0;)[^;]*;|text-align: (?:left|right);|float: (?:left|right);)/g;
  const found = files.flatMap(name => {
    const css = fs.readFileSync(path.join(root, name), 'utf8').replace(/\/\/.*$/gm, '');
    const physical = [...css.matchAll(PHYSICAL)].map(([, declaration]) => declaration);
    // The four sides, with another right than left.
    const sides = [
      ...css.matchAll(/(?:margin|padding|inset): ([\w.-]+) ([\w.-]+) ([\w.-]+) ([\w.-]+);/g),
    ]
      .filter(([, , right, , left]) => right !== left)
      .map(([declaration]) => declaration);
    return [...physical, ...sides].map(declaration => `${name}: ${declaration}`);
  });
  expect(found).toEqual([]);
});
