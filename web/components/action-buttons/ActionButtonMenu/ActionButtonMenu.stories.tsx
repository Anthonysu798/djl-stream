import { StoryFn, Meta } from '@storybook/nextjs';
import { action } from 'storybook/actions';
import { ActionButtonMenu } from './ActionButtonMenu';

const meta = {
  title: 'DJL Stream/Components/Action Buttons/Action Menu',
  component: ActionButtonMenu,
  parameters: {},
  decorators: [
    Story => (
      <>
        {/* The component sizes itself to its parent (height 100%), which in
            the app is the fixed-height action button row. Standalone it
            collapses to its content, so mirror the row here. */}
        <div style={{ height: 40, display: 'flex' }}>
          <Story />
        </div>
      </>
    ),
  ],
} satisfies Meta<typeof ActionButtonMenu>;

export default meta;

const itemSelected = a => {
  console.log('itemSelected', a);
  action(a.title);
};

const Template: StoryFn<typeof ActionButtonMenu> = args => (
  <ActionButtonMenu {...args} externalActionSelected={a => itemSelected(a)} />
);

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

export const Example = {
  render: Template,

  args: {
    actions,
  },
};

export const ShowFollowExample = {
  render: Template,

  args: {
    actions,
    showFollowItem: true,
  },
};

export const ShowNotifyExample = {
  render: Template,

  args: {
    actions,
    showNotifyItem: true,
  },
};

export const ShowNotifyAndFollowExample = {
  render: Template,

  args: {
    actions,
    showNotifyItem: true,
    showFollowItem: true,
  },
};
