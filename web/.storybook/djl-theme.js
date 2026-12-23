import { create } from 'storybook/theming';

// Storybook's own chrome, in the DESIGN.md dark palette. The hex values are
// the ones behind the --ui-* tokens: Storybook themes cannot read CSS variables.
export const djlTheme = create({
  base: 'dark',
  brandTitle: 'DJL Stream',
  brandUrl: 'https://github.com/Anthonysu798/djl-stream',
  brandImage: './img/djl-mark-on-dark.png',
  brandTarget: '_blank',

  fontBase: "'Geist Variable', system-ui, sans-serif",
  fontCode: "'Geist Mono Variable', ui-monospace, monospace",

  colorPrimary: '#f2f0e9',
  colorSecondary: '#a19e94',

  appBg: '#100f0d',
  appContentBg: '#181714',
  appPreviewBg: '#100f0d',
  appBorderColor: '#26241f',
  appBorderRadius: 12,

  textColor: '#f2f0e9',
  textInverseColor: '#100f0d',
  textMutedColor: '#a19e94',

  barBg: '#181714',
  barTextColor: '#a19e94',
  barHoverColor: '#ffffff',
  barSelectedColor: '#f2f0e9',

  inputBg: '#26241f',
  inputBorder: '#4a4841',
  inputTextColor: '#f2f0e9',
  inputBorderRadius: 12,
});
