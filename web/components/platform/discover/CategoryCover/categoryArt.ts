// Pictures for categories, drawn in square pixels like the logo: a thing in the
// light of one lamp. There are drawings for the categories that every server
// starts with. Any other gets a figure that follows from its address, so it
// always looks the same.

export const COLUMNS = 24;
export const ROWS = 32;
export const HUES = 8;

// a is lit, b is in half light and c is dark. A dot is empty.
type Sprite = string[];

const SPRITES: Record<string, [hue: number, sprite: Sprite]> = {
  'just-chatting': [
    1,
    [
      '..aaaaaaaa......',
      '.aaaaaaaaaa.....',
      'aaaaaaaaaaaa....',
      'aaccaaccaacc....',
      'aaccaaccaacc....',
      'aaaaaaaaaaaa....',
      '.aaaaaaaaaa.....',
      '..aaaaaaaa.bbb..',
      '..aaa..bbbbbbbb.',
      '..aa..bbbbbbbbbb',
      '..a...bbccbbccbb',
      '......bbbbbbbbbb',
      '.......bbbbbbbb.',
      '...........bbb..',
      '............bb..',
    ],
  ],
  'dj-sets': [
    4,
    [
      'bbbbbbbbbbbbbbbb',
      'bbbbccccccbbaaab',
      'bbbccccccccbaaab',
      'bbccaaaaaaccbabb',
      'bccaccccccaccabb',
      'bccaccaaccaccabb',
      'bccacaaaacaccabb',
      'bccacaaaacaccabb',
      'bccaccaaccaccabb',
      'bccaccccccaaabbb',
      'bbccaaaaaaacbbbb',
      'bbbccccccccbbccb',
      'bbbbccccccbbbccb',
      'bbbbbbbbbbbbbbbb',
      '.cc..........cc.',
    ],
  ],
  music: [
    6,
    [
      '.....aaaaaaaaaaa',
      '.....aaaaaaaaaaa',
      '.....aaaaaaaaaaa',
      '.....aa.......aa',
      '.....aa.......aa',
      '.....aa.......aa',
      '.....aa.......aa',
      '.....aa.......aa',
      '.....aa.......aa',
      '..aaaaa....aaaaa',
      '.aaaaaa...aaaaaa',
      'aaaaaaa..aaaaaaa',
      'aaaaabb..aaaaabb',
      'baaabb...baaabb.',
      '.bbbb.....bbbb..',
    ],
  ],
  games: [
    7,
    [
      '..bbb......bbb..',
      '.aaaaaaaaaaaaaa.',
      'aaaaaaaaaaaaaaaa',
      'aaacaaaaaaaacaaa',
      'aacccaaaaaacacaa',
      'aaacaaaaaaaacaaa',
      'aaaaaabbbbaaaaaa',
      'aaaaaaaaaaaaaaaa',
      'aaaaaaaaaaaaaaaa',
      'aaaab......baaaa',
      'aaab........baaa',
      '.bb..........bb.',
    ],
  ],
  irl: [
    2,
    [
      '...aaaaaaaaaa...',
      '...aaaabbaaaa...',
      '...acccccccca...',
      '...acbbbbbbca...',
      '...abbbbbbbba...',
      '...abcbbbbcba...',
      '...abcbbbbcba...',
      '...abbbbbbbba...',
      '...abcbbbbcba...',
      '...abbccccbba...',
      '...acbbbbbbca...',
      '...acccccccca...',
      '...aaaaaaaaaa...',
      '...aaaabbaaaa...',
      '...aaaaaaaaaa...',
    ],
  ],
  art: [
    5,
    [
      '.....aaaaaaa....',
      '...aaaaaaaaaaa..',
      '..aaabbaaccaaaa.',
      '.aaaabbaaccaaaa.',
      '.aaaaaaaaaaabbaa',
      'aaccaaaaaaaabbaa',
      'aaccaaaaaaaaaaaa',
      'aaaaaaaaaaaaaaa.',
      'aabbaaaaa..aaa..',
      'aabbaaaa........',
      '.aaaaaaa........',
      '.aaaccaaa.......',
      '..aaccaaaaa.....',
      '....aaaaaa......',
    ],
  ],
  'talk-shows': [
    0,
    [
      '.....aaaaaa.....',
      '....aaaaaaaa....',
      '....aaaaaaaa....',
      '....cccaaccc....',
      '....aaaaaaaa....',
      '....cccaaccc....',
      '....aaaaaaaa....',
      '.bb.cccaaccc.bb.',
      '.bb.aaaaaaaa.bb.',
      '.bb.aaaaaaaa.bb.',
      '..bb.aaaaaa.bb..',
      '...bbb....bbb...',
      '.....bbbbbb.....',
      '.......bb.......',
      '.......bb.......',
      '....aaaaaaaa....',
    ],
  ],
  sports: [
    3,
    [
      '.....aaaaaa.....',
      '...aaaccccaaa...',
      '..aaaaccccaaaa..',
      '.aaaaaaccaaaaaa.',
      '.aaaaaaccaaaaaa.',
      'accaaaaaaaaaacca',
      'accaaaccccaaacca',
      'accccccccccccccb',
      'aacaaccccccaacab',
      'aaaaaaccccaaaaab',
      '.aaaaacaacaaaab.',
      '.aaaacaaaacaabb.',
      '..aaccaaaaccbb..',
      '...accaaaaccb...',
      '.....abbbbb.....',
    ],
  ],
  fitness: [
    5,
    [
      '..aa........aa..',
      '..aa........aa..',
      '.aaab......baaa.',
      '.aaab......baaa.',
      'aaaab......baaaa',
      'aaaabaaaaaabaaaa',
      'aaaabbbbbbbbaaaa',
      'aaaab......baaaa',
      '.aaab......baaa.',
      '.aaab......baaa.',
      '..bb........bb..',
      '..bb........bb..',
    ],
  ],
  food: [
    0,
    [
      '...b...b...b....',
      '..b...b...b.....',
      '..b...b...b.....',
      '...b...b...b....',
      '................',
      '.bbabbabbabbabb.',
      'babbabbabbabbabb',
      'aaaaaaaaaaaaaaaa',
      'aaaaaaaaaaaaaaaa',
      '.acaacaacaacaab.',
      '.aaaaaaaaaaaabb.',
      '..aaaaaaaaaabb..',
      '...aaaaaaabbb...',
      '.....bbbbbb.....',
      '.....bbbbbb.....',
    ],
  ],
  software: [
    2,
    [
      'aaaaaaaaaaaaaaaa',
      'acacacaaaaaaaaaa',
      'aaaaaaaaaaaaaaaa',
      'acccccccccccccca',
      'acaaccccccccccca',
      'accaacccccccccca',
      'acccaaccccccccca',
      'accaacccccccccca',
      'acaaccbbbbbbccca',
      'acccccccccccccca',
      'acbbbbbbbccaacca',
      'acccccccccccccca',
      'aaaaaaaaaaaaaaaa',
    ],
  ],
  learning: [
    4,
    [
      '.aaaaaa..aaaaaa.',
      'aaaaaaaaaaaaaaaa',
      'aaaaaaabbaaaaaaa',
      'abbbbbabbabbbbba',
      'aaaaaaabbaaaaaaa',
      'abbbbaabbabbbbaa',
      'aaaaaaabbaaaaaaa',
      'abbbbbabbabbbbba',
      'aaaaaaabbaaaaaaa',
      'abbbaaabbabbbaaa',
      'aaaaaaabbaaaaaaa',
      'caaaaaabbaaaaaac',
      'ccccccaccacccccc',
      '......cccc......',
    ],
  ],
  travel: [
    7,
    [
      '...........aaa..',
      '..........aaaaa.',
      '.....a....aaaaa.',
      '....aaa....aaa..',
      '....aaaa........',
      '...aaaaaa..a....',
      '...abaaab.aaa...',
      '..bbbabbbbaaaa..',
      '..bbbbbbbbabaab.',
      '.bbbbbbbbbbbbbb.',
      '.bbbbbbbbbbbbbbb',
      'bbbbbbccbbbbbbbb',
      'bbbbbccccbbbbccb',
      'bbbbccccccbbcccc',
    ],
  ],
  makers: [
    3,
    [
      '....aaaaaaaa....',
      '...aaaaaaaaaaa..',
      '..aaaaaaaaaaaaaa',
      '..aaaaaaaaaaaaaa',
      '..aaaaaaaa...aaa',
      '..bbbbbbbb....aa',
      '.....bbb........',
      '.....bbb........',
      '.....bbb........',
      '.....bbb........',
      '.....bbb........',
      '.....bbb........',
      '.....ccc........',
      '.....ccc........',
      '.....ccc........',
    ],
  ],
  events: [
    1,
    [
      'aaaaaaaaaaaabbbb',
      'aaaaaaaaaaaabbbb',
      'aaaaacaaaaaabbbb',
      'aaaacccaaaaabccb',
      'aacccccccaaabccb',
      '.aacccccaaaabcc.',
      '.aacccccaaaabcc.',
      'aaccaaaccaaabccb',
      'aaaaaaaaaaaabbbb',
      'aaaaaaaaaaaabbbb',
      'aaaaaaaaaaaabbbb',
    ],
  ],
  asmr: [
    6,
    [
      '.....aaaaaa.....',
      '...aaaaaaaaaa...',
      '..aaa......aaa..',
      '.aaa........aaa.',
      '.aa..........aa.',
      'aa.....aa.....aa',
      'aa..a..aa..a..aa',
      'bbb.a..aa..a.bbb',
      'bbbba..aa..abbbb',
      'bbbb...aa...bbbb',
      'bbbb........bbbb',
      'bbbb........bbbb',
      '.bb..........bb.',
    ],
  ],
};

const hash = (text: string) => {
  let value = 2166136261;
  Array.from(text).forEach(letter => {
    value = Math.imul(value ^ letter.codePointAt(0), 16777619);
  });
  return value >>> 0;
};

// The same numbers for the same start.
const numbersFrom = (start: number) => {
  let state = start;
  return () => {
    state = (state + 0x6d2b79f5) | 0;
    let mixed = Math.imul(state ^ (state >>> 15), 1 | state);
    mixed = (mixed + Math.imul(mixed ^ (mixed >>> 7), 61 | mixed)) ^ mixed;
    return ((mixed ^ (mixed >>> 14)) >>> 0) / 4294967296;
  };
};

const HALF = 4;
const HEIGHT = 7;

// A figure with two equal halves in squares of two pixels, solid in the middle
// and loose at the edges.
const figure = (slug: string): Sprite => {
  const next = numbersFrom(hash(slug));
  return Array.from({ length: HEIGHT }, (_, row) => {
    const half = Array.from({ length: HALF }, (__, column) => {
      const fromMiddle = Math.hypot((HALF - 1 - column) / HALF, (row - 3) / 4);
      const tone = next();
      if (next() > 1.25 - fromMiddle) return '..';
      if (tone < 0.62) return 'aa';
      return tone < 0.86 ? 'bb' : 'cc';
    });
    return [...half, ...half.toReversed()].join('');
  }).flatMap(line => [line, line]);
};

const FLOOR = 27;
const LAMP = COLUMNS / 2;

// How much light falls on a pixel of the room.
const roomTone = (x: number, y: number): string => {
  const side = Math.abs(x + 0.5 - LAMP);
  if (y === 0 && side < 3) return 'a';
  if (y === 1 && side < 2) return 'b';
  if (y > FLOOR) return '.';
  const reach = 2 + y * 0.4;
  if (side < reach) return 'm';
  // Every other pixel at the edge, so that the light fades without a new color.
  if (side < reach + 1.5 && (x + y) % 2 === 0) return 'm';
  return y === FLOOR ? 'f' : '.';
};

export type CategoryArt = {
  hue: number;
  // One path for each tone, in units of one pixel.
  paths: { tone: string; d: string }[];
};

// Without light there is only the thing itself.
export const categoryArt = (slug: string, isLit = true): CategoryArt => {
  const [hue, sprite] = SPRITES[slug] ?? [hash(slug) % HUES, figure(slug)];
  const left = Math.floor((COLUMNS - sprite[0].length) / 2);
  const top = FLOOR - sprite.length;
  const runs: Record<string, string> = {};
  for (let y = 0; y < ROWS; y += 1) {
    let start = 0;
    let running = '';
    for (let x = 0; x <= COLUMNS; x += 1) {
      const drawn = sprite[y - top]?.[x - left];
      const room = isLit ? roomTone(x, y) : '.';
      const seen = drawn && drawn !== '.' ? drawn : room;
      const tone = x === COLUMNS ? '' : seen;
      if (tone !== running) {
        if (running && running !== '.') {
          runs[running] = `${runs[running] ?? ''}M${start} ${y}h${x - start}v1H${start}z`;
        }
        start = x;
        running = tone;
      }
    }
  }
  return { hue, paths: Object.entries(runs).map(([tone, d]) => ({ tone, d })) };
};
