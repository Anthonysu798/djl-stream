import { ButtonLink } from '@/components/ui/button';
import { Guard } from '@/components/ui/guard';
import { GoLiveButton } from './go-live-button';
import { Lamp } from './lamp';
import { Stage } from './stage';

export const Hero = () => (
  <section aria-labelledby="hero-title" className="relative isolate pt-26 md:pt-30">
    <Lamp />
    <div className="shell">
      <h1
        id="hero-title"
        className="max-w-[12.5em] text-[clamp(2.75rem,1.2rem+5.6vw,5.75rem)] leading-[0.96] tracking-[-0.05em]"
      >
        The live streaming platform you own
      </h1>
      <div className="mt-6 flex flex-wrap items-end justify-between gap-x-16 gap-y-6 md:mt-8">
        <p className="max-w-[36rem] text-lg text-text-2 md:text-xl md:leading-relaxed">
          Run one program on your server. People sign up, get a channel with a chat of its own and
          stream to it from OBS. Visitors see who is live.
        </p>
        <div className="flex flex-wrap gap-3">
          <ButtonLink href="/#install" size="lg">
            Install it
          </ButtonLink>
          <GoLiveButton />
        </div>
      </div>
    </div>
    <div id="stage" className="shell mt-8 scroll-mt-24 md:mt-10 min-[1800px]:max-w-[93rem]">
      <Guard>
        <Stage />
      </Guard>
    </div>
  </section>
);
