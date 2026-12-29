import { ChatMessage } from '../interfaces/chat-message.model';
import {
  AccountRecord,
  AccountRecordKind,
  AccountRecordList,
  AccountSession,
  AdminAccountList,
  AdminActionList,
  Announcement,
  AnnouncementDraft,
  AnnouncementList,
  BlockedSource,
  Category,
  ChannelList,
  ChannelPage,
  ChannelPeople,
  ChannelReportList,
  ChannelViewer,
  ChatSettings,
  CopyrightNoticeDetails,
  CopyrightNoticeList,
  CreatorChannel,
  CreatorStats,
  CreatorStatus,
  LevelDetails,
  OpenReports,
  PlatformAccount,
  PlatformInfo,
  PlatformSearchResults,
  PlatformSession,
  PlatformSettings,
  ProofChallenge,
  ProofSolution,
  SiteNoticeSettings,
  SocialLink,
  StreamKeyDetails,
} from '../interfaces/platform';

// Why the server refused a request. The code says what to show, see
// components/platform/errors.ts.
export class PlatformApiError extends Error {
  readonly status: number;

  readonly code: string;

  readonly field?: string;

  constructor(status: number, code: string, message: string, field?: string) {
    super(message);
    this.name = 'PlatformApiError';
    this.status = status;
    this.code = code;
    this.field = field;
  }
}

// Sent to the window when the server no longer knows the session of somebody.
export const SIGNED_OUT_EVENT = 'djl-signed-out';

// What an answer means that is not from our own code, but from a proxy or a limit
// in front of it.
const codeOf = (status: number): string => {
  if (status >= 502 && status <= 504) return 'offline';
  return (
    {
      401: 'signed_out',
      403: 'forbidden',
      404: 'not_found',
      413: 'too_large',
      429: 'too_many_attempts',
    }[status] ?? 'internal'
  );
};

const request = async <T>(
  method: string,
  path: string,
  body?: unknown,
  query: Record<string, string | number | undefined> = {},
  headers: Record<string, string> = {},
): Promise<T> => {
  const search = new URLSearchParams();
  Object.entries(query).forEach(([name, value]) => {
    if (value !== undefined && value !== '') search.set(name, String(value));
  });
  const parameters = search.toString();

  let response: Response;
  try {
    response = await fetch(`/api${path}${parameters && `?${parameters}`}`, {
      method,
      credentials: 'same-origin',
      headers: body === undefined ? headers : { ...headers, 'Content-Type': 'application/json' },
      body: body === undefined ? undefined : JSON.stringify(body),
    });
  } catch {
    throw new PlatformApiError(0, 'offline', 'The server could not be reached.');
  }

  if (response.status === 204) return undefined as T;
  const answer = await response.json().catch(() => null);
  if (!response.ok) {
    const code = answer?.code ?? codeOf(response.status);
    if (response.status === 401 && code === 'signed_out') {
      window.dispatchEvent(new Event(SIGNED_OUT_EVENT));
    }
    throw new PlatformApiError(
      response.status,
      code,
      answer?.message ?? response.statusText,
      answer?.field,
    );
  }
  return answer as T;
};

// Every request of the platform's API.
export const platformApi = {
  // Get what a visitor needs to know about the site.
  getPlatformInfo: () => request<PlatformInfo>('GET', '/platform'),
  // Get who is signed in.
  getAccountSession: () => request<PlatformSession>('GET', '/account/session'),
  // Get a proof-of-work challenge.
  getProofChallenge: () => request<ProofChallenge>('GET', '/account/challenge'),
  // Check whether a username can be taken.
  getUsernameAvailability: (query: { username: string }) =>
    request<{ available: boolean; code?: 'taken' | 'invalid' | 'reserved' }>(
      'GET',
      '/account/availability',
      undefined,
      query,
    ),
  // Create an account and sign in.
  signUp: (body: {
    username: string;
    email: string;
    password: string;
    acceptTerms: boolean;
    language?: string;
    website?: string;
    proof: ProofSolution;
  }) => request<PlatformSession>('POST', '/account/signup', body),
  // Sign in with a username or email address.
  signIn: (body: { login: string; password: string; proof?: ProofSolution }) =>
    request<PlatformSession>('POST', '/account/signin', body),
  // Sign out this browser.
  signOut: () => request<void>('POST', '/account/signout'),
  // Confirm the email address with the code that was sent.
  verifyEmail: (body: { code: string }) =>
    request<PlatformSession>('POST', '/account/verify', body),
  // Send a new code.
  resendVerification: () => request<void>('POST', '/account/verify/resend'),
  // Send a code to choose a new password. The answer never says whether the account exists.
  forgotPassword: (body: { email: string; proof: ProofSolution }) =>
    request<void>('POST', '/account/password/forgot', body),
  // Choose a new password with a code.
  resetPassword: (body: { email: string; code: string; password: string }) =>
    request<PlatformSession>('POST', '/account/password/reset', body),
  // Change the password and sign out everywhere else.
  changePassword: (body: { current: string; password: string }) =>
    request<void>('PUT', '/account/password', body),
  // Change the email address.
  changeEmail: (body: { password: string; email: string }) =>
    request<PlatformAccount>('PUT', '/account/email', body),
  // Change the public profile.
  updateProfile: (body: { bio: string; links: SocialLink[] }) =>
    request<PlatformAccount>('PUT', '/account/profile', body),
  // Change language and theme.
  updatePreferences: (body: { language?: string; theme?: 'dark' | 'light' | '' }) =>
    request<PlatformAccount>('PUT', '/account/preferences', body),
  // Set the avatar from a data URL.
  setAvatar: (body: { image: string }) => request<PlatformAccount>('PUT', '/account/avatar', body),
  // Remove the avatar.
  removeAvatar: () => request<PlatformAccount>('DELETE', '/account/avatar'),
  // Set the banner from a data URL.
  setBanner: (body: { image: string }) => request<PlatformAccount>('PUT', '/account/banner', body),
  // Remove the banner.
  removeBanner: () => request<PlatformAccount>('DELETE', '/account/banner'),
  // List the browsers that are signed in.
  getAccountSessions: () => request<AccountSession[]>('GET', '/account/sessions'),
  // Sign out everywhere else.
  endOtherSessions: () => request<void>('DELETE', '/account/sessions'),
  // Sign out one browser.
  endAccountSession: (sessionId: string) =>
    request<void>('DELETE', `/account/sessions/${encodeURIComponent(sessionId)}`),
  // Delete the account and its channel for good.
  deleteAccount: (body: { password: string }) => request<void>('POST', '/account/delete', body),
  // Get a copy of the data of the account.
  exportAccount: () =>
    request<Record<string, unknown>>('GET', '/account/export', undefined, undefined, {
      // Browsers send no Origin with it, and over http nothing else that tells
      // where it comes from.
      'X-DJL-Stream-CSRF-Protection': '1',
    }),
  // List followed channels, live ones first.
  getFollowedChannels: () => request<ChannelList>('GET', '/account/following'),
  // Get level, streak and what was earned today.
  getLevel: () => request<LevelDetails>('GET', '/account/level'),
  // Claim the reward of today.
  claimDailyReward: () => request<LevelDetails>('POST', '/account/level/claim'),
  // List channels, live ones by default.
  getChannels: (
    query: {
      category?: string;
      language?: string;
      sort?: 'viewers' | 'recent';
      state?: 'live' | 'all';
      offset?: number;
      limit?: number;
    } = {},
  ) => request<ChannelList>('GET', '/channels', undefined, query),
  // Search channels and categories.
  searchPlatform: (query: { q: string }) =>
    request<PlatformSearchResults>('GET', '/search', undefined, query),
  // List categories, the most watched first.
  getCategories: () => request<Category[]>('GET', '/categories'),
  // Get the page of a channel.
  getChannel: (handle: string) =>
    request<ChannelPage>('GET', `/channels/${encodeURIComponent(handle)}`),
  // Get the latest messages of a channel.
  getChannelChat: (handle: string) =>
    request<ChatMessage[]>('GET', `/channels/${encodeURIComponent(handle)}/chat`),
  // Follow a channel.
  followChannel: (handle: string) =>
    request<ChannelViewer>('POST', `/channels/${encodeURIComponent(handle)}/follow`),
  // Stop following a channel.
  unfollowChannel: (handle: string) =>
    request<ChannelViewer>('DELETE', `/channels/${encodeURIComponent(handle)}/follow`),
  // Say that a channel is being watched. Sent every 30 seconds.
  watchChannel: (handle: string) =>
    request<{ viewers: number }>('POST', `/channels/${encodeURIComponent(handle)}/watch`),
  // Report a channel, or a message in its chat, to the operator.
  reportChannel: (
    handle: string,
    body: {
      reason:
        | 'violence'
        | 'hate'
        | 'sexual'
        | 'minors'
        | 'intimate'
        | 'self_harm'
        | 'copyright'
        | 'spam'
        | 'impersonation'
        | 'other';
      details?: string;
      messageId?: string;
    },
  ) => request<void>('POST', `/channels/${encodeURIComponent(handle)}/report`, body),
  // Send the operator a notice about copyright, without an account.
  sendCopyrightNotice: (body: {
    name: string;
    address: string;
    email: string;
    work: string;
    workLink?: string;
    right: string;
    channel: string;
    channelGone?: boolean;
    claim: string;
    date: string;
    time: string;
    timeZone: string;
    noDemand: boolean;
    website?: string;
    proof: ProofSolution;
  }) => request<{ reference: string }>('POST', '/copyright-notices', body),
  // Get the chat settings of a channel.
  getChannelChatSettings: (handle: string) =>
    request<ChatSettings>('GET', `/channels/${encodeURIComponent(handle)}/moderation/settings`),
  // Change the chat settings of a channel.
  updateChannelChatSettings: (handle: string, body: ChatSettings) =>
    request<ChatSettings>(
      'PUT',
      `/channels/${encodeURIComponent(handle)}/moderation/settings`,
      body,
    ),
  // Hide or show messages of a channel.
  hideChannelMessages: (handle: string, body: { ids: string[]; visible: boolean }) =>
    request<void>('POST', `/channels/${encodeURIComponent(handle)}/moderation/messages`, body),
  // List who can not chat in a channel.
  getChannelBans: (handle: string, query: { offset?: number; limit?: number } = {}) =>
    request<ChannelPeople>(
      'GET',
      `/channels/${encodeURIComponent(handle)}/moderation/bans`,
      undefined,
      query,
    ),
  // Keep somebody from chatting in a channel.
  banFromChannel: (handle: string, username: string, body: { minutes?: number; reason?: string }) =>
    request<void>(
      'PUT',
      `/channels/${encodeURIComponent(handle)}/moderation/bans/${encodeURIComponent(username)}`,
      body,
    ),
  // Let somebody chat in a channel again.
  unbanFromChannel: (handle: string, username: string) =>
    request<void>(
      'DELETE',
      `/channels/${encodeURIComponent(handle)}/moderation/bans/${encodeURIComponent(username)}`,
    ),
  // List the moderators of a channel.
  getChannelModerators: (handle: string) =>
    request<ChannelPeople>('GET', `/channels/${encodeURIComponent(handle)}/moderation/moderators`),
  // Make somebody a moderator of a channel.
  addChannelModerator: (handle: string, username: string) =>
    request<void>(
      'PUT',
      `/channels/${encodeURIComponent(handle)}/moderation/moderators/${encodeURIComponent(username)}`,
    ),
  // Take back the role of a moderator.
  removeChannelModerator: (handle: string, username: string) =>
    request<void>(
      'DELETE',
      `/channels/${encodeURIComponent(handle)}/moderation/moderators/${encodeURIComponent(username)}`,
    ),
  // Get the details of one's own channel.
  getCreatorChannel: () => request<CreatorChannel>('GET', '/creator/channel'),
  // Change the details of one's own channel.
  updateCreatorChannel: (body: CreatorChannel) =>
    request<CreatorChannel>('PUT', '/creator/channel', body),
  // Get the stream key.
  getCreatorStreamKey: () => request<StreamKeyDetails>('GET', '/creator/streamkey'),
  // Replace the stream key.
  resetCreatorStreamKey: () => request<StreamKeyDetails>('POST', '/creator/streamkey'),
  // Get how one's own stream is doing.
  getCreatorStatus: () => request<CreatorStatus>('GET', '/creator/status'),
  // End one's own stream.
  endCreatorStream: () => request<void>('POST', '/creator/stream/end'),
  // Get how one's own channel did.
  getCreatorStats: (query: { days?: number } = {}) =>
    request<CreatorStats>('GET', '/creator/stats', undefined, query),
  // List followers, the newest first.
  getCreatorFollowers: (query: { offset?: number; limit?: number } = {}) =>
    request<ChannelPeople>('GET', '/creator/followers', undefined, query),
  // Get the settings of the platform.
  getPlatformSettings: () => request<PlatformSettings>('GET', '/admin/platform/settings'),
  // Change the settings of the platform.
  updatePlatformSettings: (body: PlatformSettings) =>
    request<PlatformSettings>('PUT', '/admin/platform/settings', body),
  // Send an email to check the settings.
  sendTestEmail: (body: { to: string }) =>
    request<void>('POST', '/admin/platform/settings/testemail', body),
  // List accounts.
  getPlatformAccounts: (
    query: {
      // Only this account.
      id?: string;
      q?: string;
      state?: 'all' | 'suspended' | 'live';
      offset?: number;
      limit?: number;
    } = {},
  ) => request<AdminAccountList>('GET', '/admin/platform/accounts', undefined, query),
  // Suspend an account and end its stream.
  suspendAccount: (accountId: string, body: { reason: string }) =>
    request<void>(
      'POST',
      `/admin/platform/accounts/${encodeURIComponent(accountId)}/suspend`,
      body,
    ),
  // Lift the suspension of an account.
  restoreAccount: (accountId: string) =>
    request<void>('DELETE', `/admin/platform/accounts/${encodeURIComponent(accountId)}/suspend`),
  // Delete an account and its channel for good.
  deletePlatformAccount: (accountId: string) =>
    request<void>('DELETE', `/admin/platform/accounts/${encodeURIComponent(accountId)}`),
  // End the stream of a channel.
  endPlatformStream: (accountId: string) =>
    request<void>('POST', `/admin/platform/accounts/${encodeURIComponent(accountId)}/stream/end`),
  // Take down the texts, links and pictures of a channel.
  clearPlatformProfile: (accountId: string) =>
    request<void>('DELETE', `/admin/platform/accounts/${encodeURIComponent(accountId)}/profile`),
  // Keep a record of what is known about an account.
  keepAccountRecord: (accountId: string, body: { kind: AccountRecordKind; note: string }) =>
    request<AccountRecord>(
      'POST',
      `/admin/platform/accounts/${encodeURIComponent(accountId)}/records`,
      body,
    ),
  // List the records of accounts.
  getAccountRecords: (query: { offset?: number; limit?: number } = {}) =>
    request<AccountRecordList>('GET', '/admin/platform/records', undefined, query),
  // Keep a record for longer.
  extendAccountRecord: (recordId: string, body: { keepUntil: string }) =>
    request<AccountRecord>('PUT', `/admin/platform/records/${encodeURIComponent(recordId)}`, body),
  // Delete a record before its time.
  deleteAccountRecord: (recordId: string) =>
    request<void>('DELETE', `/admin/platform/records/${encodeURIComponent(recordId)}`),
  // List what the operator did.
  getAdminActions: (query: { offset?: number; limit?: number } = {}) =>
    request<AdminActionList>('GET', '/admin/platform/actions', undefined, query),
  // List who can't sign up or go live.
  getBlockedSources: () => request<BlockedSource[]>('GET', '/admin/platform/blocked'),
  // Keep an email domain or a network from signing up and going live.
  blockSource: (body: { value: string; note?: string }) =>
    request<BlockedSource>('POST', '/admin/platform/blocked', body),
  // Let an email domain or a network in again.
  unblockSource: (sourceId: string) =>
    request<void>('DELETE', `/admin/platform/blocked/${encodeURIComponent(sourceId)}`),
  // List the copyright notices.
  getCopyrightNotices: (query: { offset?: number; limit?: number } = {}) =>
    request<CopyrightNoticeList>('GET', '/admin/platform/copyright-notices', undefined, query),
  // Count the copyright notices that the operator has to do something about.
  countCopyrightNotices: () =>
    request<{ open: number }>('GET', '/admin/platform/copyright-notices/count'),
  // Get everything about a copyright notice.
  getCopyrightNotice: (noticeId: string) =>
    request<CopyrightNoticeDetails>(
      'GET',
      `/admin/platform/copyright-notices/${encodeURIComponent(noticeId)}`,
    ),
  // Enter a copyright notice that came by email.
  enterCopyrightNotice: (body: {
    name: string;
    email?: string;
    channel: string;
    channelGone?: boolean;
    receivedAt: string;
    text: string;
  }) => request<CopyrightNoticeDetails>('POST', '/admin/platform/copyright-notices', body),
  // Throw out several copyright notices without telling anybody.
  markCopyrightNoticesAsSpam: (body: { ids: string[] }) =>
    request<{ count: number }>('POST', '/admin/platform/copyright-notices/spam', body),
  // Forward a copyright notice to the owner of the channel.
  forwardCopyrightNotice: (noticeId: string, body: { byHand: boolean }) =>
    request<CopyrightNoticeDetails>(
      'POST',
      `/admin/platform/copyright-notices/${encodeURIComponent(noticeId)}/forward`,
      body,
    ),
  // Say why a copyright notice is not forwarded.
  refuseCopyrightNotice: (noticeId: string, body: { reason: string; tellClaimant: boolean }) =>
    request<CopyrightNoticeDetails>(
      'POST',
      `/admin/platform/copyright-notices/${encodeURIComponent(noticeId)}/refuse`,
      body,
    ),
  // Tell the claimant what became of a notice.
  tellCopyrightClaimant: (noticeId: string, body: { byHand: boolean }) =>
    request<CopyrightNoticeDetails>(
      'POST',
      `/admin/platform/copyright-notices/${encodeURIComponent(noticeId)}/tell`,
      body,
    ),
  // Keep a notice for a year, because of a court case.
  keepCopyrightNoticeForCourt: (noticeId: string) =>
    request<CopyrightNoticeDetails>(
      'POST',
      `/admin/platform/copyright-notices/${encodeURIComponent(noticeId)}/court`,
    ),
  // Count open reports.
  countPlatformReports: () => request<OpenReports>('GET', '/admin/platform/reports/count'),
  // List open reports.
  getPlatformReports: (query: { offset?: number; limit?: number } = {}) =>
    request<ChannelReportList>('GET', '/admin/platform/reports', undefined, query),
  // Mark a report as handled.
  resolvePlatformReport: (reportId: string, body: { note?: string } = {}) =>
    request<void>('POST', `/admin/platform/reports/${encodeURIComponent(reportId)}/resolve`, body),
  // Get the notice on top of every page.
  getSiteNotice: () => request<SiteNoticeSettings>('GET', '/admin/platform/notice'),
  // Change the notice on top of every page.
  updateSiteNotice: (body: SiteNoticeSettings) =>
    request<SiteNoticeSettings>('PUT', '/admin/platform/notice', body),
  // List the latest emails to everybody with an account.
  getAnnouncements: () => request<AnnouncementList>('GET', '/admin/platform/announcements'),
  // Write to everybody with an account.
  startAnnouncement: (body: AnnouncementDraft) =>
    request<Announcement>('POST', '/admin/platform/announcements', body),
  // Send such an email to one address.
  testAnnouncement: (body: { to: string; subject: string; body: string }) =>
    request<void>('POST', '/admin/platform/announcements/test', body),
  // Stop writing to people.
  stopAnnouncement: (id: string) =>
    request<Announcement>('POST', `/admin/platform/announcements/${encodeURIComponent(id)}/stop`),
  // Go on writing to people, and try again where it failed.
  resumeAnnouncement: (id: string, body: { perHour: number; perDay: number }) =>
    request<Announcement>(
      'POST',
      `/admin/platform/announcements/${encodeURIComponent(id)}/resume`,
      body,
    ),
  // Add or rename a category.
  savePlatformCategory: (slug: string, body: { name: string }) =>
    request<Category>('PUT', `/admin/platform/categories/${encodeURIComponent(slug)}`, body),
  // Delete a category.
  deletePlatformCategory: (slug: string) =>
    request<void>('DELETE', `/admin/platform/categories/${encodeURIComponent(slug)}`),
};
