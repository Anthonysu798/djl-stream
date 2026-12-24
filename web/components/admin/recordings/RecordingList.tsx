import { FC, useContext } from 'react';
import {
  Delete02Icon,
  Download04Icon,
  Film01Icon,
  InformationCircleIcon,
} from '@hugeicons/core-free-icons';
import { useTranslation } from '../../../utils/useTranslation';
import { fetchData, recordingUrl } from '../../../utils/apis';
import { parseSecondsToDurationString, readableBytes } from '../../../utils/format';
import { ServerStatusContext } from '../../../utils/server-status-context';
import { Localization } from '../../../types/localization';
import { Recording } from '../../../interfaces/recording';
import { useToastStack } from '../../arc/toast-stack/toast-stack';
import { Icon } from '../../ui/Icon/Icon';
import { confirmAction } from '../data/confirmAction';
import { DataColumn, DataTable } from '../data/DataTable';
import { formatWhen } from '../data/formatWhen';
import { Pill, PillGroup } from '../data/Pill';
import { RowAction, RowActions } from '../data/RowActions';
import { EmptyState, Panel } from '../ui/AdminPage';
import styles from './Recordings.module.scss';

const { Recordings: R, Data } = Localization.Admin;

const states = {
  recording: { label: R.stateRecording, tone: 'ok' },
  repairing: { label: R.stateRepairing, tone: 'neutral' },
  unfinished: { label: R.stateUnfinished, tone: 'warning' },
} as const;

export type RecordingListProps = {
  recordings: Recording[];
  loading?: boolean;
  // Called after a recording was deleted.
  onChange: () => unknown;
};

export const RecordingList: FC<RecordingListProps> = ({
  recordings,
  loading = false,
  onChange,
}) => {
  const { t } = useTranslation();
  const { toast } = useToastStack();
  const { serverConfig } = useContext(ServerStatusContext);

  const nameOf = ({ title, part }: Recording) =>
    [title || t(R.untitled), part && t(R.part, { number: part })].filter(Boolean).join(', ');

  const deleteRecording = (recording: Recording) =>
    confirmAction({
      title: t(R.deleteTitle, { name: nameOf(recording) }),
      content: t(R.deleteBody, {
        date: formatWhen(recording.startTime),
        size: readableBytes(recording.sizeBytes),
      }),
      okText: t(R.deleteConfirm),
      cancelText: t(Data.cancel),
      danger: true,
      onOk: async () => {
        try {
          await fetchData(recordingUrl(recording.id), { method: 'DELETE' });
          toast({ type: 'success', title: t(R.deleted, { name: nameOf(recording) }) });
          await onChange();
          return true;
        } catch (error) {
          toast({ type: 'error', title: t(R.deleteFailed), description: error?.message });
          return false;
        }
      },
    });

  const columns: DataColumn<Recording>[] = [
    {
      title: t(R.stream),
      key: 'title',
      narrow: 'lead',
      render: (_, { title, part, state }) => (
        <span className={styles.name}>
          <strong className={title ? styles.title : styles.untitled}>
            {title || t(R.untitled)}
          </strong>
          {(part || state !== 'ready') && (
            <PillGroup>
              {part && <Pill>{t(R.part, { number: part })}</Pill>}
              {state !== 'ready' && (
                <Pill
                  tone={states[state].tone}
                  icon={state === 'unfinished' ? InformationCircleIcon : undefined}
                  title={state === 'unfinished' ? t(R.unfinishedHint) : undefined}
                >
                  {t(states[state].label)}
                </Pill>
              )}
            </PillGroup>
          )}
        </span>
      ),
    },
    {
      title: t(R.started),
      dataIndex: 'startTime',
      key: 'startTime',
      width: '11rem',
      render: (startTime: string) => <span className={styles.meta}>{formatWhen(startTime)}</span>,
    },
    {
      title: t(R.length),
      dataIndex: 'durationSeconds',
      key: 'durationSeconds',
      width: '8rem',
      render: (seconds: number) => (
        <span className={styles.meta}>
          {seconds > 0 ? parseSecondsToDurationString(Math.round(seconds)) : t(R.unknown)}
        </span>
      ),
    },
    {
      title: t(R.size),
      dataIndex: 'sizeBytes',
      key: 'sizeBytes',
      width: '7rem',
      render: (bytes: number) => <span className={styles.meta}>{readableBytes(bytes)}</span>,
    },
    {
      key: 'actions',
      width: '6.5rem',
      narrow: 'actions',
      render: (_, recording) => {
        // The file changes until then.
        if (recording.state === 'recording' || recording.state === 'repairing') return null;
        const name = nameOf(recording);
        return (
          <RowActions>
            <RowAction
              icon={Download04Icon}
              label={t(R.download, { name })}
              href={recordingUrl(recording.id)}
              download
            />
            <RowAction
              danger
              icon={Delete02Icon}
              label={t(R.delete, { name })}
              onClick={() => deleteRecording(recording)}
            />
          </RowActions>
        );
      },
    },
  ];

  return (
    <Panel flush>
      <DataTable
        rowKey="id"
        columns={columns}
        dataSource={recordings}
        loading={loading}
        empty={
          <EmptyState icon={<Icon icon={Film01Icon} size={20} />} title={t(R.empty)}>
            {t(serverConfig.recordings.enabled ? R.emptyOn : R.emptyOff)}
          </EmptyState>
        }
      />
    </Panel>
  );
};
