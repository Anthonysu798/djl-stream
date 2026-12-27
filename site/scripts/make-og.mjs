// Draws public/og.png, the picture in link previews: `npm run og`. It shows the
// two values a new server gives you to enter in OBS, as on the admin's home
// page. Nothing is live there, so there is no ember.
import { readFileSync, writeFileSync } from 'node:fs';
import { ImageResponse } from 'next/og.js';

const root = new URL('../', import.meta.url);
const file = path => readFileSync(new URL(path, root));
const mark = `data:image/svg+xml;base64,${file('public/img/mark.svg').toString('base64')}`;
const font = path => file(`node_modules/geist/dist/fonts/${path}.ttf`);

const color = {
  bg: '#100f0d',
  surface: '#181714',
  raised: '#26241f',
  text: '#f2f0e9',
  text2: '#c3c0b7',
  text3: '#a19e94',
  line: 'rgba(242, 240, 233, 0.12)',
};

const box = (style, ...children) => ({
  type: 'div',
  props: { style: { display: 'flex', ...style }, children },
});
const text = (value, size, style) => box({ fontSize: size, ...style }, value);

const field = (label, value) =>
  box(
    { flexDirection: 'column', gap: 10 },
    text(label, 22, { color: color.text2 }),
    box(
      {
        height: 64,
        alignItems: 'center',
        padding: '0 22px',
        borderRadius: 12,
        background: color.raised,
        border: `1px solid ${color.line}`,
        fontFamily: 'Geist Mono',
        fontSize: 25,
      },
      value,
    ),
  );

const step = (number, value) =>
  box(
    { gap: 16, fontSize: 23 },
    text(number, 23, { color: color.text3, width: 16 }),
    text(value, 23, {}),
  );

const dots = [];
for (let x = 14; x < 1200; x += 24) {
  for (let y = 14; y < 300; y += 24) {
    const alpha = 0.2 * (1 - y / 300);
    dots.push(`<circle cx="${x}" cy="${y}" r="1.3" fill="#f2f0e9" fill-opacity="${alpha}"/>`);
  }
}
const dotField = `<svg xmlns="http://www.w3.org/2000/svg" width="1200" height="630">${dots.join('')}</svg>`;

const picture = box(
  {
    position: 'relative',
    width: '100%',
    height: '100%',
    flexDirection: 'column',
    justifyContent: 'space-between',
    padding: '56px 64px 60px',
    background: color.bg,
    color: color.text,
    fontFamily: 'Geist',
  },
  {
    type: 'img',
    props: {
      src: `data:image/svg+xml;base64,${Buffer.from(dotField).toString('base64')}`,
      width: 1200,
      height: 630,
      style: { position: 'absolute', top: 0, left: 0 },
    },
  },
  box(
    { flexDirection: 'column' },
    box(
      { alignItems: 'center', gap: 16 },
      { type: 'img', props: { src: mark, width: 102, height: 42 } },
      text('Stream', 34, { fontWeight: 600, letterSpacing: -0.6 }),
    ),
    // One unbroken line, or the last gap comes out wider than the others.
    text('The live streaming platform you own'.replaceAll(' ', '\u00a0'), 64, {
      marginTop: 26,
      fontWeight: 600,
      letterSpacing: -2.6,
      lineHeight: 1.05,
    }),
  ),
  box(
    {
      borderRadius: 24,
      background: color.surface,
      border: `1px solid ${color.line}`,
      boxShadow: '0 30px 60px rgba(0, 0, 0, 0.5)',
    },
    box(
      {
        width: 600,
        flexDirection: 'column',
        gap: 20,
        padding: '30px 36px 36px',
        borderRight: `1px solid ${color.line}`,
      },
      field('Server URL', 'rtmp://localhost:1935/live'),
      field('Stream key', '••••••••••••'),
    ),
    box(
      { flex: 1, flexDirection: 'column', gap: 19, padding: '30px 36px' },
      text('In OBS Studio', 24, { fontWeight: 600, marginBottom: 6 }),
      step('1', 'Open Settings, then Stream.'),
      step('2', 'Set Service to Custom.'),
      step('3', 'Paste the URL and the key.'),
      step('4', 'Press Start Streaming.'),
    ),
  ),
);

const response = new ImageResponse(picture, {
  width: 1200,
  height: 630,
  fonts: [
    { name: 'Geist', weight: 400, data: font('geist-sans/Geist-Regular') },
    { name: 'Geist', weight: 600, data: font('geist-sans/Geist-SemiBold') },
    { name: 'Geist Mono', weight: 400, data: font('geist-mono/GeistMono-Regular') },
  ],
});
writeFileSync(new URL('public/og.png', root), Buffer.from(await response.arrayBuffer()));
