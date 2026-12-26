import Image from 'next/image';
import Link from 'next/link';
import { Reveal } from '@/components/ui/reveal';
import { Section } from '@/components/ui/section';
import { asset } from '@/lib/site';

const parts = [
  {
    name: 'A channel for everyone',
    text: 'Whoever signs up gets an address, a stream key, followers and a dashboard with numbers.',
  },
  {
    name: 'A chat for every channel',
    text: 'With moderators, bans, slow mode, blocked words and a level that people earn by taking part.',
  },
  {
    name: 'Bots stay out',
    text: 'The browser solves a small puzzle at sign-up, and throwaway email addresses are refused. No outside service is asked.',
  },
  {
    name: 'More than 90 languages',
    text: 'Each visitor picks one. Arabic, Hebrew and others that run from right to left mirror the whole site.',
  },
];

export const Platform = () => (
  <Section
    id="platform"
    title="A streaming site for your community"
    lead={
      <>
        People come to watch, sign up to chat and follow, and stream when they like. You decide who
        can join and how many can be live.{' '}
        <Link
          href="/docs/platform/"
          className="text-text underline decoration-line-strong underline-offset-4 transition-colors duration-150 hover:decoration-text"
        >
          What running one takes
        </Link>
      </>
    }
  >
    <Reveal>
      <div className="tray">
        <Image
          src={asset('/shots/start.webp')}
          width={1920}
          height={1200}
          alt="The start page of a site with six live channels: a DJ set with its chat at the top, a list of channels on the left and more live channels below."
          className="h-auto w-full"
        />
      </div>
    </Reveal>
    <ul className="mt-8 grid gap-x-10 gap-y-7 sm:grid-cols-2 md:mt-10 xl:grid-cols-4">
      {parts.map(({ name, text }) => (
        <li key={name} className="border-t pt-5">
          <h3 className="font-medium">{name}</h3>
          <p className="mt-1.5 max-w-sm text-[0.9375rem] text-text-2">{text}</p>
        </li>
      ))}
    </ul>
  </Section>
);
