import type { ReactNode } from 'react';
import { Guard } from '@/components/ui/guard';
import { Reveal } from '@/components/ui/reveal';
import { Section } from '@/components/ui/section';
import { cn } from '@/lib/cn';
import { Appearance } from './features/appearance';
import { Chat } from './features/chat';
import { Embeds } from './features/embeds';
import { Health } from './features/health';
import { Notifications } from './features/notifications';
import { Private } from './features/private';
import { Recordings } from './features/recordings';
import { TryIt } from './features/try-it';

type TileProps = {
  title: string;
  text: string;
  className?: string;
  children: ReactNode;
};

const Tile = ({ title, text, className, children }: TileProps) => (
  <Reveal className={cn('min-w-0', className)}>
    <article className="panel flex h-full flex-col gap-5 p-5 md:p-6 lg:p-7">
      <div>
        <h3 className="text-xl tracking-[-0.015em]">{title}</h3>
        <p className="mt-2 max-w-xl text-[0.9375rem] text-text-2">{text}</p>
      </div>
      <Guard>{children}</Guard>
    </article>
  </Reveal>
);

const grid = 'grid grid-cols-[minmax(0,1fr)] gap-4 md:grid-cols-12';

export const Features = () => (
  <Section
    id="features"
    title="What your own channel can do"
    lead="The channel of the site itself is yours, and you set it up in the admin. Try the controls: they use the names, ranges and messages of the real settings, with made-up people and numbers."
  >
    <div className={grid}>
      <Tile
        title="Private, with one password"
        text="For a family, a class or a rehearsal. Without the password nobody gets your own channel, its chat or its video, as long as your own server sends it. The channels of other people stay open."
        className="md:col-span-12 lg:col-span-7"
      >
        <Private />
      </Tile>
      <Tile
        title="Keep your shows"
        text="Turn on recording, and every stream is kept as an MP4 on the disk of your server, in the quality your software sends. This is for your own channel, and only you get the files."
        className="md:col-span-6 lg:col-span-5"
      >
        <TryIt about="work out the space for a recording">
          <Recordings />
        </TryIt>
      </Tile>
      <Tile
        title="Stream health"
        text="Players report how playback goes, so you see trouble before someone writes about it. The admin also warns about a full disk, a busy processor or a refused broadcast."
        className="md:col-span-6 lg:col-span-5"
      >
        <TryIt about="see how healthy a stream is">
          <Health />
        </TryIt>
      </Tile>
      <Tile
        title="Chat, on your terms"
        text="Block words, and let newcomers read before they write. Moderators you choose can hide messages, time people out and block them right from your channel."
        className="md:col-span-12 lg:col-span-7"
      >
        <TryIt about="set rules for a chat">
          <Chat />
        </TryIt>
      </Tile>
    </div>

    <Reveal className="my-12 flex flex-col gap-5 md:gap-7">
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
        <Guard>
          <Appearance />
        </Guard>
      </TryIt>
    </Reveal>

    <div className={grid}>
      <Tile
        title="On your website too"
        text="The player and the chat each have an address for an iframe."
        className="md:col-span-12 lg:col-span-7"
      >
        <TryIt about="see what you can embed">
          <Embeds />
        </TryIt>
      </Tile>
      <Tile
        title="Tell people when you go live"
        text="Three ways, each optional. Your server has its own address on the Fediverse, so people can follow it from Mastodon."
        className="md:col-span-12 lg:col-span-5"
      >
        <Notifications />
      </Tile>
    </div>
  </Section>
);
