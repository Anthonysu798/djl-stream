// DEFAULT VALUES
import { fetchData, SERVER_CONFIG_UPDATE_URL } from './apis';
import { ApiPostArgs, VideoVariant, SocialHandle } from '../types/config-section';
import { DEFAULT_TEXTFIELD_URL_PATTERN } from './validators';

const TEXT_MAXLENGTH = 255;

export const RESET_TIMEOUT = 3000;

// CONFIG API ENDPOINTS
export const API_CUSTOM_CONTENT = '/pagecontent';
export const API_CUSTOM_CSS_STYLES = '/customstyles';
export const API_CUSTOM_JAVASCRIPT = '/customjavascript';
export const API_S3_INFO = '/s3';
export const API_SERVER_OFFLINE_MESSAGE = '/offlinemessage';
export const API_SOCIAL_HANDLES = '/socialhandles';
export const API_VIDEO_SEGMENTS = '/video/streamlatencylevel';
export const API_VIDEO_RECONNECT_WAIT = '/video/reconnectwait';
export const API_RECORDINGS_ENABLED = '/recordings/enabled';
export const API_RECORDINGS_LIMIT = '/recordings/limit';
export const API_VIDEO_VARIANTS = '/video/streamoutputvariants';
export const API_YP_SWITCH = '/directoryenabled';
export const API_CHAT_FORBIDDEN_USERNAMES = '/chat/forbiddenusernames';
export const API_CHAT_BLOCKED_WORDS = '/chat/blockedwords';
export const API_CHAT_SUGGESTED_USERNAMES = '/chat/suggestedusernames';
export const API_EXTERNAL_ACTIONS = '/externalactions';
export const API_VIDEO_CODEC = '/video/codec';
export const API_AUTOPLAY = '/autoplay';

const API_FFMPEG = '/ffmpegpath';
const API_INSTANCE_URL = '/serverurl';
const API_LOGO = '/logo';
const API_FAVICON = '/favicon';
const API_NSFW_SWITCH = '/nsfw';
const API_RTMP_PORT = '/rtmpserverport';
const API_RTMP_ADDRESS = '/rtmpserverbindaddress';
const API_SERVER_SUMMARY = '/serversummary';
const API_SERVER_WELCOME_MESSAGE = '/welcomemessage';
const API_SERVER_NAME = '/name';
const API_STREAM_KEY = '/adminpass';
const API_STREAM_TITLE = '/streamtitle';
const API_TAGS = '/tags';
const API_WEB_PORT = '/webserverport';
const API_HIDE_VIEWER_COUNT = '/hideviewercount';
const API_CHAT_DISABLE = '/chat/disable';
const API_CHAT_JOIN_MESSAGES_ENABLED = '/chat/joinmessagesenabled';
const API_CHAT_ESTABLISHED_MODE = '/chat/establishedusermode';
const API_CHAT_SPAM_PROTECTION_ENABLED = '/chat/spamprotectionenabled';
const API_CHAT_SLUR_FILTER_ENABLED = '/chat/slurfilterenabled';
const API_CHAT_REQUIRE_AUTHENTICATION = '/chat/requireauthentication';
const API_DISABLE_SEARCH_INDEXING = '/disablesearchindexing';
const API_SOCKET_HOST_OVERRIDE = '/sockethostoverride';
const API_VIDEO_SERVING_ENDPOINT = '/videoservingendpoint';

// Federation
const API_FEDERATION_ENABLED = '/federation/enable';
const API_FEDERATION_PRIVATE = '/federation/private';
const API_FEDERATION_USERNAME = '/federation/username';
const API_FEDERATION_GOLIVE_MESSAGE = '/federation/livemessage';
const API_FEDERATION_SHOW_ENGAGEMENT = '/federation/showengagement';
const API_FEDERATION_ENABLE_QUOTES = '/federation/enablequotes';
const API_FEDERATION_HIDE_FOLLOWERS = '/federation/hidefollowers';
export const API_FEDERATION_BLOCKED_DOMAINS = '/federation/blockdomains';

const TEXTFIELD_TYPE_URL = 'url';

export async function postConfigUpdateToAPI(args: ApiPostArgs) {
  const { apiPath, data, onSuccess, onError } = args;
  try {
    const result = await fetchData(`${SERVER_CONFIG_UPDATE_URL}${apiPath}`, {
      data,
      method: 'POST',
      auth: true,
    });
    if (result.success && onSuccess) {
      onSuccess(result.message);
    } else if (onError) {
      onError(result.message);
    }
  } catch (e) {
    if (onError) {
      onError(e.message);
    }
  }
}

// Some default props to help build out a TextField
export const TEXTFIELD_PROPS_SERVER_NAME = {
  apiPath: API_SERVER_NAME,
  configPath: 'instanceDetails',
  maxLength: TEXT_MAXLENGTH,
  placeholder: 'Harbour Sessions',
  label: 'Name',
  tip: 'Shown at the top of your page and whenever it is shared.',
  required: true,
  useTrimLead: true,
};
export const TEXTFIELD_PROPS_STREAM_TITLE = {
  apiPath: API_STREAM_TITLE,
  configPath: 'instanceDetails',
  maxLength: 100,
  placeholder: 'Doing cool things...',
  label: 'Stream title',
  tip: 'What the stream is about today.',
};
export const TEXTFIELD_PROPS_SERVER_SUMMARY = {
  apiPath: API_SERVER_SUMMARY,
  configPath: 'instanceDetails',
  maxLength: 500,
  placeholder: '',
  label: 'About',
  tip: 'A short introduction to you and what you stream.',
};
export const TEXTFIELD_PROPS_SERVER_WELCOME_MESSAGE = {
  apiPath: API_SERVER_WELCOME_MESSAGE,
  configPath: 'instanceDetails',
  maxLength: 2500,
  placeholder: '',
  label: 'Welcome message',
  tip: 'A system chat message sent to viewers when they first connect to chat. Leave blank to disable.',
};
export const TEXTFIELD_PROPS_LOGO = {
  apiPath: API_LOGO,
  configPath: 'instanceDetails',
  maxLength: 255,
  placeholder: '/img/mylogo.png',
  label: 'Logo',
  tip: 'Upload your logo if you have one (max size 2 MB). We recommend that you use a square image that is at least 256x256. SVGs are discouraged as they cannot be displayed on all social media platforms.',
};
export const TEXTFIELD_PROPS_FAVICON = {
  apiPath: API_FAVICON,
  configPath: 'instanceDetails',
  maxLength: 255,
  placeholder: '',
  label: 'Favicon',
  tip: 'Upload a custom favicon (PNG or ICO format, max 200KB). This icon appears in browser tabs and bookmarks.',
};
export const TEXTFIELD_PROPS_ADMIN_PASSWORD = {
  apiPath: API_STREAM_KEY,
  configPath: '',
  maxLength: TEXT_MAXLENGTH,
  placeholder: '',
  label: 'Admin password',
  tip: 'Keep this somewhere safe. You need it to sign in here.',
  required: true,
  hasComplexityRequirements: true,
};
export const TEXTFIELD_PROPS_FFMPEG = {
  apiPath: API_FFMPEG,
  configPath: '',
  maxLength: TEXT_MAXLENGTH,
  placeholder: '/usr/local/bin/ffmpeg',
  label: 'FFmpeg path',
  tip: 'The absolute path of FFmpeg on this server.',
  required: true,
  hasComplexityRequirements: false,
};
export const TEXTFIELD_PROPS_WEB_PORT = {
  apiPath: API_WEB_PORT,
  configPath: '',
  maxLength: 6,
  placeholder: '8080',
  label: 'Web port',
  tip: 'The port the web server listens on. Default is 8080.',
  required: true,
  hasComplexityRequirements: false,
};
export const TEXTFIELD_PROPS_RTMP_PORT = {
  apiPath: API_RTMP_PORT,
  configPath: '',
  maxLength: 6,
  placeholder: '1935',
  label: 'RTMP port',
  tip: 'The port that accepts broadcasts. Default is 1935.',
  required: true,
  hasComplexityRequirements: false,
};
export const TEXTFIELD_PROPS_RTMP_ADDRESS = {
  apiPath: API_RTMP_ADDRESS,
  configPath: '',
  maxLength: 30,
  placeholder: '0.0.0.0',
  label: 'RTMP address',
  tip: 'The address or interface that accepts broadcasts. Default is 0.0.0.0.',
  required: true,
  hasComplexityRequirements: false,
};
export const TEXTFIELD_PROPS_INSTANCE_URL = {
  apiPath: API_INSTANCE_URL,
  configPath: 'yp',
  maxLength: 255,
  placeholder: 'https://stream.example.com',
  label: 'Server URL',
  tip: 'The full public address of this server, including https://.',
  type: TEXTFIELD_TYPE_URL,
  pattern: DEFAULT_TEXTFIELD_URL_PATTERN,
  useTrim: true,
};

export const TEXTFIELD_PROPS_SOCKET_HOST_OVERRIDE = {
  apiPath: API_SOCKET_HOST_OVERRIDE,
  configPath: '',
  maxLength: 255,
  placeholder: 'https://stream.example.com',
  label: 'Websocket host override',
  tip: 'The direct URL of this server, for chat to connect to when a content delivery network sits in front of it.',
  type: TEXTFIELD_TYPE_URL,
  pattern: DEFAULT_TEXTFIELD_URL_PATTERN,
  useTrim: true,
};

export const TEXTFIELD_PROPS_VIDEO_SERVING_ENDPOINT = {
  apiPath: API_VIDEO_SERVING_ENDPOINT,
  fieldName: 'videoServingEndpoint',
  label: 'Serving endpoint',
  maxLength: 255,
  placeholder: 'https://cdn.example.com',
  tip: 'Optional URL that video content should be accessed from instead of the default. Used with CDNs and specific storage providers. Generally not required.',
  type: TEXTFIELD_TYPE_URL,
  pattern: DEFAULT_TEXTFIELD_URL_PATTERN,
  useTrim: true,
};

// MISC FIELDS
export const FIELD_PROPS_TAGS = {
  apiPath: API_TAGS,
  configPath: 'instanceDetails',
  maxLength: 24,
  placeholder: 'Add a tag',
  required: true,
  label: '',
  tip: '',
};

export const FIELD_PROPS_NSFW = {
  apiPath: API_NSFW_SWITCH,
  configPath: 'instanceDetails',
  label: 'Not safe for work',
  tip: 'Turn this on if you stream explicit or adult content, so your Fediverse posts are marked as sensitive.',
};

export const FIELD_PROPS_YP = {
  apiPath: API_YP_SWITCH,
  configPath: 'yp',
  label: 'List in the directory',
  tip: 'Ask to be listed in the DJL Stream Directory.',
};

export const FIELD_PROPS_HIDE_VIEWER_COUNT = {
  apiPath: API_HIDE_VIEWER_COUNT,
  configPath: '',
  label: 'Hide viewer count',
  tip: 'Viewers will not see how many others are watching.',
};

export const FIELD_PROPS_DISABLE_SEARCH_INDEXING = {
  apiPath: API_DISABLE_SEARCH_INDEXING,
  configPath: '',
  label: 'Hide from search engines',
  tip: 'Ask search engines not to index this site.',
};

export const DEFAULT_VARIANT_STATE: VideoVariant = {
  framerate: 24,
  videoPassthrough: false,
  videoBitrate: 1200,
  audioPassthrough: true, // if false, then CAN set audiobitrate
  audioBitrate: 0,
  cpuUsageLevel: 2,
  scaledHeight: null,
  scaledWidth: null,
  name: '',
};

export const FIELD_PROPS_DISABLE_CHAT = {
  apiPath: API_CHAT_DISABLE,
  configPath: '',
  label: 'Chat',
  tip: 'Let viewers chat while you stream.',
  useSubmit: true,
};

export const FIELD_PROPS_ENABLE_SPAM_PROTECTION = {
  apiPath: API_CHAT_SPAM_PROTECTION_ENABLED,
  configPath: '',
  label: 'Spam protection',
  tip: 'Limits how quickly one person can send messages.',
  useSubmit: true,
};

export const FIELD_PROPS_CHAT_JOIN_MESSAGES_ENABLED = {
  apiPath: API_CHAT_JOIN_MESSAGES_ENABLED,
  configPath: '',
  label: 'Join messages',
  tip: 'Show when a viewer joins the chat.',
  useSubmit: true,
};

export const FIELD_PROPS_ENABLE_CHAT_SLUR_FILTER = {
  apiPath: API_CHAT_SLUR_FILTER_ENABLED,
  configPath: '',
  label: 'Chat language filter',
  tip: 'Filters out messages that contain offensive language.',
  useSubmit: true,
};

export const CHAT_ESTABLISHED_USER_MODE = {
  apiPath: API_CHAT_ESTABLISHED_MODE,
  configPath: '',
  label: 'Established users only',
  tip: 'Only users who have previously been established for some time may chat.',
  useSubmit: true,
};

export const FIELD_PROPS_CHAT_REQUIRE_AUTHENTICATION = {
  apiPath: API_CHAT_REQUIRE_AUTHENTICATION,
  configPath: '',
  label: 'Require sign-in',
  tip: 'Only users who have authenticated may chat.',
  useSubmit: true,
};

export const FIELD_PROPS_ENABLE_FEDERATION = {
  apiPath: API_FEDERATION_ENABLED,
  configPath: 'federation',
  label: 'Social features',
  tip: 'Send and receive activities on the Fediverse.',
  useSubmit: false,
};

export const FIELD_PROPS_FEDERATION_IS_PRIVATE = {
  apiPath: API_FEDERATION_PRIVATE,
  configPath: 'federation',
  label: 'Private',
  tip: 'Follow requests will require approval and only followers will see your activity.',
  useSubmit: true,
};

export const FIELD_PROPS_SHOW_FEDERATION_ENGAGEMENT = {
  apiPath: API_FEDERATION_SHOW_ENGAGEMENT,
  configPath: 'federation',
  label: 'Show engagement',
  tip: 'Following, liking and sharing will appear in the chat feed.',
  useSubmit: true,
};

export const FIELD_PROPS_FEDERATION_ENABLE_QUOTES = {
  apiPath: API_FEDERATION_ENABLE_QUOTES,
  configPath: 'federation',
  label: 'Allow quotes',
  tip: 'Let people on the Fediverse quote your posts in their own.',
  useSubmit: true,
};

export const FIELD_PROPS_FEDERATION_HIDE_FOLLOWERS = {
  apiPath: API_FEDERATION_HIDE_FOLLOWERS,
  configPath: 'federation',
  label: 'Hide followers',
  tip: 'Hide the public "Followers" tab on your stream page. Social features stay enabled.',
  useSubmit: true,
};

export const TEXTFIELD_PROPS_FEDERATION_LIVE_MESSAGE = {
  apiPath: API_FEDERATION_GOLIVE_MESSAGE,
  configPath: 'federation',
  maxLength: 500,
  placeholder: 'My stream has started, tune in!',
  label: 'Live message',
  tip: 'Posted to your followers when you go live. Your tags are added to it. Leave it blank to post nothing.',
};

export const TEXTFIELD_PROPS_FEDERATION_DEFAULT_USER = {
  apiPath: API_FEDERATION_USERNAME,
  configPath: 'federation',
  maxLength: 10,
  placeholder: 'live',
  label: 'Username',
  tip: 'The first part of your address. Letters, numbers and underscores only. Do not change it once people follow you.',
};

export const TEXTFIELD_PROPS_FEDERATION_INSTANCE_URL = {
  apiPath: API_INSTANCE_URL,
  configPath: 'yp',
  maxLength: 255,
  placeholder: 'https://stream.example.com',
  label: 'Server URL',
  tip: 'The public address of this server. Social features need one that starts with https://. Do not change it once people follow you.',
  type: TEXTFIELD_TYPE_URL,
  pattern: DEFAULT_TEXTFIELD_URL_PATTERN,
  useTrim: true,
};

export const FIELD_PROPS_FEDERATION_NSFW = {
  apiPath: API_NSFW_SWITCH,
  configPath: 'instanceDetails',
  label: 'Not safe for work',
  tip: 'Marks previews of your stream as sensitive. Turn this on if you stream explicit or adult content.',
};

// VIDEO VARIANT FORM - framerate
export const FRAMERATE_DEFAULTS = {
  min: 24,
  max: 120,
  defaultValue: 24,
  unit: 'fps',
  incrementBy: null,
  tip: 'Reducing your framerate will decrease the amount of video that needs to be encoded and sent to your viewers, saving CPU and bandwidth at the expense of smoothness.  A lower value is generally is fine for most content.',
};
export const FRAMERATE_SLIDER_MARKS = {
  [FRAMERATE_DEFAULTS.min]: `${FRAMERATE_DEFAULTS.min} ${FRAMERATE_DEFAULTS.unit}`,
  25: ' ',
  30: ' ',
  50: ' ',
  60: ' ',
  90: ' ',
  [FRAMERATE_DEFAULTS.max]: `${FRAMERATE_DEFAULTS.max} ${FRAMERATE_DEFAULTS.unit}`,
};
// VIDEO VARIANT FORM - bitrate
export const VIDEO_BITRATE_DEFAULTS = {
  min: 400,
  max: 13000,
  defaultValue: 1200,
  unit: 'kbps',
  incrementBy: 100,
  tip: 'The overall quality of your stream is generally impacted most by bitrate.',
};

export const VIDEO_NAME_DEFAULTS = {
  fieldName: 'name',
  label: 'Name',
  maxLength: 15,
  placeholder: 'HD or Low',
  tip: 'Shown in the player.',
};

export const VIDEO_BITRATE_SLIDER_MARKS = {
  [VIDEO_BITRATE_DEFAULTS.min]: {
    style: {
      marginInlineStart: '24px',
    },
    label: `${VIDEO_BITRATE_DEFAULTS.min} ${VIDEO_BITRATE_DEFAULTS.unit}`,
  },
  3000: 3000,
  6000: 6000,
  9000: 9000,
  [VIDEO_BITRATE_DEFAULTS.max]: {
    style: {
      marginInlineStart: '-10px',
    },
    label: `${VIDEO_BITRATE_DEFAULTS.max} ${VIDEO_BITRATE_DEFAULTS.unit}`,
  },
};
// VIDEO VARIANT FORM - encoder preset
// CPU

export const ENCODER_RECOMMENDATION_THRESHOLD = {
  VIDEO_HEIGHT: 1080,
  VIDEO_BITRATE: 3000,
  HELP_TEXT:
    'You have only set one video quality variant. If your server has the computing resources, consider adding another, lower-quality variant, so more people can view your content!',
};

export const DEFAULT_SOCIAL_HANDLE: SocialHandle = {
  url: '',
  platform: '',
};

export const OTHER_SOCIAL_HANDLE_OPTION = 'OTHER_SOCIAL_HANDLE_OPTION';

export const S3_TEXT_FIELDS_INFO = {
  accessKey: {
    fieldName: 'accessKey',
    label: 'Access key',
    maxLength: 255,
    placeholder: '',
    tip: '',
  },
  acl: {
    fieldName: 'acl',
    label: 'ACL',
    maxLength: 255,
    placeholder: '',
    tip: 'An access control value to add to your files. Generally not required.',
  },
  bucket: {
    fieldName: 'bucket',
    label: 'Bucket',
    maxLength: 255,
    placeholder: 'my-stream',
    tip: 'Create a new bucket for each server you run.',
  },
  endpoint: {
    fieldName: 'endpoint',
    label: 'Endpoint',
    maxLength: 255,
    placeholder: 'https://s3.example.com',
    tip: 'The full address from your storage provider, including https://.',
    useTrim: true,
    type: TEXTFIELD_TYPE_URL,
    pattern: DEFAULT_TEXTFIELD_URL_PATTERN,
  },
  region: {
    fieldName: 'region',
    label: 'Region',
    maxLength: 255,
    placeholder: 'us-east-1',
    tip: '',
  },
  secret: {
    fieldName: 'secret',
    label: 'Secret key',
    type: 'password',
    maxLength: 255,
    placeholder: '',
    tip: '',
  },
  pathPrefix: {
    fieldName: 'pathPrefix',
    label: 'Path prefix',
    maxLength: 255,
    placeholder: '/my/custom/path',
    tip: 'A folder to put before the final path of each file.',
  },
  forcePathStyle: {
    fieldName: 'forcePathStyle',
    label: 'Force path-style',
    tip: 'Turn this on if your provider does not support virtual-hosted-style URLs, such as Oracle Cloud Object Storage.',
  },
};

export const DISCORD_CONFIG_FIELDS = {
  webhookUrl: {
    fieldName: 'webhook',
    label: 'Webhook URL',
    maxLength: 255,
    placeholder: 'https://discord.com/api/webhooks/837/jf38-6iNEv',
    tip: 'The webhook assigned to your channel.',
    type: TEXTFIELD_TYPE_URL,
    pattern: DEFAULT_TEXTFIELD_URL_PATTERN,
    useTrim: true,
  },
  goLiveMessage: {
    fieldName: 'goLiveMessage',
    label: 'Message',
    maxLength: 300,
    tip: 'Sent each time you go live.',
    placeholder: `I've gone live! Come watch!`,
  },
};

export const BROWSER_PUSH_CONFIG_FIELDS = {
  goLiveMessage: {
    fieldName: 'goLiveMessage',
    label: 'Message',
    maxLength: 200,
    tip: 'Sent each time you go live.',
    placeholder: `I've gone live! Come watch!`,
  },
};

export const PASSWORD_COMPLEXITY_RULES = [
  { min: 8, message: 'At least 8 characters' },
  { max: 192, message: 'At most 192 characters' },
  {
    pattern: /^(?=.*[a-z])/,
    message: 'A lowercase letter',
  },
  {
    pattern: /^(?=.*[A-Z])/,
    message: 'An uppercase letter',
  },
  {
    pattern: /\d/,
    message: 'A number',
  },
  {
    pattern: /^(?=.*?[#?!@$%^&*])/,
    message: 'A special character: !@#$%^&*',
  },
  {
    pattern: /^[^-]+$/,
    message: 'No dashes',
  },
];

export const REGEX_PASSWORD = /^(?=.*?[A-Z])(?=.*?[a-z])(?=.*?[0-9])(?=.*?[!@#$%^&*])[^-]{8,192}$/;

// Stream key validation rules - same as password but WITHOUT special character requirement
// This is needed because some broadcasting software (e.g., Prism Live Studio) strips special characters
export const STREAM_KEY_COMPLEXITY_RULES = [
  { min: 8, message: 'Use at least 8 characters' },
  { max: 192, message: 'Use at most 192 characters' },
  {
    pattern: /^(?=.*[a-z])/,
    message: 'Add a lowercase letter',
  },
  {
    pattern: /^(?=.*[A-Z])/,
    message: 'Add an uppercase letter',
  },
  {
    pattern: /\d/,
    message: 'Add a number',
  },
  {
    pattern: /^[^-]+$/,
    message: 'Dashes are not allowed',
  },
];

export const REGEX_STREAM_KEY = /^(?=.*?[A-Z])(?=.*?[a-z])(?=.*?[0-9])[^-]{8,192}$/;
