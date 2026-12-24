import { Guard } from '@/components/ui/guard';
import { Section } from '@/components/ui/section';
import { Demo } from './control-room/demo';

export const ControlRoom = () => (
  <Section
    id="control"
    title="Both sides of the stream"
    lead="Viewers get a page with the picture and a chat. You get an admin that shows how it is going and lets you step in. Change something on one side and watch the other."
  >
    <Guard>
      <Demo />
    </Guard>
  </Section>
);
