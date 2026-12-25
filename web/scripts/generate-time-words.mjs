// Writes i18n/<language>/time.json for the languages with ownTime in
// i18n/languages.ts, so that "2 hours ago" is not in English there. Those are the
// ones that some browsers have no words for time in. Chrome, for one, leaves out
// half of the languages of this site.
//
//   npm run i18n:time-words
//
// Most of the words come from the language data that Node brings along. What it
// does not know either is written down in OWN.
import { writeFileSync } from 'node:fs';
import { dirname, join } from 'node:path';
import { fileURLToPath } from 'node:url';
import { LANGUAGES } from '../i18n/languages.ts';

const root = join(dirname(fileURLToPath(import.meta.url)), '..', 'i18n');

const AGO = ['minute', 'hour', 'day', 'week', 'month', 'year'];
const SPAN = ['second', 'minute', 'hour', 'day'];
const UNITS = ['second', 'minute', 'hour', 'day', 'week', 'month', 'year'];

const same = (order, words, ago) => {
  const span = Object.fromEntries(
    UNITS.map((unit, index) => {
      const [one, other = one] = words[index].split('/');
      return [unit, [one, other].map(word => order.replace('{unit}', word))];
    }),
  );
  return {
    span,
    ago: Object.fromEntries(
      AGO.map(unit => [unit, span[unit].map(text => ago.replace('{span}', text))]),
    ),
  };
};

// [for 1, for all others]
const OWN = {
  ceb: same(
    '{n} ka {unit}',
    ['segundo', 'minuto', 'oras', 'adlaw', 'semana', 'bulan', 'tuig'],
    '{span} ang milabay',
  ),
  ckb: same(
    '{n} {unit}',
    ['چرکە', 'خولەک', 'کاتژمێر', 'ڕۆژ', 'هەفتە', 'مانگ', 'ساڵ'],
    'پێش {span}',
  ),
  ht: same(
    '{n} {unit}',
    ['segonn', 'minit', 'èdtan', 'jou', 'semèn', 'mwa', 'ane'],
    'sa gen {span}',
  ),
  mg: same(
    '{n} {unit}',
    ['segondra', 'minitra', 'ora', 'andro', 'herinandro', 'volana', 'taona'],
    '{span} lasa izay',
  ),
  mi: same(
    '{n} {unit}',
    ['hēkona', 'meneti', 'haora', 'rā', 'wiki', 'marama', 'tau'],
    '{span} i mua',
  ),
  rw: same(
    '{unit} {n}',
    [
      'isegonda/amasegonda',
      'umunota/iminota',
      'isaha/amasaha',
      'umunsi/iminsi',
      'icyumweru/ibyumweru',
      'ukwezi/amezi',
      'umwaka/imyaka',
    ],
    'hashize {span}',
  ),
  su: same(
    '{n} {unit}',
    ['detik', 'menit', 'jam', 'poé', 'minggu', 'bulan', 'taun'],
    '{span} katukang',
  ),
  xh: {
    span: {
      second: ['umzuzwana o-{n}', 'imizuzwana eyi-{n}'],
      minute: ['umzuzu o-{n}', 'imizuzu eyi-{n}'],
      hour: ['iyure e-{n}', 'iiyure ezi-{n}'],
      day: ['usuku olu-{n}', 'iintsuku ezi-{n}'],
    },
    ago: {
      minute: ['umzuzu o-{n} odlulileyo', 'imizuzu eyi-{n} edlulileyo'],
      hour: ['iyure e-{n} edlulileyo', 'iiyure ezi-{n} ezidlulileyo'],
      day: ['usuku olu-{n} oludlulileyo', 'iintsuku ezi-{n} ezidlulileyo'],
      week: ['iveki e-{n} edlulileyo', 'iiveki ezi-{n} ezidlulileyo'],
      month: ['inyanga e-{n} edlulileyo', 'iinyanga ezi-{n} ezidlulileyo'],
      year: ['unyaka o-{n} odlulileyo', 'iminyaka eyi-{n} edlulileyo'],
    },
  },
  yo: same(
    '{unit} {n}',
    ['ìṣẹ́jú-àáyá', 'ìṣẹ́jú', 'wákàtí', 'ọjọ́', 'ọ̀sẹ̀', 'oṣù', 'ọdún'],
    '{span} sẹ́yìn',
  ),
  // Node knows how these say "ago", but not a length of time.
  ig: {
    span: {
      second: ['sekọnd {n}', 'sekọnd {n}'],
      minute: ['nkeji {n}', 'nkeji {n}'],
      hour: ['awa {n}', 'awa {n}'],
      day: ['ụbọchị {n}', 'ụbọchị {n}'],
    },
    // "In" an hour, without the word that makes it mean "within".
    ago: { hour: ['awa {n} gara aga', 'awa {n} gara aga'] },
  },
  mt: {
    span: {
      second: ['{n} sekonda', '{n} sekondi'],
      minute: ['{n} minuta', '{n} minuti'],
      hour: ['{n} siegħa', '{n} sigħat'],
      day: ['{n} jum', '{n} jiem'],
    },
  },
  om: {
    span: {
      second: ['sekondii {n}', 'sekondii {n}'],
      minute: ['daqiiqaa {n}', 'daqiiqaa {n}'],
      hour: ['sa’aatii {n}', 'sa’aatii {n}'],
      day: ['guyyaa {n}', 'guyyaa {n}'],
    },
  },
  ps: { span: { hour: ['{n} ساعت', '{n} ساعته'] } },
  tg: {
    span: {
      second: ['{n} сония', '{n} сония'],
      minute: ['{n} дақиқа', '{n} дақиқа'],
      hour: ['{n} соат', '{n} соат'],
      day: ['{n} рӯз', '{n} рӯз'],
    },
  },
  tt: {
    span: {
      second: ['{n} секунд', '{n} секунд'],
      minute: ['{n} минут', '{n} минут'],
      hour: ['{n} сәгать', '{n} сәгать'],
      day: ['{n} көн', '{n} көн'],
    },
  },
};

const MOST = 99;

const isKnown = language => Intl.NumberFormat.supportedLocalesOf(language).length > 0;

// One text with {n} for most numbers, and which numbers have another one.
const compact = texts => {
  const numbers = new Map();
  texts.forEach((text, index) => numbers.set(text, [...(numbers.get(text) ?? []), index + 1]));
  const [[usual], ...others] = [...numbers].sort((a, b) => b[1].length - a[1].length);
  return others.length > 0 ? [usual, Object.fromEntries(others)] : [usual];
};

const fromNode = (language, write) => {
  const digits = new Intl.NumberFormat(language, { useGrouping: false });
  return compact(
    Array.from({ length: MOST }, (_, index) =>
      write(index + 1)
        .replace(digits.format(index + 1), '{n}')
        .replace(/\u200b/g, ''),
    ),
  );
};

const fromOwn = ([one, other]) => (one === other ? [other] : [other, { [one]: [1] }]);

LANGUAGES.filter(({ ownTime }) => ownTime).forEach(({ code: language }) => {
  const own = OWN[language] ?? {};
  const ago = isKnown(language) && new Intl.RelativeTimeFormat(language);
  const words = {
    ago: Object.fromEntries(
      AGO.map(unit => [
        unit,
        own.ago?.[unit]
          ? fromOwn(own.ago[unit])
          : fromNode(language, count => ago.format(-count, unit)),
      ]),
    ),
    span: Object.fromEntries(
      SPAN.map(unit => [
        unit,
        own.span?.[unit]
          ? fromOwn(own.span[unit])
          : fromNode(language, count =>
              new Intl.NumberFormat(language, {
                style: 'unit',
                unit,
                unitDisplay: 'long',
              }).format(count),
            ),
      ]),
    ),
  };
  writeFileSync(join(root, language, 'time.json'), `${JSON.stringify(words, null, '\t')}\n`);
});
