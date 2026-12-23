import { ReactElement, useContext, useEffect, useState } from 'react';
import { Button } from 'antd';
import { Add01Icon, Delete02Icon, WebhookIcon } from '@hugeicons/core-free-icons';
import { useTranslation } from '../../utils/useTranslation';
import { CREATE_WEBHOOK, DELETE_WEBHOOK, fetchData, WEBHOOKS } from '../../utils/apis';
import { ServerStatusContext } from '../../utils/server-status-context';
import { Localization } from '../../types/localization';
import { CopyButton } from '../../components/arc/copy-button/copy-button';
import { useToastStack } from '../../components/arc/toast-stack/toast-stack';
import { confirmAction } from '../../components/admin/data/confirmAction';
import { DataColumn, DataTable } from '../../components/admin/data/DataTable';
import { Pill, PillGroup } from '../../components/admin/data/Pill';
import { RowAction, RowActions } from '../../components/admin/data/RowActions';
import { SecretValue } from '../../components/admin/data/SecretValue';
import { WebhookDialog } from '../../components/admin/integrations/WebhookDialog';
import { webhookEvents } from '../../components/admin/integrations/webhookEvents';
import { EmptyState, PageHeader, Panel } from '../../components/admin/ui/AdminPage';
import { AdminLayout } from '../../components/layouts/AdminLayout';
import { Icon } from '../../components/ui/Icon/Icon';
import styles from '../../components/admin/integrations/integrations.module.scss';

const { Webhooks: W, Data } = Localization.Admin;

type Webhook = {
  id: number;
  url: string;
  events: string[];
  secret: string;
};

const ALL_EVENTS = webhookEvents.flatMap(group => group.events);

export const generateRndSecret = () => {
  const s = 'abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789';
  const random = crypto.getRandomValues(new Uint32Array(30));
  return Array.from(random, value => s.charAt(value % s.length)).join('');
};

const Webhooks = () => {
  const { t } = useTranslation();
  const { toast } = useToastStack();
  const { serverConfig } = useContext(ServerStatusContext) || {};
  const [webhooks, setWebhooks] = useState<Webhook[]>([]);
  const [loading, setLoading] = useState(true);
  const [isDialogOpen, setIsDialogOpen] = useState(false);

  const getWebhooks = async () => {
    try {
      const result = await fetchData(WEBHOOKS);
      setWebhooks(Array.isArray(result) ? result : []);
    } catch (error) {
      toast({ type: 'error', title: t(W.loadFailed), description: error?.message });
    }
    setLoading(false);
  };

  useEffect(() => {
    getWebhooks();
  }, []);

  const createWebhook = async (url: string, events: string[], secret: string) => {
    const newHook: Webhook = await fetchData(CREATE_WEBHOOK, {
      method: 'POST',
      data: { url, events, secret },
    });
    setWebhooks(current => [...current, newHook]);
    toast({ type: 'success', title: t(W.created) });
  };

  const deleteWebhook = ({ id, url }: Webhook) =>
    confirmAction({
      title: t(W.deleteTitle),
      content: t(W.deleteBody, { url }),
      okText: t(W.delete),
      cancelText: t(Data.cancel),
      danger: true,
      onOk: async () => {
        try {
          await fetchData(DELETE_WEBHOOK, { method: 'POST', data: { id } });
          toast({ type: 'success', title: t(W.deleted) });
          await getWebhooks();
          return true;
        } catch (error) {
          toast({ type: 'error', title: t(W.deleteFailed), description: error?.message });
          return false;
        }
      },
    });

  const columns: DataColumn<Webhook>[] = [
    {
      title: t(W.url),
      dataIndex: 'url',
      key: 'url',
      width: '34%',
      narrow: 'lead',
      render: url => (
        <span className={styles.address}>
          <code>{url}</code>
          <CopyButton iconOnly variant="plain" value={url} label={t(W.copyUrl)} />
        </span>
      ),
    },
    {
      title: t(W.events),
      dataIndex: 'events',
      key: 'events',
      narrow: 'block',
      render: (events: string[]) => (
        <PillGroup>
          {ALL_EVENTS.filter(event => events?.includes(event.value)).map(event => (
            <Pill key={event.value} title={t(event.description)}>
              {t(event.name)}
            </Pill>
          ))}
        </PillGroup>
      ),
    },
    {
      title: t(W.secret),
      dataIndex: 'secret',
      key: 'secret',
      width: '16rem',
      narrow: 'block',
      render: secret => <SecretValue value={secret} copyLabel={t(W.copySecret)} />,
    },
    {
      key: 'actions',
      width: '4rem',
      narrow: 'actions',
      render: (_, webhook) => (
        <RowActions>
          <RowAction
            danger
            icon={Delete02Icon}
            label={t(W.delete)}
            onClick={() => deleteWebhook(webhook)}
          />
        </RowActions>
      ),
    },
  ];

  const createButton = (
    <Button
      type="primary"
      icon={<Icon icon={Add01Icon} size={16} />}
      onClick={() => setIsDialogOpen(true)}
    >
      {t(W.newWebhook)}
    </Button>
  );

  return (
    <>
      <PageHeader
        title={t(W.title)}
        description={
          <>
            {t(W.description)}{' '}
            <a
              href="https://github.com/Anthonysu798/djl-stream/blob/develop/docs/guide.md#integrations"
              target="_blank"
              rel="noopener noreferrer"
            >
              {t(W.docs)}
            </a>
          </>
        }
        actions={webhooks.length > 0 && createButton}
      />
      <Panel flush>
        <DataTable
          rowKey="id"
          columns={columns}
          dataSource={webhooks}
          loading={loading}
          empty={
            <EmptyState
              icon={<Icon icon={WebhookIcon} size={20} />}
              title={t(W.empty)}
              action={createButton}
            >
              {t(W.emptyHint)}
            </EmptyState>
          }
        />
      </Panel>
      <WebhookDialog
        open={isDialogOpen}
        federated={!!serverConfig?.federation?.enabled}
        makeSecret={generateRndSecret}
        onClose={() => setIsDialogOpen(false)}
        onCreate={createWebhook}
      />
    </>
  );
};

Webhooks.getLayout = function getLayout(page: ReactElement) {
  return <AdminLayout page={page} />;
};

export default Webhooks;
