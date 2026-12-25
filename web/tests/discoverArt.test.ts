import fs from 'fs';
import path from 'path';
import {
  categoryArt,
  COLUMNS,
  ROWS,
} from '../components/platform/discover/CategoryCover/categoryArt';
import translation from '../i18n/en/translation.json';

const migration = fs.readFileSync(
  path.join(__dirname, '../../persistence/migrations/00011_platform.sql'),
  'utf-8',
);

// The categories that the server creates, as slug and name.
const seeded = [...migration.matchAll(/\('([a-z-]+)', '([a-z-]+)', '([^']+)', \d+\)/g)].map(
  ([, , slug, name]) => [slug, name],
);

const drawing = (slug: string) => JSON.stringify(categoryArt(slug));

describe('the pictures of categories', () => {
  test('the seeded categories have a text of their own, under the same name', () => {
    expect(seeded).toHaveLength(16);
    expect(translation.Platform.Discover.Categories).toEqual(Object.fromEntries(seeded));
  });

  test('no two of them look the same', () => {
    expect(new Set(seeded.map(([slug]) => drawing(slug))).size).toBe(16);
  });

  test('a category that an operator added always gets the same picture', () => {
    expect(drawing('retro-club')).toBe(drawing('retro-club'));
    expect(drawing('retro-club')).not.toBe(drawing('chess'));
  });

  test.each([...seeded.map(([slug]) => slug), 'retro-club', '', 'x'.repeat(60)])(
    'everything is inside the frame: %s',
    slug => {
      categoryArt(slug).paths.forEach(({ d }) => {
        [...d.matchAll(/M(\d+) (\d+)h(\d+)/g)].forEach(([, x, y, width]) => {
          expect(Number(x) + Number(width)).toBeLessThanOrEqual(COLUMNS);
          expect(Number(y)).toBeLessThan(ROWS);
        });
      });
    },
  );

  test('without light there is no lamp and no beam', () => {
    const tones = categoryArt('music', false).paths.map(({ tone }) => tone);
    expect(tones).not.toContain('m');
    expect(categoryArt('music', false).paths[0].d.startsWith('M9 0')).toBe(false);
  });
});
