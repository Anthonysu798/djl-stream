import { Section } from '@/components/ui/section';
import { Table } from './compare/table';

export const Compare = () => (
  <Section
    id="compare"
    title="Is running your own right for you?"
    lead="It gives you control and hands you some work. Here is both, next to a hosted platform and to putting a server together from separate parts."
  >
    <Table />
  </Section>
);
