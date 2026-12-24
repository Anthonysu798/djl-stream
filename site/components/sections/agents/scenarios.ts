// Checked against openapi.yaml, webserver/handlers/integrations.go and
// webserver/handlers/admin. Names of the permissions are those of the admin.
export type Scope = 'CAN_SEND_MESSAGES' | 'CAN_SEND_SYSTEM_MESSAGES' | 'HAS_ADMIN_ACCESS';

export const scopes: { value: Scope; name: string; hint: string }[] = [
  {
    value: 'CAN_SEND_MESSAGES',
    name: 'Chat as itself',
    hint: 'Send chat messages under the name of the token.',
  },
  {
    value: 'CAN_SEND_SYSTEM_MESSAGES',
    name: 'Send system messages',
    hint: 'Post announcements that come from your server.',
  },
  {
    value: 'HAS_ADMIN_ACCESS',
    name: 'Manage the server',
    hint: 'Change the title, moderate chat, read the status.',
  },
];

export type Call = {
  id: string;
  does: string;
  method: 'GET' | 'POST';
  path: string;
  scope: Scope;
  body?: string;
  answer: string;
  shortened?: boolean;
  // Cannot be made without the answer to the call before it.
  follows?: boolean;
};

export type Line =
  | { kind: 'message'; author: string; color: string; text: string; bot?: boolean }
  | { kind: 'system'; text: string }
  | { kind: 'action'; text: string; strong: string };

export type Scenario = {
  id: string;
  ask: string;
  calls: Call[];
  // What viewers see, given which calls went through.
  chat: (ok: boolean[]) => Line[];
  hook?: { event: string; after: number; body: string };
};

const changed = '{"message":"changed","success":true}';
const sent = '{"message":"sent","success":true}';
const purple = 'var(--color-user-5)';

const status = `{
  "versionNumber": "0.4.0",
  "streamTitle": "Side B: two hours of dub and tape loops",
  "viewerCount": 48,
  "online": true
}`;

export const scenarios: Scenario[] = [
  {
    id: 'welcome',
    ask: 'Rename the stream to Late set and welcome everyone.',
    calls: [
      {
        id: 'title',
        does: 'Change the title',
        method: 'POST',
        path: '/api/integrations/streamtitle',
        scope: 'HAS_ADMIN_ACCESS',
        body: '{"value":"Late set"}',
        answer: changed,
      },
      {
        id: 'system',
        does: 'Post the welcome',
        method: 'POST',
        path: '/api/integrations/chat/system',
        scope: 'CAN_SEND_SYSTEM_MESSAGES',
        body: '{"body":"Welcome to the late set. Say hello and tell us where you are."}',
        answer: sent,
      },
    ],
    chat: ([title, system]) => [
      { kind: 'message', author: 'Marlow', color: purple, text: 'is there more tonight?' },
      ...(title
        ? [{ kind: 'action', text: 'Stream title changed to', strong: 'Late set' } as const]
        : []),
      ...(system
        ? [
            {
              kind: 'system',
              text: 'Welcome to the late set. Say hello and tell us where you are.',
            } as const,
          ]
        : []),
    ],
    hook: {
      event: 'STREAM_TITLE_UPDATED',
      after: 0,
      body: `{
  "eventData": {
    "name": "Lamplight Radio",
    "serverURL": "https://stream.example.com",
    "streamTitle": "Late set"
  },
  "type": "STREAM_TITLE_UPDATED"
}`,
    },
  },
  {
    id: 'moderate',
    ask: 'Someone is posting spam in chat. Hide it.',
    calls: [
      {
        id: 'history',
        does: 'Read the chat',
        method: 'GET',
        path: '/api/integrations/chat',
        scope: 'HAS_ADMIN_ACCESS',
        shortened: true,
        answer: `[
  {
    "type": "CHAT",
    "id": "vK3xQ2mNg",
    "user": { "displayName": "win-big-now" },
    "body": "<p>cheap followers at spam.example</p>"
  }
]`,
      },
      {
        id: 'hide',
        does: 'Hide the message',
        method: 'POST',
        path: '/api/integrations/chat/messagevisibility',
        scope: 'HAS_ADMIN_ACCESS',
        body: '{"idArray":["vK3xQ2mNg"],"visible":false}',
        answer: changed,
        follows: true,
      },
    ],
    chat: ([, hidden]) => [
      { kind: 'message', author: 'Marlow', color: purple, text: 'is there more tonight?' },
      ...(hidden
        ? []
        : [
            {
              kind: 'message',
              author: 'win-big-now',
              color: 'var(--color-user-1)',
              text: 'cheap followers at spam.example',
            } as const,
          ]),
      {
        kind: 'message',
        author: 'ines k',
        color: 'var(--color-user-2)',
        text: 'one more hour please',
      },
    ],
  },
  {
    id: 'count',
    ask: 'Tell chat how many people are watching.',
    calls: [
      {
        id: 'status',
        does: 'Read the status',
        method: 'GET',
        path: '/api/integrations/status',
        scope: 'HAS_ADMIN_ACCESS',
        shortened: true,
        answer: status,
      },
      {
        id: 'send',
        does: 'Write in chat',
        method: 'POST',
        path: '/api/integrations/chat/send',
        scope: 'CAN_SEND_MESSAGES',
        body: '{"body":"48 people are watching right now."}',
        answer: sent,
        follows: true,
      },
    ],
    chat: ([, said]) => [
      { kind: 'message', author: 'Marlow', color: purple, text: 'how many of us are here?' },
      ...(said
        ? [
            {
              kind: 'message',
              author: 'Show helper',
              color: 'var(--color-user-4)',
              text: '48 people are watching right now.',
              bot: true,
            } as const,
          ]
        : []),
    ],
  },
];

export type Outcome = 'ok' | 'refused' | 'skipped';

// What the server would answer to each call with a token like this.
export const run = (calls: Call[], allowed: Scope[]): Outcome[] =>
  calls.reduce<Outcome[]>((before, call) => {
    if (call.follows && before.at(-1) !== 'ok') return [...before, 'skipped'];
    return [...before, allowed.includes(call.scope) ? 'ok' : 'refused'];
  }, []);

export const curl = ({ method, path, body }: Call) =>
  [
    `curl ${method === 'POST' ? '-X POST ' : ''}https://stream.example.com${path}`,
    `-H "Authorization: Bearer $DJL_STREAM_TOKEN"`,
    ...(body ? [`-H "Content-Type: application/json"`, `-d '${body}'`] : []),
  ].join(' \\\n  ');
