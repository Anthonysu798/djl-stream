import { FC } from 'react';
import { useTranslation } from '../../../utils/useTranslation';
import { readableBytes } from '../../../utils/format';
import { Localization } from '../../../types/localization';
import { Recording, RecordingDisk } from '../../../interfaces/recording';
import { Metric, MetricGroup } from '../ui/AdminPage';

const { Recordings: R } = Localization.Admin;

export type RecordingSpaceProps = {
  recordings: Recording[];
  disk?: RecordingDisk;
};

// How long recording can go on until it stops for want of space, going by the
// recordings so far.
const hoursLeft = (recordings: Recording[], { freeBytes, reservedBytes }: RecordingDisk) => {
  const known = recordings.filter(({ durationSeconds }) => durationSeconds > 0);
  const seconds = known.reduce((sum, { durationSeconds }) => sum + durationSeconds, 0);
  const bytes = known.reduce((sum, { sizeBytes }) => sum + sizeBytes, 0);
  // Less than a minute says little about a stream.
  if (seconds < 60 || bytes === 0) return undefined;
  return Math.floor((freeBytes - reservedBytes) / (bytes / seconds) / 3600);
};

export const RecordingSpace: FC<RecordingSpaceProps> = ({ recordings, disk }) => {
  const { t } = useTranslation();
  if (!disk) return null;

  const { freeBytes, reservedBytes } = disk;
  const isFull = freeBytes < reservedBytes;
  const hours = hoursLeft(recordings, disk);
  const used = recordings.reduce((sum, { sizeBytes }) => sum + sizeBytes, 0);

  return (
    <MetricGroup>
      <Metric
        label={t(R.spaceLeft)}
        value={readableBytes(freeBytes)}
        tone={isFull ? 'warning' : undefined}
        note={
          !isFull && hours > 0
            ? t(R.spaceHours, { hours })
            : t(R.spaceReserve, { size: readableBytes(reservedBytes) })
        }
      />
      <Metric label={t(R.used)} value={readableBytes(used)} />
    </MetricGroup>
  );
};
