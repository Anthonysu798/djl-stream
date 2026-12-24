import { Section } from '@/components/ui/section';
import { Carousel } from './gallery/carousel';

export const Gallery = () => (
  <Section
    id="gallery"
    title="See the real thing"
    lead="Screenshots of version 0.4.0, taken during a test stream. Select one to see it larger."
  >
    <Carousel />
  </Section>
);
