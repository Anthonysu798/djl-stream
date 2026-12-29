# Accessibility

What was checked so that people can use the site with a keyboard, a screen reader or a large zoom, and what is known not to work. The measure was WCAG 2.1, levels A and AA, which the AODA in Ontario and the standards under the Accessible Canada Act point to. This page is not a claim that the site conforms to it: nobody who depends on a screen reader has tested it yet, and no outside audit was made.

## What was checked

In December 2026, on a production build with two live channels:

- the start page, browse, a category, search, a live channel with its chat (as a guest, a viewer and the owner), an offline channel, following, sign-up with the code page, sign-in, password reset, all tabs of the settings and the dashboard, level, help, legal, and the operator's pages under `/admin/platform`;
- in English and Arabic (mirrored), dark and light, at 1440, 390 and 320 px.

## How

| Check                  | With                                                                                               |
| ---------------------- | -------------------------------------------------------------------------------------------------- |
| Rules                  | axe-core 4.12 in Chrome, on every page above, in seven combinations of theme, width and language   |
| Keyboard               | Chrome, by script: Tab through each page, with the name, the ring and the place of each stop       |
| Menus and dialogs      | Opened and closed with the keyboard: where the focus goes, Tab, Escape, and where it goes back to  |
| Chat, forms, player    | Two people in one chat, forms sent empty, the controls of the player, and what live regions say    |
| Contrast               | axe-core, and a calculation from the design tokens for both themes                                 |
| Zoom and small windows | 720 by 450 and 320 by 256 px, which are 200 % and 400 % of a window of 1440 by 900 or 1280 by 1024 |
| Reduced motion         | Nothing plays or moves by itself on the start page                                                 |

Two tests keep it that way: `web/tests/accessibility.test.tsx` runs axe-core over the most important pages, a form with errors and a dialog, and `web/tests/tokenContrast.test.ts` has the contrast of the colors. Storybook shows the findings of axe-core for each component.

## How it is meant to work

- **Single keys** (`c`, `/`, `m`, `f`, `i`, `9`, `0`, Space) can be turned off under "More actions" on any channel, for the whole site in that browser. A new one has to ask `hotkeysPaused()` in `web/utils/hotkeys.ts`.
- **The chat** does not read everything out. A screen reader hears messages with the reader's name and what happens to the reader. While the focus is on the list of messages it also hears the latest message, at most one in five seconds.
- **Fields** take their label, help and error from `Field` or, in the admin, `Field` and `DialogField`. Their edge is `--ui-line-control`, which holds 3:1.
- **Bars** that stay in place are part of `scroll-padding`, so that what gets the focus is not below them. In a window of at most 600 by 400 px they scroll away with the page.
- **Dialogs** give the focus back. One that is unmounted when it closes needs `useReturnFocus()`.

## Known not to work

- Live streams have no captions, unless the streamer's software puts them into the video, and there is no audio description. A recording has none either.
- The titles, the messages and the pictures of streamers are in whatever language and quality they chose. The language of such a text is not marked.
- The owner and the moderators of a channel pass a button on every message in view on the way through the chat with Tab.
- The emoji picker is a component of somebody else and was only checked for opening, closing and giving the focus back.
- The tooltips of the player name its keys until the page is loaded again, also after they were turned off.
- The parts of the admin outside `/admin/platform`, plugins, and custom styles and scripts of the operator were not checked. Colors changed under Appearance can take away the contrast.
- Only Chrome was used. How VoiceOver, NVDA, JAWS and TalkBack read the pages was not tried.
- The legal documents exist in English and French only, and say so.
