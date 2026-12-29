import { FC, ReactNode, useEffect, useMemo } from 'react';
import { ConfigProvider, theme as antdTheme } from 'antd';
import type { ThemeConfig } from 'antd';
import { useAtomValue } from 'jotai';
import { clientConfigStateAtom } from '../stores/clientConfigAtom';
import { derivedColors } from '../../utils/derivedColors';
import { textDirectionAtom, UiTheme, uiThemeAtom } from './uiTheme';
import antdDefaultTheme from './antd-default-theme.json';
import antdLightTheme from './antd-light-theme.json';

/*
Theme bridge for Ant Design.

There is exactly ONE instance of this provider, mounted in pages/_app.tsx
(and mirrored as a Storybook decorator in .storybook/preview.js). It maps
the DJL Stream theme onto antd design tokens: static defaults below mirror
web/style-definitions default theme values; runtime admin customizations
arrive through clientConfig.appearanceVariables (the same values Theme.tsx
sets as CSS variables) and override the defaults.

Component style RULES are pre-extracted at build time into styles/antd.css
(zeroRuntime mode); the runtime injects only the CSS-variable values for the
tokens, so theme changes apply live with no runtime style generation.
*/

// Defaults mirroring web/style-definitions/tokens (default theme). The JSON
// is shared with build-scripts/extract-antd-styles.js, which bakes these
// values into the pre-extracted stylesheet as the pre-hydration fallback.
const defaultTheme = antdDefaultTheme as ThemeConfig;

// The light theme only lists what differs from the default (dark) theme.
// Keep this merge in step with build-scripts/extract-antd-styles.js.
const lightComponents = antdLightTheme.components as Record<string, object>;
const lightTheme: ThemeConfig = {
  ...defaultTheme,
  cssVar: antdLightTheme.cssVar,
  token: { ...defaultTheme.token, ...antdLightTheme.token },
  components: Object.fromEntries(
    Object.entries(defaultTheme.components).map(([name, tokens]) => [
      name,
      { ...tokens, ...lightComponents[name] },
    ]),
  ),
};

// True for a plain hex color that reads as light. Anything else (a var(), an
// rgba() value, nothing at all) leaves the base theme's algorithm in place.
function isLightHex(color: string | undefined): boolean {
  const match = /^#([0-9a-f]{3}|[0-9a-f]{6})$/i.exec(color?.trim() ?? '');
  if (!match) return false;
  const hex = match[1].length === 3 ? match[1].replace(/./g, '$&$&') : match[1];
  const [r, g, b] = [0, 2, 4].map(i => parseInt(hex.slice(i, i + 2), 16));
  return (0.2126 * r + 0.7152 * g + 0.0722 * b) / 255 > 0.5;
}

// Map the admin-customizable appearance variables (documented at
// https://github.com/Anthonysu798/djl-stream and set as CSS variables by Theme.tsx) onto v6
// design tokens. Only variables relevant to migrated components are mapped;
// extend this as more components move to v6.
type TokenOverrides = NonNullable<ThemeConfig['token']>;
type ComponentOverrides = NonNullable<ThemeConfig['components']>;
type ModalOverrides = NonNullable<ComponentOverrides['Modal']>;
type TabsOverrides = NonNullable<ComponentOverrides['Tabs']>;
type DropdownOverrides = NonNullable<ComponentOverrides['Dropdown']>;
type ButtonOverrides = NonNullable<ComponentOverrides['Button']>;
type MenuOverrides = NonNullable<ComponentOverrides['Menu']>;

// The dark algorithm mutes the primary color. An action color someone chose on
// purpose is used exactly as given.
const keepActionColor: typeof antdTheme.darkAlgorithm = (seed, map) => ({
  ...map,
  colorPrimary: seed.colorPrimary,
  colorLink: seed.colorLink,
});

function buildTheme(
  appearanceVariables: Record<string, string>,
  uiTheme: UiTheme = 'dark',
): ThemeConfig {
  const picked = appearanceVariables || {};
  const vars = { ...derivedColors(picked), ...picked };
  // An admin who picks a light page color for the viewer needs the light
  // neutrals underneath it, or borders and disabled states stay dark.
  const customSurface =
    picked['theme-color-components-content-background'] || picked['theme-color-background-main'];
  const isLight = uiTheme === 'light' || isLightHex(customSurface);
  const baseTheme = isLight ? lightTheme : defaultTheme;
  // Whether any admin appearance customization is in play. The pre-extracted
  // antd.css bakes the DEFAULT token values under the stable cssVar key so
  // the static export is fully styled at first paint. Those static value
  // blocks have the same specificity as the runtime-injected ones, so a
  // customized theme must live under a DIFFERENT scope key: otherwise the
  // static defaults can win the cascade and admin theming silently reverts
  // to default (a primary button stuck on the default color).
  const hasCustomizations = Object.keys(vars).length > 0;

  const token: TokenOverrides = { ...baseTheme.token };
  const modal: ModalOverrides = { ...baseTheme.components?.Modal };
  const tabs: TabsOverrides = { ...baseTheme.components?.Tabs };
  const dropdown: DropdownOverrides = { ...baseTheme.components?.Dropdown };
  // Used by the admin sidebar. Not admin-customizable (the admin never
  // receives appearanceVariables).
  const button: ButtonOverrides = { ...baseTheme.components?.Button };
  const menu: MenuOverrides = { ...baseTheme.components?.Menu };

  if (vars['theme-color-action']) {
    token.colorPrimary = vars['theme-color-action'];
    // The keyboard focus ring.
    token.colorPrimaryBorder = vars['theme-color-action'];
    token.colorLink = vars['theme-color-action'];
    tabs.itemActiveColor = vars['theme-color-action'];
    tabs.itemSelectedColor = vars['theme-color-action'];
    tabs.inkBarColor = vars['theme-color-action'];
  }
  if (vars['theme-color-components-primary-button-text']) {
    button.primaryColor = vars['theme-color-components-primary-button-text'];
  }
  if (vars['theme-color-action-hover']) {
    token.colorLinkHover = vars['theme-color-action-hover'];
    token.colorLinkActive = vars['theme-color-action-hover'];
    tabs.itemHoverColor = vars['theme-color-action-hover'];
  }
  if (vars['theme-color-background-main']) {
    token.colorBgLayout = vars['theme-color-background-main'];
  }
  if (vars['theme-color-components-text-on-light']) {
    token.colorText = vars['theme-color-components-text-on-light'];
  }
  if (vars['theme-rounded-corners']) {
    const radius = parseInt(vars['theme-rounded-corners'], 10);
    if (!Number.isNaN(radius)) {
      token.borderRadius = radius;
    }
  }
  if (vars['theme-color-components-form-field-background']) {
    token.colorBgContainer = vars['theme-color-components-form-field-background'];
  }

  // Dialogs, menus and popovers follow the CSS variables, whose defaults derive
  // from the page's own surface and text. A custom page color reaches them even
  // when their own variables are not set.
  if (hasCustomizations) {
    token.colorTextPlaceholder = 'var(--theme-color-components-form-field-placeholder)';
    token.colorBgElevated = 'var(--theme-color-components-menu-background)';
    modal.headerBg = 'var(--theme-color-components-modal-header-background)';
    modal.titleColor = 'var(--theme-color-components-modal-header-text)';
    modal.colorIcon = 'var(--theme-color-components-modal-header-text)';
    modal.colorIconHover = 'var(--theme-color-components-modal-header-text)';
    modal.contentBg = 'var(--theme-color-components-modal-content-background)';
    dropdown.colorBgElevated = 'var(--theme-color-components-menu-background)';
    dropdown.colorText = 'var(--theme-color-components-menu-item-text)';
    dropdown.controlItemBgHover = 'var(--theme-color-components-menu-item-hover-bg)';
  }
  if (vars['theme-color-components-menu-item-focus-bg']) {
    // v4 themed the tab bar divider with this variable (ant-overrides.scss
    // .ant-tabs-nav::before); the v6 equivalent is the Tabs border token.
    tabs.colorBorderSecondary = vars['theme-color-components-menu-item-focus-bg'];
  }

  return {
    token,
    algorithm: [
      isLight ? antdTheme.defaultAlgorithm : antdTheme.darkAlgorithm,
      ...(vars['theme-color-action'] ? [keepActionColor] : []),
    ],
    components: {
      ...baseTheme.components,
      Button: button,
      Modal: modal,
      Tabs: tabs,
      Dropdown: dropdown,
      Menu: menu,
    },
    // Stable css-var scope key. Without an explicit key antd derives it from
    // React useId, which differs between the extraction script, the Next
    // build render, and the browser, so the class baked into the static
    // export never matches the selectors in the pre-extracted antd.css and
    // var()-sized components (like the header Avatar) render unconstrained
    // until hydration injects the runtime values.
    cssVar: hasCustomizations
      ? { ...baseTheme.cssVar, key: `${baseTheme.cssVar.key}-custom` }
      : baseTheme.cssVar,
    // Component style RULES come from the pre-extracted styles/antd.css
    // (see build-scripts/extract-antd-styles.js); the runtime only injects
    // the CSS-variable VALUES derived from the tokens above, which is what
    // keeps dynamic theming working with no runtime rule generation and no
    // FOUC on statically exported pages.
    zeroRuntime: true,
    // Must match the extraction script: without the hash class, selectors in
    // the static CSS line up with the classes components render.
    hashed: false,
  };
}

// Static APIs (message, notification, Modal.confirm) render into their own
// detached React root, outside the provider tree above. Their holder is
// configured once at module scope and reads the current theme through this
// variable, which the provider keeps up to date. antd re-invokes
// holderRender on every static call (message and notification resync their
// holder per call, Modal.confirm renders fresh per call), so statics opened
// after an appearance change pick up the latest tokens.
let staticsTheme: ThemeConfig = buildTheme({});
let staticsDirection: 'ltr' | 'rtl' = 'ltr';

// Ant Design would put a space between the two signs of a Chinese or Japanese word.
const BUTTON = { autoInsertSpace: false };

ConfigProvider.config({
  holderRender: node => (
    <ConfigProvider theme={staticsTheme} direction={staticsDirection} button={BUTTON}>
      {node}
    </ConfigProvider>
  ),
});

export type AntdProviderProps = {
  children: ReactNode;
};

export const AntdProvider: FC<AntdProviderProps> = ({ children }) => {
  const clientConfig = useAtomValue(clientConfigStateAtom);
  const direction = useAtomValue(textDirectionAtom);
  const uiTheme = useAtomValue(uiThemeAtom);
  const { appearanceVariables } = clientConfig;

  // Stringify so the memo reacts to content changes, not object identity.
  const appearanceKey = JSON.stringify(appearanceVariables);
  const theme = useMemo(() => buildTheme(appearanceVariables, uiTheme), [appearanceKey, uiTheme]);

  useEffect(() => {
    staticsTheme = theme;
    staticsDirection = direction;
  }, [theme, direction]);

  return (
    <ConfigProvider theme={theme} direction={direction} button={BUTTON}>
      {children}
    </ConfigProvider>
  );
};
