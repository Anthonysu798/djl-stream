export interface MessageType {
  user: User;
  body: string;
  id: string;
  key: string;
  name: string;
  timestamp: string;
  type: string;
  visible: boolean;
}

export interface User {
  id: string;
  displayName: string;
  createdAt: Date;
  disabledAt: Date;
  disabledReason?: string;
  // When they can write in chat again. Missing unless they are timed out.
  timeoutUntil?: string;
  // For somebody who signed up. Only the account can be deleted.
  hasAccount?: boolean;
  previousNames: [string];
  nameChangedAt: Date;
  scopes?: [string];
  displayColor?: number;
  isBot?: boolean;
  authenticated?: boolean;
  authProviders?: string[];
}

export interface UsernameHistory {
  displayName: string;
  changedAt: Date;
}

export interface UserConnectionInfo {
  connectedAt: Date;
  messageCount: number;
  userAgent: string;
}

export interface Client extends UserConnectionInfo {
  user: User;
}
