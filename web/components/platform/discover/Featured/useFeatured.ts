import { useEffect, useState } from 'react';
import { ChannelCard } from '../../../../interfaces/platform';
import { pickFeatured } from './keepOrder';

// The channels at the top of the home page. A refresh changes who is watched
// most. The pictures must not trade places under somebody's pointer because of
// that, and nobody's preview may turn into another channel.
export const useFeatured = (live: ChannelCard[]): ChannelCard[] => {
  const [order, setOrder] = useState<string[]>([]);
  const featured = pickFeatured(live, order);
  const handles = featured.map(({ handle }) => handle).join(' ');
  useEffect(() => setOrder(handles.split(' ')), [handles]);
  return featured;
};
