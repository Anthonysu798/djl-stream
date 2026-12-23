import { Plugin } from '../../../interfaces/plugin';
import s from './PluginIcon.module.scss';

export type PluginIconProps = {
  plugin: Pick<Plugin, 'slug' | 'hasIcon'>;
  // `sidebar` is the small inline glyph in the navigation.
  size?: 'list' | 'sidebar';
};

// Stands in for a plugin without an icon of its own.
export const PuzzlePiece = ({ className }: { className?: string }) => (
  <svg
    viewBox="0 0 24 24"
    className={className}
    role="presentation"
    fill="none"
    stroke="currentColor"
    strokeWidth={1.6}
    strokeLinejoin="round"
    strokeLinecap="round"
  >
    <path d="M10 4V3a2 2 0 1 1 4 0v1h4a2 2 0 0 1 2 2v4h-1a2 2 0 1 0 0 4h1v4a2 2 0 0 1-2 2h-4v-1a2 2 0 1 0-4 0v1H6a2 2 0 0 1-2-2v-4h1a2 2 0 1 0 0-4H4V6a2 2 0 0 1 2-2h4z" />
  </svg>
);

export const PluginIcon = ({ plugin, size = 'list' }: PluginIconProps) => {
  const className = size === 'sidebar' ? s.sidebar : s.list;
  if (plugin.hasIcon) {
    return (
      <img
        src={`/api/plugins/${encodeURIComponent(plugin.slug)}/icon`}
        alt=""
        className={className}
      />
    );
  }
  return <PuzzlePiece className={className} />;
};

// The same for a plugin in the catalog, whose icon sits at its own address.
export const RegistryPluginIcon = ({ url }: { url?: string }) =>
  url ? <img src={url} alt="" className={s.list} /> : <PuzzlePiece className={s.list} />;
