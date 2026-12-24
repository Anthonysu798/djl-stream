# Design

The visual system for DJL Stream. Components read the `--ui-*` layer in `web/styles/globals.scss`; nothing hard-codes a color.

## World

A dark room with one lamp on. Warm near-black surfaces lit from above, paper-white controls, and ember reserved for the moment something is live. The admin also has a daylight theme.

## Color

| Role           | Token                                         | Notes                                                  |
| -------------- | --------------------------------------------- | ------------------------------------------------------ |
| Page           | `--ui-bg`                                     | Warm near-black; warm grey-white in light              |
| Panel          | `--ui-surface`                                | Everything content sits on                             |
| Tray           | `--ui-tray`                                   | Outer frame around an inset panel                      |
| Control        | `--ui-raised`, `--ui-raised-hover`            | Inputs, secondary buttons                              |
| Floating       | `--ui-overlay` + `--ui-shadow-overlay`        | Menus, popovers, dialogs                               |
| Text           | `--ui-text`, `-2`, `-3`                       | `-3` only for short metadata                           |
| Lines          | `--ui-line`, `--ui-line-strong`               | Hairlines, never heavier than 1px                      |
| Primary action | `--ui-action`, `--ui-on-action`               | Paper on black; ink on white                           |
| On air         | `--ui-live`, `--ui-on-live`, `--ui-live-tint` | **Live state only.** Never a button, link or selection |
| Status         | `--ui-ok`, `--ui-warning`, `--ui-error`       | Always with a word or icon                             |
| Charts         | `--ui-series-1..4`                            | Series 1 is ember: live audience only                  |

The `--theme-*` and `--color-djl-*` variables are a public contract used by streamers' custom CSS and by plugins. Keep them.

## Type

Geist throughout; Geist Mono for timecodes, stream keys, tokens and logs, nowhere else. Sentence case. No uppercase tracked labels. Page titles 1.75rem/600, panel titles 1rem/600, body 0.9375rem, meta 0.8125rem. Figures that change use tabular numerals.

## Surface

- **Lit edge.** Raised surfaces carry `--ui-edge-light`, one hairline of light on top.
- **Tray.** Things to look at (video, charts, previews) sit in a double-edged frame: `Panel inset`. Outer radius equals inner radius plus the gap. Things to fill in use a plain `Panel`.
- **Radius.** 8 chip, 12 control, 20 panel, pill for buttons and filters.
- **Dot field.** `DotField` grounds empty and waiting states. Not a wallpaper.
- Never a card inside a card, a colored side stripe, gradient text, or a glow without a live source.

## Motion

| Token             | Use                                     |
| ----------------- | --------------------------------------- |
| `--ui-fast` 120ms | Hover, press, color                     |
| `--ui-base` 180ms | Menus, toggles, small moves             |
| `--ui-slow` 280ms | Dialogs, panels, layout                 |
| `--ui-ease-out`   | Entering                                |
| `--ui-spring`     | Position and size changes, no overshoot |

Presses scale to 0.97. Exits are faster than entrances. Numbers roll. Icons that change state cross-fade with a slight blur. Charts wipe in once. Repeated or keyboard-driven actions do not animate. Everything collapses to instant or a fade under `prefers-reduced-motion`.

The border beam marks one thing: the player frame while the stream is live, or a control while the server is working on it.

## Components

| Need                  | Use                                                            |
| --------------------- | -------------------------------------------------------------- |
| Admin page top        | `PageHeader`                                                   |
| Group of content      | `Panel`, `Panel inset`, `Panel flush` for tables               |
| Related figures       | `MetricGroup` + `Metric`, with `RollingNumber` and `Sparkline` |
| Nothing here yet      | `EmptyState`                                                   |
| Chart over time       | `TimeSeriesChart`                                              |
| On-air state          | `LiveBadge`                                                    |
| Sign-in               | `SignInScreen`, `SignedOutDialog` over a page in use           |
| Wait of unknown shape | `Loader`                                                       |
| Filters and views     | `arc/segmented-control`, counts in `accessory`                 |
| Result of an action   | `useToastStack()`                                              |
| Something is wrong    | `ServerWarningBanner` in the shell, one line and what to do    |
| Icons                 | `Icon` with Hugeicons stroke-rounded; no other set             |

Ant Design supplies form controls, tables, dialogs and menus, themed in `web/components/theme/AntdProvider.tsx`.

## Sources

Component code and ideas come from Arc UI, Evil Charts, Bencho, Libraries.dev and Transitions.dev under the licences in `THIRD-PARTY-NOTICES.md`. Kobra and HorizonX were studied for feel only; none of their source is here.
