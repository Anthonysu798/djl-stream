import { Hero } from '@/components/hero/hero';
import { Agents } from '@/components/sections/agents';
import { Compare } from '@/components/sections/compare';
import { ControlRoom } from '@/components/sections/control-room';
import { Developers } from '@/components/sections/developers';
import { Facts } from '@/components/sections/facts';
import { Faq } from '@/components/sections/faq';
import { Features } from '@/components/sections/features';
import { Gallery } from '@/components/sections/gallery';
import { Install } from '@/components/sections/install';
import { Platform } from '@/components/sections/platform';
import { Steps } from '@/components/sections/steps';
import { SoftwareApplicationJsonLd } from '@/components/seo/json-ld';
import { pageMetadata } from '@/components/seo/metadata';
import { site } from '@/lib/site';

export const metadata = pageMetadata({
  path: '/',
  title: site.title,
  description: site.description,
  bare: true,
});

const Home = () => (
  <>
    <SoftwareApplicationJsonLd />
    <Hero />
    <Facts />
    <Platform />
    <Steps />
    <ControlRoom />
    <Features />
    <Gallery />
    <Developers />
    <Agents />
    <Compare />
    <Faq />
    <Install />
  </>
);

export default Home;
