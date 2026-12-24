import { ContextType, FC, ReactNode } from 'react';
import { ServerWarning } from '../../../types/server-warning';
import { ServerStatusContext } from '../../../utils/server-status-context';
import { ToastStackProvider } from '../../arc/toast-stack/toast-stack';

type ServerState = ContextType<typeof ServerStatusContext>;

const audio = { audioPassthrough: true, audioBitrate: 160 };

const live = {
  online: true,
  viewerCount: 1284,
  sessionPeakViewerCount: 1530,
  overallPeakViewerCount: 2210,
  streamTitle: 'Sunday room: ambient and dub',
  health: { healthy: true, healthPercentage: 97, message: '', representation: 82 },
  broadcaster: {
    remoteAddr: '192.168.1.20:51174',
    time: '2026-07-01T18:00:00Z',
    streamDetails: {
      width: 1920,
      height: 1080,
      framerate: 30,
      videoBitrate: 6000,
      videoCodec: 'H.264',
      audioBitrate: 160,
      audioCodec: 'AAC',
      encoder: 'obs-output module (libobs version 32.0.1)',
    },
  },
  currentBroadcast: {
    outputSettings: [
      { ...audio, name: 'Source', videoPassthrough: true, videoBitrate: 0, framerate: 30 },
      { ...audio, name: 'Standard', videoPassthrough: false, videoBitrate: 2500, framerate: 30 },
      { ...audio, name: 'Mobile', videoPassthrough: false, videoBitrate: 900, framerate: 24 },
    ],
  },
};

type AdminFixtureProps = {
  online?: boolean;
  federation?: boolean;
  health?: object | null;
  reconnecting?: boolean;
  reconnectSecondsLeft?: number;
  warnings?: ServerWarning[];
  adminPasswordIsDefault?: boolean;
  // Replaces parts of the server's configuration.
  config?: object;
  recordings?: { enabled: boolean; limitGigabytes: number };
  children: ReactNode;
};

// Stands in for the server in stories. The Consumer reads the context's own
// defaults, so nothing here has to repeat an empty server config.
export const AdminFixture: FC<AdminFixtureProps> = ({
  online = false,
  federation = false,
  health,
  reconnecting = false,
  reconnectSecondsLeft = 12,
  warnings = [],
  adminPasswordIsDefault,
  config,
  recordings = { enabled: false, limitGigabytes: 0 },
  children,
}) => (
  <ToastStackProvider>
    <ServerStatusContext.Consumer>
      {defaults => {
        const value = {
          ...defaults,
          versionNumber: '0.4.0',
          ...(online ? live : { streamTitle: live.streamTitle }),
          ...(health === undefined ? {} : { health }),
          reconnecting,
          reconnectSecondsLeft: reconnecting ? reconnectSecondsLeft : 0,
          warnings,
          serverConfig: {
            ...defaults.serverConfig,
            rtmpServerPort: 1935,
            adminPasswordIsDefault,
            recordings,
            logoIsDefault: true,
            streamKeys: [{ key: 'abc123', comment: 'Default' }],
            instanceDetails: {
              ...defaults.serverConfig.instanceDetails,
              name: 'Harbour Sessions',
              streamTitle: live.streamTitle,
            },
            federation: { ...defaults.serverConfig.federation, enabled: federation },
            ...config,
          },
        } as unknown as ServerState;
        return (
          <ServerStatusContext.Provider value={value}>{children}</ServerStatusContext.Provider>
        );
      }}
    </ServerStatusContext.Consumer>
  </ToastStackProvider>
);
