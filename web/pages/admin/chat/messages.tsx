import { ReactElement, useEffect, useMemo, useState } from 'react';
import { Button, Select } from 'antd';
import cn from 'classnames';
import { format } from 'date-fns';
import { BubbleChatIcon, ViewIcon, ViewOffSlashIcon } from '@hugeicons/core-free-icons';
import { useTranslation } from '../../../utils/useTranslation';
import { MessageType } from '../../../types/chat';
import { CHAT_HISTORY, fetchData, FETCH_INTERVAL } from '../../../utils/apis';
import { isEmptyObject } from '../../../utils/format';
import { Localization } from '../../../types/localization';
import SegmentedControl from '../../../components/arc/segmented-control/segmented-control';
import { DataColumn, DataTable } from '../../../components/admin/data/DataTable';
import { formatWhen } from '../../../components/admin/data/formatWhen';
import { LoadFailed } from '../../../components/admin/data/LoadFailed';
import { NoMatches } from '../../../components/admin/data/NoMatches';
import { Pill } from '../../../components/admin/data/Pill';
import { SelectionBar } from '../../../components/admin/data/SelectionBar';
import { Count, SearchField, Toolbar } from '../../../components/admin/data/Toolbar';
import { useMessageVisibility } from '../../../components/admin/data/useMessageVisibility';
import { MessageVisiblityToggle } from '../../../components/admin/MessageVisiblityToggle';
import { EmptyState, PageHeader, Panel } from '../../../components/admin/ui/AdminPage';
import { UserPopover } from '../../../components/admin/UserPopover';
import { AdminLayout } from '../../../components/layouts/AdminLayout';
import { Icon } from '../../../components/ui/Icon/Icon';
import listStyles from '../../../components/admin/data/pages.module.scss';
import styles from '../../../components/admin/data/messages.module.scss';

const { Messages: M } = Localization.Admin;

// The history marks a hidden message with the time it was hidden and leaves
// `visible` out; `visible` is set here once an admin changes it.
type Message = MessageType & { hiddenAt?: string | null };

type View = 'all' | 'visible' | 'hidden';

const isShown = (message: Message) => message.visible ?? !message.hiddenAt;

const plainText = (html: string) => html.replace(/<[^>]+>/g, ' ').toLowerCase();

export default function Chat() {
  const { t } = useTranslation();
  const [messages, setMessages] = useState<Message[]>([]);
  const [loading, setLoading] = useState(true);
  const [failed, setFailed] = useState(false);
  const [selected, setSelected] = useState<string[]>([]);
  const [busy, setBusy] = useState<'show' | 'hide' | null>(null);
  const [view, setView] = useState<View>('all');
  const [query, setQuery] = useState('');
  const [author, setAuthor] = useState<string>();

  const getInfo = async () => {
    try {
      const result = await fetchData(CHAT_HISTORY, { auth: true });
      setMessages(isEmptyObject(result) ? [] : result);
      setFailed(false);
    } catch (error) {
      // eslint-disable-next-line no-console
      console.error('error fetching chat messages', error);
      setFailed(true);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    getInfo();
    const interval = setInterval(getInfo, FETCH_INTERVAL);
    return () => clearInterval(interval);
  }, []);

  const markVisibility = (ids: string[], visible: boolean) =>
    setMessages(current =>
      current.map(message =>
        ids.includes(message.id)
          ? { ...message, visible, hiddenAt: visible ? null : new Date().toISOString() }
          : message,
      ),
    );
  const setVisibility = useMessageVisibility(markVisibility);

  const authors = useMemo(() => {
    const byId = new Map(messages.map(({ user }) => [user.id, user.displayName]));
    return [...byId]
      .map(([value, label]) => ({ value, label }))
      .sort((a, b) => a.label.localeCompare(b.label));
  }, [messages]);

  const hiddenCount = messages.filter(message => !isShown(message)).length;
  const counts: Record<View, number> = {
    all: messages.length,
    visible: messages.length - hiddenCount,
    hidden: hiddenCount,
  };

  const search = query.trim().toLowerCase();
  const rows = messages.filter(
    message =>
      (view === 'all' || isShown(message) === (view === 'visible')) &&
      (!author || message.user.id === author) &&
      (!search ||
        plainText(message.body).includes(search) ||
        message.user.displayName.toLowerCase().includes(search)),
  );

  // Only what can be seen can be acted on, whatever was ticked before.
  const active = rows.filter(message => selected.includes(message.id));

  const submitBulk = async (visible: boolean) => {
    setBusy(visible ? 'show' : 'hide');
    const ids = active.filter(message => isShown(message) !== visible).map(({ id }) => id);
    if (await setVisibility(ids, visible)) setSelected([]);
    setBusy(null);
  };

  const clearFilters = () => {
    setQuery('');
    setAuthor(undefined);
    setView('all');
  };

  const empty = () => {
    if (messages.length > 0) return <NoMatches onClear={clearFilters} />;
    if (failed) return <LoadFailed onRetry={getInfo} />;
    return (
      <EmptyState icon={<Icon icon={BubbleChatIcon} size={20} />} title={t(M.empty)}>
        {t(M.emptyHint)}
      </EmptyState>
    );
  };

  const columns: DataColumn<Message>[] = [
    {
      title: t(M.user),
      dataIndex: 'user',
      key: 'user',
      width: '14rem',
      narrow: 'lead',
      sorter: (a, b) => a.user.displayName.localeCompare(b.user.displayName),
      sortDirections: ['ascend', 'descend'],
      render: user => (
        <UserPopover user={user} onChanged={getInfo}>
          {user.displayName}
        </UserPopover>
      ),
    },
    {
      title: t(M.message),
      dataIndex: 'body',
      key: 'body',
      narrow: 'block',
      render: (body, message) => (
        <div className={styles.message}>
          <div
            className={cn('message-contents', styles.body)}
            // eslint-disable-next-line react/no-danger
            dangerouslySetInnerHTML={{ __html: body }}
          />
          {!isShown(message) && <Pill icon={ViewOffSlashIcon}>{t(M.hidden)}</Pill>}
        </div>
      ),
    },
    {
      title: t(M.time),
      dataIndex: 'timestamp',
      key: 'timestamp',
      width: '10rem',
      narrow: 'block',
      defaultSortOrder: 'descend',
      sorter: (a, b) => new Date(a.timestamp).getTime() - new Date(b.timestamp).getTime(),
      render: timestamp => {
        const date = new Date(timestamp);
        return (
          <time className={listStyles.meta} dateTime={timestamp} title={format(date, 'PP pp')}>
            {formatWhen(date)}
          </time>
        );
      },
    },
    {
      key: 'actions',
      width: '4rem',
      narrow: 'actions',
      render: (_, message) => (
        <MessageVisiblityToggle
          isVisible={isShown(message)}
          message={message}
          setMessage={({ id, visible }) => markVisibility([id], visible)}
        />
      ),
    },
  ];

  return (
    <div className="chat-messages">
      <PageHeader title={t(M.title)} description={t(M.description)} />

      <Panel flush>
        <Toolbar
          end={
            <SegmentedControl
              label={t(M.show)}
              value={view}
              onValueChange={value => setView(value as View)}
              options={[
                { value: 'all', label: t(M.viewAll), accessory: <Count value={counts.all} /> },
                {
                  value: 'visible',
                  label: t(M.viewVisible),
                  accessory: <Count value={counts.visible} />,
                },
                {
                  value: 'hidden',
                  label: t(M.viewHidden),
                  accessory: <Count value={counts.hidden} />,
                },
              ]}
            />
          }
        >
          <SearchField value={query} onChange={setQuery} label={t(M.search)} />
          <Select
            allowClear
            showSearch={{ optionFilterProp: 'label' }}
            className={styles.author}
            placeholder={t(M.anyone)}
            aria-label={t(M.fromUser)}
            value={author}
            onChange={setAuthor}
            options={authors}
          />
        </Toolbar>

        <DataTable
          columns={columns}
          dataSource={rows}
          loading={loading}
          rowKey="id"
          rowClassName={message => (isShown(message) ? '' : styles.hidden)}
          rowSelection={{
            selectedRowKeys: active.map(({ id }) => id),
            onChange: keys => setSelected(keys as string[]),
            getCheckboxProps: message => ({
              'aria-label': t(M.select, { name: message.user.displayName }),
            }),
          }}
          pagination={{ defaultPageSize: 100, showSizeChanger: true, hideOnSinglePage: true }}
          empty={empty()}
        />
      </Panel>

      <SelectionBar count={active.length} onClear={() => setSelected([])}>
        <Button
          type="text"
          loading={busy === 'show'}
          disabled={!!busy || active.every(isShown)}
          icon={<Icon icon={ViewIcon} size={16} />}
          onClick={() => submitBulk(true)}
        >
          {t(M.showAction)}
        </Button>
        <Button
          type="text"
          loading={busy === 'hide'}
          disabled={!!busy || !active.some(isShown)}
          icon={<Icon icon={ViewOffSlashIcon} size={16} />}
          onClick={() => submitBulk(false)}
        >
          {t(M.hideAction)}
        </Button>
      </SelectionBar>
    </div>
  );
}

Chat.getLayout = function getLayout(page: ReactElement) {
  return <AdminLayout page={page} />;
};
