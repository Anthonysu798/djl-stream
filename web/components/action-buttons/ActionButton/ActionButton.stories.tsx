import { StoryFn, Meta } from '@storybook/nextjs';
import { action } from 'storybook/actions';
import { ActionButton } from './ActionButton';

const meta = {
  title: 'DJL Stream/Components/Action Buttons/Single button',
  component: ActionButton,
  parameters: {
    docs: {
      description: {
        component: `An **Action Button** or **External Action Button** is a button that is used to trigger either an internal or external action. Many will show a modal, but they can also open a new tab to allow navigating to external pages. They are rendered horizontally within the Action Button Row.`,
      },
    },
  },
} satisfies Meta<typeof ActionButton>;

export default meta;

const itemSelected = a => {
  console.log('itemSelected', a);
  action(a.title);
};

const Template: StoryFn<typeof ActionButton> = args => (
  <ActionButton externalActionSelected={itemSelected} {...args} />
);

export const Example1 = {
  render: Template,

  args: {
    action: {
      url: 'https://github.com/Anthonysu798/djl-stream/blob/develop/docs/guide.md',
      title: 'Documentation',
      description: 'DJL Stream Documentation',
      icon: '/img/favicon/android-icon-512x512.png',
      color: '#5232c8',
      openExternally: false,
    },
  },
};

export const Example2 = {
  render: Template,

  args: {
    action: {
      url: 'https://example.com/donate',
      title: 'Support DJL Stream',
      description: 'Contribute to DJL Stream',
      icon: '/img/favicon/android-icon-512x512.png',
      color: '#2b4863',
      openExternally: false,
    },
  },
};
