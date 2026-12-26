import { ChannelCard } from '../../../../interfaces/platform';

// How many channels take turns at the top of the home page.
export const FEATURED = 5;

// The channels in the order they had, with new ones at the end.
export const keepOrder = (handles: string[], channels: ChannelCard[]): ChannelCard[] => {
  const place = (handle: string) => {
    const index = handles.indexOf(handle);
    return index < 0 ? handles.length : index;
  };
  return [...channels].sort((a, b) => place(a.handle) - place(b.handle));
};

// Who may be at the top: the most watched, and channels for adults only when
// there is nobody else. Who is there already stays until the stream ends.
export const pickFeatured = (live: ChannelCard[], shown: string[] = []): ChannelCard[] => {
  const forAll = live.filter(({ mature }) => !mature);
  return keepOrder(shown, forAll.length > 0 ? forAll : live).slice(0, FEATURED);
};
