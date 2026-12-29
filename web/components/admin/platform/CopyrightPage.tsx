import { FC, useState } from 'react';
import { Button } from 'antd';
import { CopyrightIcon } from '@hugeicons/core-free-icons';
import { NOTICES_CHANGED_EVENT } from '../../../hooks/useOpenReports';
import { CopyrightNotice } from '../../../interfaces/platform';
import { platformApi } from '../../../services/platform-api';
import { Localization } from '../../../types/localization';
import { formatDateOnly } from '../../../utils/format';
import { useTranslation } from '../../../utils/useTranslation';
import { useToastStack } from '../../arc/toast-stack/toast-stack';
import { Icon } from '../../ui/Icon/Icon';
import { confirmAction } from '../data/confirmAction';
import { DataColumn, DataTable } from '../data/DataTable';
import { formatWhen } from '../data/formatWhen';
import { LoadFailed } from '../data/LoadFailed';
import { Pill, PillGroup } from '../data/Pill';
import { SelectionBar } from '../data/SelectionBar';
import { EmptyState, PageHeader, Panel } from '../ui/AdminPage';
import { CopyrightNoticeDialog } from './CopyrightNoticeDialog';
import { EnterNoticeDialog } from './EnterNoticeDialog';
import { usePages } from './usePages';
import { noticeSignedOut, useProblemText } from './usePlatformRequest';
import pages from '../data/pages.module.scss';
import styles from './platform.module.scss';

const { Operator, Safety } = Localization.Platform;
const { Copyright } = Safety;
const { Data, Users } = Localization.Admin;

const PAGE_SIZE = 50;

// Not one that was handled, nor one that a court can ask for.
const canBeSpam = ({ state, courtAt }: CopyrightNotice) => state === 'new' && !courtAt;

// What claimants sent, for the operator to pass on or to refuse.
export const CopyrightPage: FC = () => {
  const { t } = useTranslation();
  const [reading, setReading] = useState<string | null>(null);
  const [entering, setEntering] = useState(false);
  const [chosen, setChosen] = useState<string[]>([]);
  const { toast } = useToastStack();
  const problemOf = useProblemText();
  const { rows, isLoading, failed, load, pagination } = usePages<CopyrightNotice>(async query => {
    const { total, notices } = await platformApi.getCopyrightNotices(query);
    return { total, rows: notices };
  }, PAGE_SIZE);

  const changed = () => {
    load();
    // The sidebar has their number.
    window.dispatchEvent(new Event(NOTICES_CHANGED_EVENT));
  };

  // Those that can still be chosen: another page or the work of a moment ago can
  // have taken some away.
  const selected = rows.filter(notice => canBeSpam(notice) && chosen.includes(notice.id));

  const markSpam = async () => {
    try {
      const ids = selected.map(({ id }) => id);
      const { count } = await platformApi.markCopyrightNoticesAsSpam({ ids });
      toast({
        type: 'success',
        title: t(count === 1 ? Copyright.spamDone_one : Copyright.spamDone, { count }),
      });
      setChosen([]);
      return true;
    } catch (error) {
      if (!noticeSignedOut(error)) {
        toast({ type: 'error', title: t(Users.actionFailed), description: problemOf(error) });
      }
      return false;
    } finally {
      // Some can be done even if not all are.
      changed();
    }
  };

  const askAboutSpam = () =>
    confirmAction({
      title: t(selected.length === 1 ? Copyright.spamTitle_one : Copyright.spamTitle, {
        count: selected.length,
      }),
      content: t(Copyright.spamBody),
      okText: t(Copyright.markSpam),
      cancelText: t(Data.cancel),
      danger: true,
      onOk: markSpam,
    });

  const columns: DataColumn<CopyrightNotice>[] = [
    {
      title: t(Copyright.sender),
      key: 'sender',
      width: '30%',
      narrow: 'lead',
      render: (_, { claimant, reference, receivedAt, source }) => (
        <span className={styles.stack}>
          <strong>{claimant}</strong>
          <span>
            {source === 'form' ? formatWhen(receivedAt) : formatDateOnly(receivedAt)}, {reference}
          </span>
        </span>
      ),
    },
    {
      title: t(Operator.channel),
      key: 'channel',
      render: (_, { channel }) => <span className={styles.value}>{channel}</span>,
    },
    {
      title: t(Copyright.state),
      key: 'state',
      render: (_, { state, untold, courtAt }) => (
        <PillGroup>
          {state === 'new' && <Pill tone="warning">{t(Copyright.isNew)}</Pill>}
          {state === 'forwarded' && <Pill tone="ok">{t(Copyright.forwarded)}</Pill>}
          {state === 'refused' && <Pill>{t(Copyright.refused)}</Pill>}
          {untold && <Pill tone="warning">{t(Copyright.untold)}</Pill>}
          {courtAt && <Pill>{t(Copyright.inCourt)}</Pill>}
        </PillGroup>
      ),
    },
    {
      title: t(Safety.keptUntil),
      key: 'until',
      width: '9rem',
      render: (_, { keepUntil }) => <span className={pages.meta}>{formatDateOnly(keepUntil)}</span>,
    },
    {
      key: 'actions',
      width: '6rem',
      narrow: 'block',
      render: (_, { id, reference }) => (
        <span className={styles.rowActions}>
          <Button aria-label={t(Copyright.readFrom, { reference })} onClick={() => setReading(id)}>
            {t(Copyright.read)}
          </Button>
        </span>
      ),
    },
  ];

  return (
    <>
      <PageHeader
        title={t(Copyright.title)}
        description={t(Copyright.description)}
        actions={<Button onClick={() => setEntering(true)}>{t(Copyright.enter)}</Button>}
      />
      <Panel flush>
        {failed ? (
          <LoadFailed onRetry={load} />
        ) : (
          <DataTable
            columns={columns}
            dataSource={rows}
            loading={isLoading}
            rowKey="id"
            pagination={pagination}
            rowSelection={{
              selectedRowKeys: selected.map(({ id }) => id),
              onChange: keys => setChosen(keys.map(String)),
              getCheckboxProps: notice => ({
                disabled: !canBeSpam(notice),
                'aria-label': t(Copyright.select, { reference: notice.reference }),
              }),
            }}
            empty={
              <EmptyState icon={<Icon icon={CopyrightIcon} size={20} />} title={t(Copyright.empty)}>
                {t(Copyright.emptyHint)}
              </EmptyState>
            }
          />
        )}
      </Panel>
      <SelectionBar count={selected.length} onClear={() => setChosen([])}>
        <Button type="text" onClick={askAboutSpam}>
          {t(Copyright.markSpam)}
        </Button>
      </SelectionBar>
      {reading && (
        <CopyrightNoticeDialog id={reading} onClose={() => setReading(null)} onChanged={changed} />
      )}
      {entering && (
        <EnterNoticeDialog
          onClose={() => setEntering(false)}
          onEntered={id => {
            setEntering(false);
            changed();
            setReading(id);
          }}
        />
      )}
    </>
  );
};
