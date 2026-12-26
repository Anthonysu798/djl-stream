import { StoryFn, Meta } from '@storybook/nextjs';
import { action } from 'storybook/actions';
import { ActionButtonRow } from './ActionButtonRow';
import { ActionButton } from '../ActionButton/ActionButton';

const meta = {
  title: 'DJL Stream/Components/Action Buttons/Buttons Row',
  component: ActionButtonRow,
  parameters: {
    docs: {
      description: {
        component: `This is a horizontal row of buttons that could be statically created by the DJL Stream application (such as Notify, Follow) or are user-generated external actions (Donate, Learn more, etc).
        There can be any number of buttons, including zero. They should wrap if needed and handle resizing.`,
      },
    },
  },
} satisfies Meta<typeof ActionButtonRow>;

export default meta;

const Template: StoryFn<typeof ActionButtonRow> = args => {
  const { buttons } = args as any;
  return <ActionButtonRow>{buttons}</ActionButtonRow>;
};

const actions = [
  {
    url: 'https://github.com/Anthonysu798/djl-stream/blob/develop/docs/guide.md',
    title: 'Documentation',
    description: 'DJL Stream Documentation',
    icon: '/img/favicon/android-icon-512x512.png',
    color: '#5232c8',
    openExternally: false,
  },
  {
    url: 'https://example.com/donate',
    title: 'Support DJL Stream',
    description: 'Contribute to DJL Stream',
    icon: '/img/favicon/android-icon-512x512.png',
    color: '#2b4863',
    openExternally: false,
  },
];

const itemSelected = a => {
  console.log('itemSelected', a);
  action(a.title);
};

const buttons = actions.map(a => <ActionButton externalActionSelected={itemSelected} action={a} />);

export const Example1 = {
  render: Template,

  args: {
    buttons,
  },
};
