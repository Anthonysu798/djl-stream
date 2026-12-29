import { FC, useCallback, useEffect, useState } from 'react';
import { Button } from 'antd';
import { CircleUnlock01Icon, UnavailableIcon } from '@hugeicons/core-free-icons';
import { BlockedSource } from '../../../interfaces/platform';
import { platformApi } from '../../../services/platform-api';
import { Localization } from '../../../types/localization';
import { useTranslation } from '../../../utils/useTranslation';
import { useToastStack } from '../../arc/toast-stack/toast-stack';
import { Icon } from '../../ui/Icon/Icon';
import { confirmAction } from '../data/confirmAction';
import { DataColumn, DataTable } from '../data/DataTable';
import { formatDateOnly } from '../data/formatWhen';
import { LoadFailed } from '../data/LoadFailed';
import { RowAction, RowActions } from '../data/RowActions';
import { EmptyState, PageHeader, Panel } from '../ui/AdminPage';
import { BlockDialog } from './BlockDialog';
import { noticeSignedOut, usePlatformRequest, useProblemText } from './usePlatformRequest';
import pages from '../data/pages.module.scss';
import styles from './platform.module.scss';

const { Safety } = Localization.Platform;
const { Data } = Localization.Admin;

const PAGE_SIZE = 25;

// Who can't sign up or go live.
export const BlockedPage: FC = () => {
  const { t } = useTranslation();
  const { toast } = useToastStack();
  const run = usePlatformRequest();
  const textOf = useProblemText();
  // Null until the server has answered.
  const [sources, setSources] = useState<BlockedSource[] | null>(null);
  const [failed, setFailed] = useState(false);
  const [adding, setAdding] = useState(false);

  const load = useCallback(async () => {
    try {
      setSources(await platformApi.getBlockedSources());
      setFailed(false);
    } catch (error) {
      noticeSignedOut(error);
      setFailed(true);
    }
  }, []);

  useEffect(() => {
    load();
  }, [load]);

  const block = async (value: string, note: string) => {
    try {
      const source = await platformApi.blockSource({ value, note });
      toast({ type: 'success', title: t(Safety.blockDone, { value: source.value }) });
      load();
      return undefined;
    } catch (error) {
      noticeSignedOut(error);
      return textOf(error);
    }
  };

  const unblock = ({ id, value }: BlockedSource) =>
    confirmAction({
      title: t(Safety.unblockTitle, { value }),
      content: t(Safety.unblockBody),
      okText: t(Safety.unblockConfirm),
      cancelText: t(Data.cancel),
      onOk: async () => {
        const worked = await run(
          () => platformApi.unblockSource(id),
          t(Safety.unblockDone, { value }),
        );
        if (worked) load();
        return worked;
      },
    });

  const columns: DataColumn<BlockedSource>[] = [
    {
      title: t(Safety.source),
      key: 'source',
      narrow: 'lead',
      render: (_, { kind, value, note }) => (
        <span className={styles.stack}>
          <strong>
            <bdi>{value}</bdi>
          </strong>
          {note && (
            <span>
              <bdi>{note}</bdi>
            </span>
          )}
          <span className={styles.reporter}>
            {t(kind === 'domain' ? Safety.emailDomain : Safety.network)}
          </span>
        </span>
      ),
    },
    {
      title: t(Safety.added),
      key: 'added',
      width: '10rem',
      render: (_, { createdAt }) => <span className={pages.meta}>{formatDateOnly(createdAt)}</span>,
    },
    {
      key: 'actions',
      width: '4rem',
      narrow: 'actions',
      render: (_, source) => (
        <RowActions>
          <RowAction
            icon={CircleUnlock01Icon}
            label={t(Safety.unblock, { value: source.value })}
            onClick={() => unblock(source)}
          />
        </RowActions>
      ),
    },
  ];

  return (
    <>
      <PageHeader
        title={t(Safety.blocked)}
        description={t(Safety.blockedHint)}
        actions={
          <Button type="primary" onClick={() => setAdding(true)}>
            {t(Safety.block)}
          </Button>
        }
      />
      <Panel flush>
        {failed ? (
          <LoadFailed onRetry={load} />
        ) : (
          <DataTable
            columns={columns}
            dataSource={sources ?? []}
            loading={!sources}
            rowKey="id"
            pagination={{ pageSize: PAGE_SIZE, showSizeChanger: false, hideOnSinglePage: true }}
            empty={
              <EmptyState
                icon={<Icon icon={UnavailableIcon} size={20} />}
                title={t(Safety.noBlocked)}
              >
                {t(Safety.noBlockedHint)}
              </EmptyState>
            }
          />
        )}
      </Panel>
      {adding && <BlockDialog onClose={() => setAdding(false)} onBlock={block} />}
    </>
  );
};
