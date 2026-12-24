import type { ReactNode } from 'react';
import { Reveal } from '@/components/ui/reveal';
import { Section } from '@/components/ui/section';
import { cn } from '@/lib/cn';
import { Appearance } from './features/appearance';
import { Chat } from './features/chat';
import { Embeds } from './features/embeds';
import { Health } from './features/health';
import { Notifications } from './features/notifications';
import { Qualities } from './features/qualities';
import { TryIt } from './features/try-it';

type TileProps = {
  title: string;
  text: string;
  className?: string;
  // Words and demo side by side once there is room.
  wide?: boolean;
  children: ReactNode;
};

const Tile = ({ title, text, className, wide, children }: TileProps) => (
  <Reveal className={cn('min-w-0', className)}>
    <article
      className={cn(
        'panel flex h-full flex-col gap-5 p-5 md:gap-6 md:p-7',
        wide && 'lg:flex-row lg:items-center lg:gap-14',
      )}
    >
      <div className={cn(wide && 'lg:w-72 lg:shrink-0')}>
        <h3 className="text-xl tracking-[-0.015em]">{title}</h3>
        <p className="mt-2 max-w-md text-[0.9375rem] text-text-2">{text}</p>
      </div>
      {children}
    </article>
  </Reveal>
);

const grid = 'grid grid-cols-[minmax(0,1fr)] gap-4 lg:grid-cols-12';

export const Features = () => (
  <Section
    id="features"
    title="What you get with the server"
    lead="All of this is in the one program. Try the controls: they use the names, ranges and messages of the real settings, with made-up people and numbers."
  >
    <div className={grid}>
      <Tile
        title="Chat, and who gets to use it"
        text="Decide who can write before a crowd arrives. Moderators you choose can hide messages and block people right from your page."
        className="lg:col-span-7"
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
        className="lg:col-span-12"
        wide
      >
        <TryIt about="choose video qualities">
          <Qualities />
        </TryIt>
      </Tile>
    </div>

    <Reveal className="my-12 flex flex-col gap-5 md:my-16 md:gap-8">
      <div className="gap-x-16 lg:flex lg:items-end lg:justify-between">
        <h3 className="text-2xl tracking-[-0.02em] md:text-[2rem] md:leading-tight">
          Your colors, your CSS
        </h3>
        <p className="mt-2 max-w-lg text-text-2">
          Pick colors and corners in the admin. When that is not enough, write CSS against variables
          that stay stable.
        </p>
      </div>
      <TryIt about="change the colors of a page">
        <Appearance />
      </TryIt>
    </Reveal>

    <div className={grid}>
      <Tile
        title="On your website too"
        text="The player and the chat each have an address for an iframe."
        className="lg:col-span-7"
      >
        <TryIt about="see what you can embed">
          <Embeds />
        </TryIt>
      </Tile>
      <Tile
        title="Tell people when you go live"
        text="Three ways, each optional. Your server has its own address on the Fediverse, so people can follow it from Mastodon."
        className="lg:col-span-5"
      >
        <Notifications />
      </Tile>
    </div>
  </Section>
);
