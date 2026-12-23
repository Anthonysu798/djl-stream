import { readableTextColor } from '../utils/readableTextColor';

describe('readableTextColor', () => {
  it('puts dark text on light colors and light text on dark ones', () => {
    expect(readableTextColor('#ffffff')).toBe('#100f0d');
    expect(readableTextColor('#ff0')).toBe('#100f0d');
    expect(readableTextColor('#5232c8')).toBe('#fff');
    expect(readableTextColor('000000')).toBe('#fff');
  });

  it('leaves the theme color alone when the value is not hex', () => {
    expect(readableTextColor('rebeccapurple')).toBeUndefined();
    expect(readableTextColor('')).toBeUndefined();
  });
});
