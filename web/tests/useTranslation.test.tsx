import { renderHook } from '@testing-library/react';
import { useTranslation } from '../utils/useTranslation';

const mockStrings = {
  removed: '"{{name}}" was removed',
  rename: '{{from}} is now {{to}}',
  count: '{{count}} people',
};

// The real library renders through Mustache, which escapes for HTML.
jest.mock('next-export-i18n', () => ({
  useTranslation: () => ({
    t: (key: string, view?: object) =>
      jest.requireActual('mustache').render(mockStrings[key] ?? key, view ?? {}),
  }),
}));

const translate = () => renderHook(() => useTranslation()).result.current.t;

describe('useTranslation', () => {
  test('shows names and addresses as they were typed', () => {
    const t = translate();
    expect(t('removed', { name: `Tom & Jerry's "Tips"` })).toBe(
      `"Tom & Jerry's "Tips"" was removed`,
    );
    expect(t('removed', { name: 'https://example.com/a?b=1&c=2' })).toBe(
      '"https://example.com/a?b=1&c=2" was removed',
    );
  });

  test('keeps several values apart, even when one looks like a placeholder', () => {
    expect(translate()('rename', { from: '{{to}}', to: '$1 $& <b>' })).toBe(
      '{{to}} is now $1 $& <b>',
    );
  });

  test('passes numbers and missing values through', () => {
    const t = translate();
    expect(t('count', { count: 3 })).toBe('3 people');
    expect(t('count')).toBe(' people');
  });
});
