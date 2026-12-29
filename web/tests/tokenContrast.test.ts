import fs from 'fs';
import path from 'path';

// The colors of globals.scss against each other, for both themes. WCAG 2.1 AA asks
// for 4.5:1 between text and what is behind it, and for 3:1 at the edge of a field
// and around what has the focus.

type Rgb = [number, number, number];

const read = (name: string) => fs.readFileSync(path.join(__dirname, '..', 'styles', name), 'utf8');

const declarations = (css: string) =>
  Object.fromEntries(
    [...css.matchAll(/^\s*(--[\w-]+):\s*([^;]+);/gm)].map(([, name, value]) => [
      name,
      value.replace(/\/\*.*?\*\//g, '').trim(),
    ]),
  );

const globals = read('globals.scss');
const lightStart = globals.indexOf(":root[data-theme='light']");
const darkStart = globals.indexOf(':root {');
const dark = {
  ...declarations(read('variables.css')),
  ...declarations(globals.slice(darkStart, lightStart)),
};
const light = {
  ...dark,
  ...declarations(globals.slice(lightStart, globals.indexOf('\n}', lightStart))),
};

const toLinear = (value: number) =>
  value <= 0.04045 ? value / 12.92 : ((value + 0.055) / 1.055) ** 2.4;
const toGamma = (value: number) =>
  value <= 0.0031308 ? value * 12.92 : 1.055 * value ** (1 / 2.4) - 0.055;

const parseHex = (hex: string): Rgb => {
  const digits = hex.length === 4 ? [...hex.slice(1)].map(digit => digit + digit).join('') : hex;
  return [0, 2, 4].map(at =>
    toLinear(parseInt(digits.replace('#', '').slice(at, at + 2), 16) / 255),
  ) as Rgb;
};

const times = (matrix: number[][], [a, b, c]: number[]) =>
  matrix.map(([x, y, z]) => x * a + y * b + z * c) as Rgb;

const toOklab = (color: Rgb) =>
  times(
    [
      [0.2104542553, 0.793617785, -0.0040720468],
      [1.9779984951, -2.428592205, 0.4505937099],
      [0.0259040371, 0.7827717662, -0.808675766],
    ],
    times(
      [
        [0.4122214708, 0.5363325363, 0.0514459929],
        [0.2119034982, 0.6806995451, 0.1073969566],
        [0.0883024619, 0.2817188376, 0.6299787005],
      ],
      color,
    ).map(Math.cbrt),
  );

const fromOklab = (color: Rgb) =>
  times(
    [
      [4.0767416621, -3.3077115913, 0.2309699292],
      [-1.2684380046, 2.6097574011, -0.3413193965],
      [-0.0041960863, -0.7034186147, 1.707614701],
    ],
    times(
      [
        [1, 0.3963377774, 0.2158037573],
        [1, -0.1055613458, -0.0638541728],
        [1, -0.0894841775, -1.291485548],
      ],
      color,
    ).map(value => value ** 3),
  ).map(value => Math.min(1, Math.max(0, value))) as Rgb;

type Theme = Record<string, string>;
// A color that lets some of what is behind it through.
type Color = { color: Rgb; alpha: number };

const splitArguments = (list: string) => {
  const parts = [''];
  let depth = 0;
  [...list].forEach(letter => {
    if (letter === '(') depth += 1;
    if (letter === ')') depth -= 1;
    if (letter === ',' && depth === 0) parts.push('');
    else parts[parts.length - 1] += letter;
  });
  return parts.map(part => part.trim());
};

const resolve = (value: string, theme: Theme): Color => {
  const text = value.replace(/\s+/g, ' ').trim();
  if (text === 'transparent') return { color: [0, 0, 0], alpha: 0 };
  if (text.startsWith('#')) return { color: parseHex(text), alpha: 1 };
  const variable = /^var\(\s*(--[\w-]+)\s*\)$/.exec(text);
  if (variable) return resolve(theme[variable[1]], theme);
  const mixed = /^color-mix\((.*)\)$/.exec(text);
  if (!mixed) throw new Error(`Cannot read the color ${text}`);
  const [, ...sides] = splitArguments(mixed[1]);
  const [first, second] = sides.map(side => {
    const [, color, share] = /^(.*?)(?:\s+([\d.]+)%)?$/.exec(side);
    return { ...resolve(color, theme), share: share && Number(share) / 100 };
  });
  const part = first.share || 1 - (second.share || 0.5);
  if (second.alpha === 0) return { color: first.color, alpha: part };
  const [a, b] = [first.color, second.color].map(toOklab);
  return { color: fromOklab(a.map((x, at) => x * part + b[at] * (1 - part)) as Rgb), alpha: 1 };
};

const laidOver = ({ color, alpha }: Color, ground: Rgb) =>
  color.map((value, at) =>
    toLinear(toGamma(value) * alpha + toGamma(ground[at]) * (1 - alpha)),
  ) as Rgb;

const brightness = ([red, green, blue]: Rgb) => 0.2126 * red + 0.7152 * green + 0.0722 * blue;
const contrast = (a: Rgb, b: Rgb) => {
  const [low, high] = [brightness(a), brightness(b)].sort((x, y) => x - y);
  return (high + 0.05) / (low + 0.05);
};

const SURFACES = ['bg', 'surface', 'raised', 'overlay', 'tray'];

describe.each<[string, Theme]>([
  ['dark', dark],
  ['light', light],
])('in the %s theme', (_name, theme) => {
  const ui = (name: string) => resolve(theme[`--ui-${name}`], theme);
  const page = ui('bg').color;
  const ground = (name: string) => laidOver(ui(name), page);

  test.each(['text', 'text-2', 'text-3', 'brand-text', 'live', 'ok', 'warning', 'error', 'info'])(
    '%s can be read on every surface',
    name => {
      const low = SURFACES.filter(surface => contrast(ground(name), ground(surface)) < 4.5);
      expect(low).toEqual([]);
    },
  );

  test.each(['live', 'ok', 'warning', 'error'])('%s can be read on its own tint', name => {
    const tint = laidOver(ui(`${name}-tint`), ground('surface'));
    expect(contrast(ground(name), tint)).toBeGreaterThanOrEqual(4.5);
    expect(contrast(ground('text-3'), tint)).toBeGreaterThanOrEqual(4.5);
  });

  test('buttons and marks can be read', () => {
    expect(contrast(ground('on-action'), ground('action'))).toBeGreaterThanOrEqual(4.5);
    expect(contrast(ground('on-live'), ground('live'))).toBeGreaterThanOrEqual(4.5);
    expect(contrast(ground('on-brand'), ground('brand'))).toBeGreaterThanOrEqual(4.5);
  });

  test('the edge of a field and the focus can be seen', () => {
    SURFACES.filter(name => name !== 'raised').forEach(name => {
      expect(
        contrast(laidOver(ui('line-control'), ground(name)), ground(name)),
      ).toBeGreaterThanOrEqual(3);
      expect(contrast(ground('focus'), ground(name))).toBeGreaterThanOrEqual(3);
    });
  });
});
