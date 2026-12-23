// Resolves any CSS color to #rrggbb, the only form a color input accepts.
export const cssColorToHex = (color: string): string => {
  if (/^#[0-9a-f]{6}$/i.test(color)) return color;
  const context = document.createElement('canvas').getContext('2d', { willReadFrequently: true });
  if (!context) return '#000000';
  context.fillStyle = color;
  context.fillRect(0, 0, 1, 1);
  const [r, g, b] = context.getImageData(0, 0, 1, 1).data;
  return `#${[r, g, b].map(channel => channel.toString(16).padStart(2, '0')).join('')}`;
};
