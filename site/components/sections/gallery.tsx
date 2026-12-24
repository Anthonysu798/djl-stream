import { Section } from '@/components/ui/section';
import { site } from '@/lib/site';
import { Carousel } from './gallery/carousel';

export const Gallery = () => (
  <Section
    id="gallery"
    title="See the real thing"
    lead={`Screenshots of version ${site.version}, taken during a test stream. Select one to see it larger.`}
  >
    <Carousel />
  </Section>
);
