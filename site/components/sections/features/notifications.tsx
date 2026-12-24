import { BrowserIcon, DiscordIcon, MastodonIcon } from '@hugeicons/core-free-icons';
import Image from 'next/image';
import { Icon } from '@/components/ui/icon';
import { asset } from '@/lib/site';

const channels = [
  {
    icon: BrowserIcon,
    name: 'In the browser',
    text: 'Visitors turn it on from your page. Needs HTTPS.',
  },
  {
    icon: DiscordIcon,
    name: 'On Discord',
    text: 'A message in your channel. Paste the address of a webhook.',
  },
  {
    icon: MastodonIcon,
    name: 'On the Fediverse',
    text: 'A post to your followers. Needs HTTPS on port 443.',
  },
];

export const Notifications = () => (
  <div className="grid flex-1 items-center gap-x-12 gap-y-7 md:grid-cols-[minmax(0,1fr)_minmax(0,1fr)]">
    <ul className="divide-y">
      {channels.map(({ icon, name, text }) => (
        <li key={name} className="flex gap-4 py-3.5 first:pt-0 last:pb-0">
          <Icon icon={icon} size={22} className="mt-0.5 shrink-0 text-text-2" />
          <div>
            <p className="font-medium">{name}</p>
            <p className="text-[0.875rem] text-text-2">{text}</p>
          </div>
        </li>
      ))}
    </ul>
    <figure className="dots grid min-h-52 place-items-center self-stretch rounded-control bg-bg p-5">
      <div className="flex w-full max-w-sm items-center gap-3.5 rounded-control bg-raised p-3.5 shadow-(--shadow-panel)">
        <Image
          src={asset('/img/mark.png')}
          width={44}
          height={44}
          alt=""
          className="size-11 shrink-0 rounded-chip bg-bg object-contain p-1.5"
        />
        <div className="min-w-0 flex-1 leading-snug">
          <p className="flex items-baseline justify-between gap-3">
            <span className="truncate font-medium">Lamplight Radio</span>
            <span className="text-[0.8125rem] text-text-2">now</span>
          </p>
          <p className="text-[0.9375rem] text-text-2">On air, come and listen</p>
        </div>
      </div>
      <figcaption className="sr-only">
        A browser notification: the name of the server and a message you write yourself.
      </figcaption>
    </figure>
  </div>
);
