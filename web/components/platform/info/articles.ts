import { Localization } from '../../../types/localization';

const { Account, Creator, Errors, Info, Shell } = Localization.Platform;

export type HelpTopic = 'start' | 'streaming' | 'chat' | 'account';

// A paragraph, steps in their order, or things that belong together.
export type HelpBlock = string | { steps: string[] } | { list: string[] };

export type HelpArticle = {
  slug: string;
  topic: HelpTopic;
  // Every text is a key.
  title: string;
  body: HelpBlock[];
  // The page where one does what the article is about.
  action?: { href: string; label: string };
  related: string[];
};

export const HELP_TOPICS: { topic: HelpTopic; title: string }[] = [
  { topic: 'start', title: Info.topicStart },
  { topic: 'streaming', title: Info.topicStreaming },
  { topic: 'chat', title: Info.topicChat },
  { topic: 'account', title: Info.topicAccount },
];

export const HELP_ARTICLES: HelpArticle[] = [
  {
    slug: 'create-account',
    topic: 'start',
    title: Info.signUpTitle,
    body: [Info.signUpForm, Info.signUpName, Info.signUpCheck, Info.signUpRefused],
    action: { href: '/signup', label: Shell.signUp },
    related: ['verify-email', 'go-live', 'follow-channels'],
  },
  {
    slug: 'verify-email',
    topic: 'start',
    title: Info.verifyTitle,
    body: [Info.verifyCode, Info.verifyWhy, Info.verifyMissing],
    related: ['create-account', 'change-password', 'stream-refused'],
  },
  {
    slug: 'follow-channels',
    topic: 'start',
    title: Info.followTitle,
    body: [Info.followHow, Info.followWhere, Info.followSeen],
    action: { href: '/browse', label: Shell.browse },
    related: ['levels', 'chat-rules'],
  },
  {
    slug: 'change-language',
    topic: 'start',
    title: Info.languageTitle,
    body: [Info.languageHow, Info.languageLimits],
    related: ['create-account', 'keyboard'],
  },
  {
    slug: 'keyboard',
    topic: 'start',
    title: Info.keyboardTitle,
    body: [
      Info.keyboardHow,
      {
        list: [
          Info.keyboardPlay,
          Info.keyboardSound,
          Info.keyboardScreen,
          Info.keyboardChat,
          Info.keyboardSearch,
        ],
      },
      Info.keyboardOff,
      Info.keyboardReader,
    ],
    related: ['change-language', 'chat-rules'],
  },
  {
    slug: 'go-live',
    topic: 'streaming',
    title: Info.liveTitle,
    body: [
      { steps: [Info.liveKey, Info.liveSetup, Info.liveStart] },
      Info.liveSecret,
      Info.liveOther,
    ],
    action: { href: '/dashboard', label: Shell.dashboard },
    related: ['video-settings', 'stream-refused', 'moderators'],
  },
  {
    slug: 'video-settings',
    topic: 'streaming',
    title: Info.videoTitle,
    body: [Info.videoFormat, Info.videoStart, Info.videoUpload, Info.videoTrouble],
    related: ['go-live', 'stream-refused'],
  },
  {
    slug: 'stream-refused',
    topic: 'streaming',
    title: Info.refusedTitle,
    body: [
      Info.refusedWhere,
      {
        list: [
          Info.refusedFull,
          Info.refusedEmail,
          Info.refusedTwice,
          Info.refusedSuspended,
          Errors.blocked,
          Creator.noVideoTitle,
        ],
      },
      Creator.noVideoHint,
      Info.refusedKey,
    ],
    action: { href: '/dashboard', label: Shell.dashboard },
    related: ['go-live', 'verify-email', 'video-settings'],
  },
  {
    slug: 'chat-rules',
    topic: 'chat',
    title: Info.chatTitle,
    body: [Info.chatAccount, Info.chatRules, Info.chatProtection, Info.chatReason],
    related: ['verify-email', 'moderators', 'levels'],
  },
  {
    slug: 'moderators',
    topic: 'chat',
    title: Info.modsTitle,
    body: [Info.modsRole, Info.modsBan, Info.modsAppeal],
    related: ['chat-rules', 'report-channel'],
  },
  {
    slug: 'report-channel',
    topic: 'chat',
    title: Info.reportTitle,
    body: [Info.reportHow, Info.reportMessage, Info.reportWho, Info.reportDanger],
    action: { href: '/legal/guidelines', label: Shell.guidelines },
    related: ['moderators', 'chat-rules'],
  },
  {
    slug: 'levels',
    topic: 'chat',
    title: Info.levelTitle,
    body: [Info.levelEarn, Info.levelDaily, Info.levelUse],
    action: { href: '/level', label: Account.level },
    related: ['chat-rules', 'follow-channels'],
  },
  {
    slug: 'change-password',
    topic: 'account',
    title: Info.passwordTitle,
    body: [Info.passwordChange, Info.passwordSessions, Info.passwordForgot],
    action: { href: '/settings/security', label: Account.security },
    related: ['verify-email', 'delete-account'],
  },
  {
    slug: 'delete-account',
    topic: 'account',
    title: Info.deleteTitle,
    body: [Info.deleteHow, Info.deleteCopy, Info.deleteWhat, Info.deleteLater, Info.deleteRecord],
    action: { href: '/settings/security', label: Account.security },
    related: ['change-password', 'create-account'],
  },
  {
    slug: 'search-engines',
    topic: 'account',
    title: Info.searchTitle,
    body: [Info.searchHow, Info.searchLimits],
    action: { href: '/dashboard', label: Shell.dashboard },
    related: ['go-live', 'delete-account'],
  },
];

export const TOP_ARTICLES = ['go-live', 'stream-refused', 'chat-rules', 'verify-email'];

export const articleBySlug = (slug: string) => HELP_ARTICLES.find(article => article.slug === slug);

// Every paragraph, step and point of an article.
export const textsOf = (article: HelpArticle): string[] =>
  article.body.flatMap(block => {
    if (typeof block === 'string') return [block];
    return 'steps' in block ? block.steps : block.list;
  });

// What stands for an article in lists and search engines.
export const leadOf = (article: HelpArticle): string => textsOf(article)[0];
