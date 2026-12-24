// TODO: add a notication after updating info that changes will take place either on a new stream or server restart. may be different for each field.

import React, { useState, useEffect, useCallback, FC, ReactElement } from 'react';
import { AutoplaySetting } from './autoplay';
import {
  STATUS,
  fetchData,
  FETCH_INTERVAL,
  LIVE_FETCH_INTERVAL,
  SERVER_CONFIG,
  SignedOutError,
} from './apis';
import { ConfigDetails, UpdateArgs } from '../types/config-section';
import { ServerWarning } from '../types/server-warning';
import { DEFAULT_VARIANT_STATE } from './config-constants';

const initialServerConfigState: ConfigDetails = {
  streamKeys: [],
  streamKeyOverridden: false,
  adminPassword: '',
  instanceDetails: {
    customStyles: '',
    customJavascript: '',
    extraPageContent: '',
    logo: '',
    name: '',
    nsfw: false,
    autoplay: AutoplaySetting.Off,
    socialHandles: [],
    streamTitle: '',
    summary: '',
    tags: [],
    title: '',
    welcomeMessage: '',
    offlineMessage: '',
    appearanceVariables: {},
  },
  ffmpegPath: '',
  rtmpServerPort: '',
  rtmpServerAddress: '',
  webServerPort: '',
  socketHostOverride: null,
  videoServingEndpoint: '',
  s3: {
    accessKey: '',
    acl: '',
    bucket: '',
    enabled: false,
    endpoint: '',
    region: '',
    secret: '',
    pathPrefix: '',
    forcePathStyle: false,
  },
  yp: {
    enabled: false,
    instanceUrl: '',
  },
  videoSettings: {
    latencyLevel: 4,
    reconnectWait: 20,
    cpuUsageLevel: 3,
    videoQualityVariants: [DEFAULT_VARIANT_STATE],
  },
  recordings: {
    enabled: false,
    limitGigabytes: 0,
  },
  federation: {
    enabled: false,
    isPrivate: false,
    username: '',
    goLiveMessage: '',
    showEngagement: true,
    enableQuotes: true,
    hideFollowersTab: false,
    blockedDomains: [],
  },
  notifications: {
    browser: { enabled: false, goLiveMessage: '' },
    discord: { enabled: false, webhook: '', goLiveMessage: '' },
  },
  externalActions: [],
  styleContributors: [],
  supportedCodecs: [],
  videoCodec: '',
  forbiddenUsernames: [],
  blockedWords: [],
  suggestedUsernames: [],
  chatDisabled: false,
  chatSpamProtectionEnabled: true,
  chatSlurFilterEnabled: false,
  chatRequireAuthentication: false,
  chatJoinMessagesEnabled: true,
  chatEstablishedUserMode: false,
  hideViewerCount: false,
  disableSearchIndexing: false,
  privateStream: { enabled: false, hasPassword: false, showLiveState: false, guestKey: '' },
};

const initialServerStatusState = {
  broadcastActive: false,
  broadcaster: null,
  currentBroadcast: null,
  online: false,
  reconnecting: false,
  reconnectSecondsLeft: 0,
  warnings: [] as ServerWarning[],
  viewerCount: 0,
  sessionMaxViewerCount: 0,
  sessionPeakViewerCount: 0,
  overallPeakViewerCount: 0,
  versionNumber: '0.0.0',
  streamTitle: '',
  chatDisabled: false,
  health: {
    healthy: true,
    healthPercentage: 100,
    message: '',
    representation: 0,
  },
  error: {
    type: null,
    msg: null,
  },
};

export const ServerStatusContext = React.createContext({
  ...initialServerStatusState,
  serverConfig: initialServerConfigState,

  // eslint-disable-next-line @typescript-eslint/no-unused-vars
  setFieldInConfigState: (_args: UpdateArgs) => null,

  // Asks the server for its state now instead of at the next interval.
  refreshStatus: async () => {},
});

export type ServerStatusProviderProps = {
  children: ReactElement;
};

const ServerStatusProvider: FC<ServerStatusProviderProps> = ({ children }) => {
  const [status, setStatus] = useState(initialServerStatusState);
  const [config, setConfig] = useState(initialServerConfigState);

  const getStatus = useCallback(async () => {
    try {
      const result = await fetchData(STATUS);

      if (result instanceof Error) {
        throw result;
      }

      setStatus({ ...result, error: { type: null, msg: null } });
    } catch (error) {
      // The server is there, it only wants the password.
      if (error instanceof SignedOutError) return;
      console.error('Failed to fetch server status:', error);
      setStatus(initialStatus => ({
        ...initialStatus,
        error: {
          type: 'DJL_STREAM_SERVICE_UNREACHABLE',
          msg: 'Cannot reach the server. Check your internet connection and that DJL Stream is running.',
        },
      }));
    }
  }, []);
  const getConfig = async () => {
    try {
      const result = await fetchData(SERVER_CONFIG);

      if (result instanceof Error) {
        throw result;
      }

      setConfig(result);
    } catch (error) {
      console.error(error);
    }
  };

  const setFieldInConfigState = ({ fieldName, value, path }: UpdateArgs) => {
    // From the latest state: saves can finish after another one has started.
    setConfig(current =>
      path
        ? { ...current, [path]: { ...current[path], [fieldName]: value } }
        : { ...current, [fieldName]: value },
    );
  };

  useEffect(() => {
    getStatus();
    getConfig();
  }, [getStatus]);

  const interval =
    status.broadcaster || status.warnings?.length ? LIVE_FETCH_INTERVAL : FETCH_INTERVAL;
  useEffect(() => {
    const id = setInterval(getStatus, interval);
    return () => clearInterval(id);
  }, [getStatus, interval]);

  // eslint-disable-next-line react/jsx-no-constructed-context-values
  const providerValue = {
    ...status,
    serverConfig: config,

    setFieldInConfigState,
    refreshStatus: getStatus,
  };
  return (
    <ServerStatusContext.Provider value={providerValue}>{children}</ServerStatusContext.Provider>
  );
};

export default ServerStatusProvider;
