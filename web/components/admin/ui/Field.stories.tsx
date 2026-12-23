import { useState } from 'react';
import { Button, Input, Switch } from 'antd';
import { Meta, StoryObj } from '@storybook/nextjs';
import { Panel } from './AdminPage';
import { Field, FieldFooter } from './Field';

const meta = {
  title: 'DJL Stream/Admin/Field',
  component: Field,
} satisfies Meta<typeof Field>;

export default meta;
type Story = StoryObj<typeof meta>;

const Demo = () => {
  const [value, setValue] = useState('Harbour Sessions');
  return (
    <Panel title="Stream">
      <Field
        label="Name"
        tip="Shown at the top of your page and when the link is shared."
        htmlFor="demo-name"
        required
        footer={
          <FieldFooter open={value !== 'Harbour Sessions'}>
            <Button size="small" onClick={() => setValue('Harbour Sessions')}>
              Reset
            </Button>
            <Button size="small" type="primary">
              Save
            </Button>
          </FieldFooter>
        }
      >
        <Input id="demo-name" value={value} onChange={e => setValue(e.target.value)} />
      </Field>
      <Field label="Chat" tip="Let viewers talk to each other." labelId="demo-chat" compact>
        <Switch defaultChecked aria-labelledby="demo-chat" />
      </Field>
      <Field label="Welcome message" htmlFor="demo-welcome" stacked>
        <Input.TextArea id="demo-welcome" rows={3} />
      </Field>
    </Panel>
  );
};

export const Settings: Story = {
  args: { children: null },
  render: () => <Demo />,
};
