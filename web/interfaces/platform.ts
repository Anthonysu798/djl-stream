// The shapes of the platform's API, as openapi.yaml describes them. Dates are
// ISO strings.

// Why a request to the platform was refused.
export type PlatformError = {
  // What went wrong, for the interface to translate.
  code: string;
  // The same in English.
  message: string;
  // The field of the request that has to change.
  field?: string;
};

// Who runs the site, for the legal pages. What is not filled in is empty.
export type PlatformOperator = {
  // The legal name of the person or company.
  name: string;
  address: string;
  // An email address or the https address of a contact page.
  contact: string;
  // Whose law applies, such as "the laws of Ontario, Canada".
  law: string;
  // Name or title of the person in charge of personal data.
  privacyPerson: string;
  // Where to write about personal data. The same kind of address as contact, which
  // is used while this is empty.
  privacyContact: string;
};

// What a visitor needs to know about the site.
export type PlatformInfo = {
  name: string;
  signupsOpen: boolean;
  // Whether this server can send email. Without it nothing has to be verified.
  emailEnabled: boolean;
  // Channels that are live.
  streaming: number;
  // Viewers on all of them.
  watching: number;
  operator: PlatformOperator;
  notice?: SiteNotice;
};

// A short text of the operator for every page.
export type SiteNotice = {
  // Another one for every new text.
  id: string;
  text: string;
  linkUrl?: string;
};

// A link on a profile.
export type SocialLink = {
  platform: string;
  url: string;
};

// The signed-in person.
export type PlatformAccount = {
  id: string;
  username: string;
  email: string;
  emailVerified: boolean;
  // A new address that replaces the one above once it is verified.
  pendingEmail?: string;
  // The day until which the address has to be verified, or the account is deleted.
  // Missing until a code was sent, and for an account that stays.
  confirmBy?: string;
  avatarUrl?: string;
  bannerUrl?: string;
  bio: string;
  links: SocialLink[];
  language: string;
  theme: string;
  createdAt: string;
};

// How far somebody is.
export type LevelSummary = {
  level: number;
  xp: number;
  levelStartXp: number;
  // The XP at which the next level starts. The same as levelStartXp at the highest level.
  nextLevelXp: number;
  streakDays: number;
  // Whether today's reward is still there.
  canClaim: boolean;
  // The XP of the next daily reward.
  nextReward: number;
};

// What one kind of activity earned today.
export type XpSource = {
  source: 'watch' | 'chat' | 'follow' | 'stream' | 'daily';
  xp: number;
  limit: number;
};

// Everything on the level page.
export type LevelDetails = {
  summary: LevelSummary;
  longestStreak: number;
  today: XpSource[];
  // The days of the last 7 with a claimed reward, as YYYY-MM-DD in UTC.
  claimedDays: string[];
};

// Who is signed in. Without account nobody is.
export type PlatformSession = {
  account?: PlatformAccount;
  // Opens the chat socket.
  chatAccessToken?: string;
  level?: LevelSummary;
  isLive: boolean;
};

// Find the number whose SHA-256 together with the salt is the challenge.
export type ProofChallenge = {
  salt: string;
  challenge: string;
  maxNumber: number;
  signature: string;
};

// A solved challenge. It works once.
export type ProofSolution = {
  salt: string;
  challenge: string;
  number: number;
  signature: string;
};

// A browser that is signed in.
export type AccountSession = {
  id: string;
  current: boolean;
  createdAt: string;
  lastSeenAt: string;
  userAgent: string;
  ipAddress: string;
};

// What a stream is about.
export type Category = {
  slug: string;
  name: string;
  // Live channels in it.
  channels: number;
  viewers: number;
};

// A channel in a list.
export type ChannelCard = {
  id: string;
  // The address of the channel.
  handle: string;
  name: string;
  avatarUrl?: string;
  title: string;
  category?: Category;
  language: string;
  tags: string[];
  mature: boolean;
  isLive: boolean;
  viewers: number;
  startedAt?: string;
  lastLiveAt?: string;
  thumbnailUrl?: string;
  followerCount: number;
};

// Some of the channels that match.
export type ChannelList = {
  total: number;
  channels: ChannelCard[];
};

// What a visitor has to know before chatting.
export type ChatRules = {
  protection: 'off' | 'low' | 'medium' | 'high';
  slowModeSeconds: number;
  // How long somebody must have followed. -1 when everybody may chat.
  followersOnlyMinutes: number;
  minAccountAgeMinutes: number;
  minLevel: number;
  allowLinks: boolean;
  // The rules in the words of the owner.
  rules: string;
};

// The chat rules with what only the owner and moderators see.
export type ChatSettings = {
  rules: ChatRules;
  blockedWords: string[];
};

// What the signed-in person is to a channel.
export type ChannelViewer = {
  isFollowing: boolean;
  followedAt?: string;
  isOwner: boolean;
  isModerator: boolean;
  bannedUntil?: string;
  isBanned: boolean;
};

// A time that a channel was live.
export type Broadcast = {
  id: string;
  title: string;
  category?: Category;
  startedAt: string;
  endedAt?: string;
  peakViewers: number;
  averageViewers: number;
};

// Everything on the page of a channel.
export type ChannelPage = {
  channel: ChannelCard;
  bannerUrl?: string;
  bio: string;
  links: SocialLink[];
  createdAt: string;
  level: number;
  // The HLS playlist while the channel is live.
  playbackUrl?: string;
  // Whether the channel is live but its creator has lost the connection.
  reconnecting: boolean;
  viewer: ChannelViewer;
  chat: ChatRules;
  // The latest ones that have ended.
  broadcasts: Broadcast[];
};

// Channels and categories that match.
export type PlatformSearchResults = {
  channels: ChannelCard[];
  categories: Category[];
};

// What the owner says about the channel.
export type CreatorChannel = {
  title: string;
  categorySlug: string;
  language: string;
  tags: string[];
  mature: boolean;
  // Whether search engines may show the channel. Always in an answer. Left out of
  // a request to keep it as it is.
  searchEngines?: boolean;
};

// What the broadcasting software needs.
export type StreamKeyDetails = {
  serverUrl: string;
  streamKey: string;
};

// The video that arrives.
export type CreatorVideo = {
  width: number;
  height: number;
  framerate: number;
  videoCodec: string;
  audioCodec: string;
  // kbit/s
  videoBitrate: number;
  // kbit/s
  audioBitrate: number;
  encoder: string;
};

// How the stream is doing.
export type CreatorStatus = {
  isLive: boolean;
  reconnecting: boolean;
  startedAt?: string;
  viewers: number;
  peakViewers: number;
  followerCount: number;
  // Where the broadcasting software sends the stream.
  serverUrl: string;
  // Why the latest attempt to go live was refused.
  refused?:
    'server_full' | 'suspended' | 'email_unverified' | 'already_live' | 'no_video' | 'blocked';
  video?: CreatorVideo;
};

// A number for one UTC day.
export type DayCount = {
  day: string;
  count: number;
};

// How the channel did.
export type CreatorStats = {
  // New followers per day.
  followers: DayCount[];
  // Average viewers per day.
  viewers: DayCount[];
  followerCount: number;
  newFollowers: number;
  minutesLive: number;
  averageViewers: number;
  peakViewers: number;
  broadcasts: Broadcast[];
};

// A follower, moderator or banned person of a channel.
export type ChannelPerson = {
  username: string;
  avatarUrl?: string;
  level: number;
  since: string;
  until?: string;
  reason?: string;
};

// Some of the people of a channel.
export type ChannelPeople = {
  total: number;
  people: ChannelPerson[];
};

// An account as the operator sees it.
export type AdminAccount = {
  id: string;
  username: string;
  email: string;
  emailVerified: boolean;
  avatarUrl?: string;
  createdAt: string;
  lastSeenAt?: string;
  suspendedAt?: string;
  suspendedReason: string;
  isLive: boolean;
  followerCount: number;
};

// Some of the accounts that match.
export type AdminAccountList = {
  total: number;
  accounts: AdminAccount[];
};

// A complaint about a channel, or about a message in its chat.
export type ChannelReport = {
  id: string;
  // Where it was. Empty when the channel of a message is gone.
  channel: string;
  // Whom it is about: the owner of the channel, or the author of the message. Empty
  // for the server's own channel, and for a message whose author had deleted their
  // account.
  accountId: string;
  username: string;
  // Whether that account is suspended by now.
  suspended: boolean;
  // Empty once the account of the reporter was deleted.
  reporter: string;
  reason: string;
  details: string;
  createdAt: string;
  // Whether it can't wait. These come first.
  urgent: boolean;
  // Of the broadcast that was live. Missing if the channel was not.
  broadcastTitle?: string;
  broadcastStartedAt?: string;
  // A copy of the message. Missing if it is about the channel.
  message?: {
    html: string;
    sentAt?: string;
    // Whether it was hidden in the chat before the report.
    hidden: boolean;
  };
};

// Some of the open reports, and how many there are.
export type ChannelReportList = {
  total: number;
  reports: ChannelReport[];
};

// How many reports the operator has not handled.
export type OpenReports = {
  total: number;
  urgent: number;
};

export type AccountRecordKind = 'safety' | 'copyright' | 'other';

// What was known about an account at one moment. The download has the content.
export type AccountRecord = {
  id: string;
  username: string;
  // Missing once the account was deleted.
  accountId?: string;
  kind: AccountRecordKind;
  cause: 'suspended' | 'deleted' | 'requested';
  note: string;
  createdAt: string;
  keepUntil: string;
};

export type AccountRecordList = {
  total: number;
  records: AccountRecord[];
};

// A claim that a channel used the work of somebody else.
export type CopyrightNotice = {
  id: string;
  // What the claimant calls it by.
  reference: string;
  source: 'form' | 'email';
  receivedAt: string;
  claimant: string;
  // Empty when it is not known.
  claimantEmail: string;
  // The name of the channel when the notice came.
  channel: string;
  state: 'new' | 'forwarded' | 'refused';
  handledAt?: string;
  // Whether the claimant still has to hear what became of it.
  untold: boolean;
  toldAt?: string;
  courtAt?: string;
  keepUntil: string;
};

export type CopyrightNoticeList = {
  total: number;
  // Those first that the operator has to do something about.
  notices: CopyrightNotice[];
};

// An email about a notice, to read or to send by hand.
export type CopyrightLetter = {
  // Empty when no address is known.
  to: string;
  subject: string;
  body: string;
};

export type CopyrightNoticeDetails = {
  notice: CopyrightNotice;
  // The whole notice. Empty for spam.
  text: string;
  // Why it was not forwarded.
  reason: string;
  // Whose channel it was when the notice came. Missing when nobody is known.
  owner?: {
    username: string;
    // Missing once the account was deleted.
    accountId?: string;
    signedUpAt: string;
  };
  // Whether the account was made after the time that the notice is about.
  isNewerAccount: boolean;
  // Missing when nobody is known, and once the claimant knows that it was forwarded.
  ownerLetter?: CopyrightLetter;
  // What the claimant still has to get.
  claimantLetter?: CopyrightLetter;
  emailEnabled: boolean;
  // Why the claimant did not get an email just now.
  mailProblem?: string;
};

// Something that the operator did.
export type AdminAction = {
  id: number;
  createdAt: string;
  action: string;
  // A username, or what was blocked.
  target: string;
  note: string;
  ipAddress: string;
};

export type AdminActionList = {
  total: number;
  actions: AdminAction[];
};

// Who can't sign up or go live.
export type BlockedSource = {
  id: string;
  kind: 'domain' | 'address';
  value: string;
  note: string;
  createdAt: string;
};

// The notice on top of every page. Without a text there is none.
export type SiteNoticeSettings = {
  text: string;
  // An https address or a path of this site. Empty for none.
  linkUrl: string;
  // When it goes away by itself.
  until?: string;
};

// An email to everybody with an account.
export type AnnouncementDraft = {
  subject: string;
  // Plain text.
  body: string;
  includeSuspended: boolean;
  // How many emails are sent in an hour.
  perHour: number;
  // How many emails are sent on a UTC day at most.
  perDay: number;
};

// Somebody who did not get the email.
export type AnnouncementFailure = {
  username: string;
  reason: string;
  // Whether it may have arrived. Such an email is never sent again.
  unsure: boolean;
};

// An email to everybody with an account, and how far it is.
export type Announcement = AnnouncementDraft & {
  id: string;
  state: 'sending' | 'stopped' | 'done';
  // Why it stopped by itself.
  problem: string;
  createdAt: string;
  // When it was done or last stopped.
  endedAt?: string;
  // When it goes on, once the limit of the day is reached.
  pausedUntil?: string;
  // Whether the list of people was deleted, so that it can't go on.
  isOver: boolean;
  waiting: number;
  sent: number;
  failed: number;
  unsure: number;
  // The first of them.
  failures: AnnouncementFailure[];
};

// The latest emails to everybody.
export type AnnouncementList = {
  audience: {
    // Accounts with a confirmed address.
    active: number;
    // Suspended accounts with a confirmed address.
    suspended: number;
    // Accounts that nobody can write to.
    unconfirmed: number;
  };
  emailEnabled: boolean;
  announcements: Announcement[];
};

// How the operator runs the platform.
export type PlatformSettings = {
  signupsOpen: boolean;
  maxLiveChannels: number;
  // Shown to creators. Empty to work it out from the address of the site.
  streamServerUrl: string;
  smtpHost: string;
  smtpPort: number;
  smtpUsername: string;
  // Only sent to the server. Left out to keep the one there is.
  smtpPassword?: string;
  smtpPasswordSet: boolean;
  smtpFrom: string;
  smtpSecurity: 'starttls' | 'tls' | 'none';
  operator: PlatformOperator;
};
