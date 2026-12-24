export interface ServerStatus {
  online: boolean;
  // The broadcaster lost the connection, and the server waits for it to return.
  // The stream stays online meanwhile.
  reconnecting?: boolean;
  viewerCount: number;
  lastConnectTime?: Date;
  lastDisconnectTime?: Date;
  versionNumber?: string;
  streamTitle?: string;
  serverTime: Date;
}

export function makeEmptyServerStatus(): ServerStatus {
  return {
    online: false,
    viewerCount: 0,
    serverTime: new Date(),
  };
}
