import { Guard } from '@/components/ui/guard';
import { Section } from '@/components/ui/section';
import { Table } from './compare/table';

export const Compare = () => (
  <Section
    id="compare"
    title="Is running your own right for you?"
    lead="Here is how it compares with a hosted platform and with building your own from parts."
  >
    <Guard>
      <Table />
    </Guard>
  </Section>
);
