import { derivedColors } from '../utils/derivedColors';

const LABEL = 'theme-color-components-primary-button-text';
const PANEL = 'theme-color-components-content-background';

describe('derivedColors', () => {
  test('adds nothing when no colors were picked', () => {
    expect(derivedColors({})).toEqual({});
  });

  test('picks a readable label for the action color', () => {
    expect(derivedColors({ 'theme-color-action': '#1d4ed8' })[LABEL]).toBe('#fff');
    expect(derivedColors({ 'theme-color-action': '#ffe14d' })[LABEL]).toBe('#100f0d');
  });

  test('builds panels from the picked page color and readable text', () => {
    const colors = derivedColors(
      { 'theme-color-background-main': '#f4f1ea' },
      { 'theme-color-components-text-on-light': '#f2f0e9' },
    );
    expect(colors[PANEL]).toBe('color-mix(in oklab, #f4f1ea, #100f0d 4%)');
  });

  test('pairs each picked ground with readable text', () => {
    const colors = derivedColors({
      'theme-color-components-content-background': '#ffffff',
      'theme-color-background-header': '#0b1220',
      'theme-color-components-chat-background': '#eff1f4',
    });
    expect(colors['theme-color-components-text-on-light']).toBe('#100f0d');
    expect(colors['theme-color-background-main']).toBe('#ffffff');
    expect(colors['theme-color-components-text-on-dark']).toBe('#fff');
    expect(colors['theme-color-components-chat-text']).toBe('#100f0d');
  });

  test('never replaces text that was picked', () => {
    const colors = derivedColors({
      'theme-color-background-main': '#ffffff',
      'theme-color-components-text-on-light': '#14532d',
    });
    expect(colors).not.toHaveProperty('theme-color-components-text-on-light');
  });
});
