import { Localization } from '../../../types/localization';

const { AccessTokens: A } = Localization.Admin;

// What a token may be allowed to do, from least to most powerful.
export const tokenScopes = [
  { value: 'CAN_SEND_MESSAGES', name: A.scopeChat, description: A.scopeChatHint },
  { value: 'CAN_SEND_SYSTEM_MESSAGES', name: A.scopeSystem, description: A.scopeSystemHint },
  { value: 'HAS_ADMIN_ACCESS', name: A.scopeAdmin, description: A.scopeAdminHint, sensitive: true },
];
