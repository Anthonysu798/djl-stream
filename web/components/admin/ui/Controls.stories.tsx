import { useState } from 'react';
import { Meta, StoryObj } from '@storybook/nextjs';
import { Panel } from './AdminPage';
import { ChoiceCards } from './ChoiceCards';
import { CodeEditor } from './CodeEditor';
import { Disclosure } from './Disclosure';
import { ImageUpload } from './ImageUpload';
import { SliderField } from './SliderField';

const meta = {
  title: 'DJL Stream/Admin/Controls',
} satisfies Meta;

export default meta;
type Story = StoryObj<typeof meta>;

const LEVELS = ['Lowest', 'Low', 'Medium', 'High', 'Highest'];

const SliderDemo = () => {
  const [level, setLevel] = useState(2);
  return (
    <Panel title="Latency">
      <SliderField
        label="Latency level"
        tip="How far viewers are behind you."
        value={level}
        min={0}
        max={4}
        step={null}
        stops={[0, 1, 2, 3, 4]}
        reading={LEVELS[level]}
        note="The level in words"
        startLabel="Less delay"
        endLabel="More stable"
        onChange={setLevel}
      />
    </Panel>
  );
};

const ChoiceDemo = () => {
  const [value, setValue] = useState('never');
  return (
    <ChoiceCards
      label="Autoplay"
      value={value}
      onChange={setValue}
      choices={[
        { value: 'never', label: 'Never', description: 'Viewers press play.' },
        { value: 'always', label: 'Always', description: 'Starts when the page opens.' },
      ]}
    />
  );
};

const EditorDemo = () => {
  const [value, setValue] = useState('## What to expect\n\n- **Sundays, 20:00** Ambient and dub\n');
  return (
    <CodeEditor aria-label="Page content" language="markdown" value={value} onChange={setValue} />
  );
};

const UploadDemo = () => {
  const [preview, setPreview] = useState('/img/favicon/android-icon-192x192.png');
  return (
    <ImageUpload
      name="logo"
      label="Logo"
      tip="A square image of at least 256 by 256 pixels."
      preview={preview}
      previewAlt="Current logo"
      accept={['image/png', 'image/jpeg', 'image/svg+xml']}
      maxSize={2 * 1024 * 1024}
      busy={false}
      status={null}
      onStatus={() => null}
      onUpload={async dataUrl => setPreview(dataUrl)}
    />
  );
};

export const Slider: Story = { render: () => <SliderDemo /> };
export const Choices: Story = { render: () => <ChoiceDemo /> };
export const Editor: Story = { render: () => <EditorDemo /> };
export const Upload: Story = { render: () => <UploadDemo /> };
export const Folded: Story = {
  render: () => (
    <Disclosure title="Advanced settings" description="Hardware encoding.">
      Rarely needed settings go here.
    </Disclosure>
  ),
};
