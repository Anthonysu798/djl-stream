import Image from 'next/image';
import { asset } from '@/lib/site';

// The parts of a go-live post, in the order the server writes them.
export const Fediverse = () => (
  <div className="mt-auto rounded-control bg-bg p-4 md:p-5">
    <div className="flex items-center gap-3">
      <Image
        src={asset('/img/mark.png')}
        width={40}
        height={40}
        alt=""
        className="size-10 rounded-chip bg-raised object-contain p-1.5"
      />
      <div className="min-w-0 leading-snug">
        <p className="font-medium">Lamplight Radio</p>
        <p className="truncate text-[0.8125rem] text-text-3">@lamplight@stream.example.com</p>
      </div>
    </div>
    <div className="mt-3 grid gap-1 text-[0.9375rem]">
      <p>I’ve gone live!</p>
      <p>Side B: two hours of dub and tape loops</p>
      <p className="text-text-2">#music #vinyl #ambient</p>
      <p className="truncate text-text-2 underline decoration-line-strong underline-offset-4">
        https://stream.example.com
      </p>
    </div>
    <Image
      src={asset('/shots/still.webp')}
      width={960}
      height={540}
      alt="The still that comes with the post: a low sun over dark hills."
      className="mt-4 aspect-[2.2] w-full rounded-chip object-cover"
    />
  </div>
);
