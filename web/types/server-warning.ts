export type ServerWarningCode =
  | 'lowDiskSpace'
  | 'highCpu'
  | 'highMemory'
  | 'playbackTrouble'
  | 'ffmpegMissing'
  | 'storageSettings'
  | 'refusedStreamKey'
  | 'refusedVideo'
  | 'streamHeld'
  | 'recordingDiskFull'
  | 'recordingFailed'
  | 'recordingGap';

// A problem that exists right now, as /api/admin/status reports it. The fields
// next to the code are only there where they mean something.
export type ServerWarning = {
  code: ServerWarningCode;
  percent?: number;
  freeBytes?: number;
  address?: string;
  time?: string;
};
