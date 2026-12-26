import { ReactElement } from 'react';
import dynamic from 'next/dynamic';
import { ChannelSkeleton, ChannelView } from '../components/platform/channel/ChannelView';
import { useAddressName } from '../components/platform/links';
import { useSession } from '../components/platform/session';
import { PlatformLayout } from '../components/platform/Shell/PlatformLayout';

// The server's own stream. It has far more to load than the others.
const Main = dynamic(() => import('../components/layouts/Main/Main').then(mod => mod.Main), {
  ssr: false,
  loading: ChannelSkeleton,
});

const OWN_CHANNEL = 'main';

// Every channel of the site has this page, at /<username>.
export default function ChannelPage() {
  const handle = useAddressName();
  const { known, chatAccessToken } = useSession();

  if (!handle) return <ChannelSkeleton />;
  if (handle.toLowerCase() === OWN_CHANNEL) {
    return <Main session={known ? { chatAccessToken } : null} />;
  }
  // Another channel starts from nothing: its own player, chat and answers.
  return <ChannelView key={handle.toLowerCase()} handle={handle} />;
}

ChannelPage.getLayout = function getLayout(page: ReactElement) {
  return <PlatformLayout frame="wide">{page}</PlatformLayout>;
};
