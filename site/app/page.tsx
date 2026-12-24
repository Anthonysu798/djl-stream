import type { Metadata } from 'next';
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
import { Steps } from '@/components/sections/steps';
import { absolute, site } from '@/lib/site';

export const metadata: Metadata = {
  title: { absolute: site.title },
  alternates: { canonical: absolute('/') },
  openGraph: { url: absolute('/'), title: site.title, description: site.description },
};

const Home = () => (
  <>
    <Hero />
    <Facts />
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
