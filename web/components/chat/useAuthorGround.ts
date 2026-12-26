import { CSSProperties, RefObject, useEffect, useState } from 'react';
import { useAtomValue } from 'jotai';
import { clientConfigStateAtom } from '../stores/clientConfigAtom';
import { uiThemeAtom } from '../theme/uiTheme';

// Perceived lightness, 0 to 1, of a computed CSS color. Browsers serialize
// color-mix() results as oklab() or color(srgb), plain colors as rgb().
export function colorLightness(color: string): number | null {
  const [r, g, b] = (color.match(/-?[\d.]+(?:e-?\d+)?/g) ?? []).map(Number);
  if (r === undefined || Number.isNaN(r)) return null;
  if (/^(ok)?l(ab|ch)/.test(color)) return color.startsWith('ok') ? r : r / 100;
  const scale = color.startsWith('color(') ? 1 : 255;
  return (0.2126 * r + 0.7152 * g + 0.0722 * b) / scale;
}

type AuthorGround = CSSProperties & Record<'--author-l-min' | '--author-l-max', number>;

const DARK_GROUND = { '--author-l-min': 0.7, '--author-l-max': 1 } as AuthorGround;
const LIGHT_GROUND = { '--author-l-min': 0, '--author-l-max': 0.5 } as AuthorGround;

// Reads the text color, not the background: embeds can be transparent, but
// their text always tells which kind of ground it was chosen for.
export function useAuthorGround(ref: RefObject<HTMLElement>): AuthorGround {
  const { appearanceVariables, customStyles, pluginStyles } = useAtomValue(clientConfigStateAtom);
  const theme = useAtomValue(uiThemeAtom);
  const [ground, setGround] = useState<AuthorGround>(DARK_GROUND);

  useEffect(() => {
    if (!ref.current) return;
    const lightness = colorLightness(getComputedStyle(ref.current).color);
    setGround(lightness !== null && lightness < 0.55 ? LIGHT_GROUND : DARK_GROUND);
  }, [ref, appearanceVariables, customStyles, pluginStyles, theme]);

  return ground;
}

export function authorStyle(displayColor?: number | string): CSSProperties {
  return displayColor === undefined || displayColor === null
    ? undefined
    : ({ '--author': `var(--theme-color-users-${displayColor})` } as CSSProperties);
}
