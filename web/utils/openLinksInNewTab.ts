import { MouseEvent } from 'react';

// What people write, in chat or on the page of a channel, can link anywhere. Put
// this on what holds it as onClickCapture: links open in a tab of their own, so
// that nobody loses the stream, and the other site is not told where they came
// from. It runs as late as the click, because the text can change at any time.
export const openLinksInNewTab = (event: MouseEvent) => {
  const link = (event.target as Element).closest?.('a[href]');
  if (!(link instanceof HTMLAnchorElement) || link.target) return;
  if (link.getAttribute('href').startsWith('#')) return;
  link.target = '_blank';
  link.relList.add('noopener', 'noreferrer');
};

// The same for what also has links to other pages of the site, which stay in the
// tab.
export const openOtherSitesInNewTab = (event: MouseEvent) => {
  const link = (event.target as Element).closest?.('a[href]');
  if (link instanceof HTMLAnchorElement && link.origin !== window.location.origin) {
    openLinksInNewTab(event);
  }
};
