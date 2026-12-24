import { ButtonLink } from '@/components/ui/button';
import { GoLiveButton } from './go-live-button';
import { Lamp } from './lamp';
import { Stage } from './stage';

export const Hero = () => (
  <section aria-labelledby="hero-title" className="relative isolate pt-28 md:pt-34">
    <Lamp />
    <div className="shell">
      <h1
        id="hero-title"
        className="max-w-[12.5em] text-[clamp(2.75rem,0.9rem+7.4vw,7rem)] leading-[0.96] tracking-[-0.05em]"
      >
        The live streaming server you own
      </h1>
      <div className="mt-6 flex flex-wrap items-end justify-between gap-x-16 gap-y-6 md:mt-8">
        <p className="max-w-[36rem] text-lg text-text-2 md:text-xl md:leading-relaxed">
          Run one program and point OBS at it. Your audience gets a page with a player and chat, and
          no platform stands in between.
        </p>
        <div className="flex flex-wrap gap-3">
          <ButtonLink href="/#install" size="lg">
            Install it
          </ButtonLink>
          <GoLiveButton />
        </div>
      </div>
      <div id="stage" className="mt-10 scroll-mt-24 md:mt-14">
        <Stage />
      </div>
    </div>
  </section>
);
