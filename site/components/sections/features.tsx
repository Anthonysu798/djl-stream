import type { ReactNode } from 'react';
import { Reveal } from '@/components/ui/reveal';
import { Section } from '@/components/ui/section';
import { cn } from '@/lib/cn';
import { Appearance } from './features/appearance';
import { Chat } from './features/chat';
import { Embeds } from './features/embeds';
import { Fediverse } from './features/fediverse';
import { Health } from './features/health';
import { Notifications } from './features/notifications';
import { Qualities } from './features/qualities';

type TileProps = {
  title: string;
  text: string;
  className?: string;
  // Words and picture side by side once there is room.
  wide?: boolean;
  children: ReactNode;
};

const Tile = ({ title, text, className, wide, children }: TileProps) => (
  <Reveal className={cn('min-w-0', className)}>
    <article
      className={cn(
        'panel flex h-full flex-col gap-6 overflow-hidden p-5 md:p-7',
        wide && 'lg:flex-row lg:gap-12',
      )}
    >
      <div className={cn(wide && 'lg:w-64 lg:shrink-0')}>
        <h3 className="text-xl tracking-[-0.015em]">{title}</h3>
        <p className="mt-2 max-w-md text-[0.9375rem] text-text-2">{text}</p>
      </div>
      <div className="flex min-w-0 flex-1 flex-col">{children}</div>
    </article>
  </Reveal>
);

export const Features = () => (
  <Section
    id="features"
    title="What you get with the server"
    lead="All of this is in the one program. Try the controls: they use the names, ranges and messages of the real settings, with made-up people and numbers."
  >
    <div className="grid grid-cols-[minmax(0,1fr)] gap-4 lg:grid-cols-12">
      <Tile
        title="Chat, and who gets to use it"
        text="Decide who can write before a crowd arrives. Moderators you choose can hide messages and block people right from your page."
        className="lg:col-span-7 lg:row-span-2"
      >
        <Chat />
      </Tile>
      <Tile
        title="Stream health"
        text="Players report how playback goes, so you see trouble before someone writes about it."
        className="lg:col-span-5"
      >
        <Health />
      </Tile>
      <Tile
        title="Video qualities"
        text="Offer several, or pass your broadcast on untouched. Each one is encoded while you are live."
        className="lg:col-span-5"
      >
        <Qualities />
      </Tile>
      <Tile
        title="Your colors, your CSS"
        text="Pick colors and corners in the admin. When that is not enough, write CSS against variables that stay stable."
        className="lg:col-span-12"
        wide
      >
        <Appearance />
      </Tile>
      <Tile
        title="Followable from Mastodon"
        text="Your server has its own address on the Fediverse. Followers get a post when you go live."
        className="lg:col-span-5"
      >
        <Fediverse />
      </Tile>
      <Tile
        title="On your website too"
        text="The player and the chat each have an address for an iframe."
        className="lg:col-span-7"
      >
        <Embeds />
      </Tile>
      <Tile
        title="Word that you are live"
        text="Three ways to tell people, each optional."
        className="lg:col-span-12"
        wide
      >
        <Notifications />
      </Tile>
    </div>
  </Section>
);
