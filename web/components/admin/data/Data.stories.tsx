import { useState } from 'react';
import { Meta, StoryObj } from '@storybook/nextjs';
import { Button } from 'antd';
import { Delete02Icon, ViewOffSlashIcon } from '@hugeicons/core-free-icons';
import { Icon } from '../../ui/Icon/Icon';
import { Panel } from '../ui/AdminPage';
import { CheckRows } from './CheckRows';
import { confirmAction } from './confirmAction';
import { DataColumn, DataTable } from './DataTable';
import { NoMatches } from './NoMatches';
import { Peer } from './Peer';
import { Pill, PillGroup } from './Pill';
import { RowAction, RowActions } from './RowActions';
import { SecretValue } from './SecretValue';
import { SelectionBar } from './SelectionBar';
import { SearchField, Toolbar } from './Toolbar';
import { UploadQueue } from './UploadQueue';
import { UserAvatar } from './UserAvatar';

type Person = { id: string; name: string; color: number; role?: string; said: number };

const people: Person[] = [
  { id: '1', name: 'marlow', color: 1, role: 'Moderator', said: 1204 },
  { id: '2', name: 'Ines K', color: 4, said: 86 },
  { id: '3', name: 'tapehead', color: 6, said: 3 },
];

const columns: DataColumn<Person>[] = [
  {
    title: 'Name',
    key: 'name',
    narrow: 'lead',
    render: (_, person) => (
      <PillGroup>
        <UserAvatar name={person.name} color={person.color} />
        {person.name}
        {person.role && <Pill>{person.role}</Pill>}
      </PillGroup>
    ),
  },
  { title: 'Messages', dataIndex: 'said', key: 'said' },
  {
    key: 'actions',
    width: 80,
    narrow: 'actions',
    render: () => (
      <RowActions>
        <RowAction danger icon={Delete02Icon} label="Delete" />
      </RowActions>
    ),
  },
];

const meta = {
  title: 'DJL Stream/Admin/Data',
} satisfies Meta;

export default meta;
type Story = StoryObj;

export const Table: Story = {
  render: () => (
    <Panel flush>
      <DataTable columns={columns} dataSource={people} rowKey="id" />
    </Panel>
  ),
};

export const TableLoading: Story = {
  render: () => (
    <Panel flush>
      <DataTable loading columns={columns} dataSource={[]} rowKey="id" />
    </Panel>
  ),
};

const Searchable = () => {
  const [query, setQuery] = useState('nobody');
  const rows = people.filter(person => person.name.toLowerCase().includes(query.toLowerCase()));
  return (
    <Panel flush>
      <Toolbar>
        <SearchField label="Search people" value={query} onChange={setQuery} />
      </Toolbar>
      <DataTable
        columns={columns}
        dataSource={rows}
        rowKey="id"
        empty={<NoMatches onClear={() => setQuery('')} />}
      />
    </Panel>
  );
};

export const NothingFound: Story = { render: () => <Searchable /> };

const Selectable = () => {
  const [selected, setSelected] = useState<React.Key[]>(['1', '2']);
  return (
    <>
      <Panel flush>
        <DataTable
          columns={columns}
          dataSource={people}
          rowKey="id"
          rowSelection={{ selectedRowKeys: selected, onChange: setSelected }}
        />
      </Panel>
      <SelectionBar count={selected.length} onClear={() => setSelected([])}>
        <Button type="text" icon={<Icon icon={ViewOffSlashIcon} size={16} />}>
          Hide
        </Button>
      </SelectionBar>
    </>
  );
};

export const Selection: Story = { render: () => <Selectable /> };

const Scopes = ({ dense = false }: { dense?: boolean }) => {
  const [value, setValue] = useState(['chat']);
  return (
    <div style={{ maxWidth: 480 }}>
      <CheckRows
        dense={dense}
        legend="What it may do"
        value={value}
        onChange={setValue}
        rows={[
          { value: 'chat', label: 'Chat as itself', description: 'Send chat messages.' },
          {
            value: 'admin',
            label: 'Manage the server',
            badge: <Pill tone="warning">Full access</Pill>,
            description: 'Moderate chat and change settings.',
          },
        ]}
      />
    </div>
  );
};

export const Choices: Story = { render: () => <Scopes /> };
export const DenseChoices: Story = { render: () => <Scopes dense /> };

export const Secret: Story = {
  render: () => <SecretValue value="example-token-not-real" copyLabel="Copy token" />,
};

export const Uploads: Story = {
  render: () => (
    <div style={{ maxWidth: 480 }}>
      <UploadQueue
        onDismiss={() => {}}
        items={[
          { id: '1', name: 'wave.png', status: 'uploading' },
          { id: '2', name: 'dance.gif', status: 'done' },
          { id: '3', name: 'huge.png', status: 'error', message: 'The file is too large.' },
        ]}
      />
    </div>
  ),
};

export const Peers: Story = {
  render: () => (
    <>
      <Peer name="Night Bus FM" href="https://nightbus.example" detail="nightbus.example" />
      {/* eslint-disable-next-line no-script-url */}
      <Peer name="Unsafe address stays text" href="javascript:alert(1)" detail="No link" />
    </>
  ),
};

export const Confirm: Story = {
  render: () => (
    <Button
      onClick={() =>
        confirmAction({
          danger: true,
          title: 'Delete this token?',
          content: 'Anything that uses it stops working right away.',
          okText: 'Delete token',
          cancelText: 'Cancel',
          onOk: () =>
            new Promise(resolve => {
              setTimeout(resolve, 800);
            }),
        })
      }
    >
      Delete token
    </Button>
  ),
};
