import { Guard } from '@/components/ui/guard';
import { Section } from '@/components/ui/section';
import { Carousel } from './gallery/carousel';
import { takenFrom } from './gallery/shots';

export const Gallery = () => (
  <Section
    id="gallery"
    title="See the real thing"
    lead={`Screenshots of version ${takenFrom}, taken during a test stream. Select one to see it larger.`}
  >
    <Guard>
      <Carousel />
    </Guard>
  </Section>
);
