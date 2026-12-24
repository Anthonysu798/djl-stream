// Recordings as /api/admin/recordings reports them, see openapi.yaml.
export type Recording = {
  id: string;
  title: string;
  startTime: string;
  // 0 when it is not known.
  durationSeconds: number;
  sizeBytes: number;
  // Counts the files of one stream. Missing when there is only one.
  part?: number;
  state: 'recording' | 'repairing' | 'ready' | 'unfinished';
};

export type RecordingDisk = {
  freeBytes: number;
  totalBytes: number;
  // Recording stops when no more than this is free.
  reservedBytes: number;
};

export type RecordingsResponse = {
  recordings: Recording[];
  disk?: RecordingDisk;
};
