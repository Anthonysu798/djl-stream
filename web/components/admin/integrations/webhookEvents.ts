import { Localization } from '../../../types/localization';

const { Webhooks: W } = Localization.Admin;

export type WebhookEventGroup = {
  key: string;
  name: string;
  events: { value: string; name: string; description: string }[];
};

// Everything a webhook can be told about.
export const webhookEvents: WebhookEventGroup[] = [
  {
    key: 'stream',
    name: W.groupStream,
    events: [
      { value: 'STREAM_STARTED', name: W.streamStarted, description: W.streamStartedHint },
      { value: 'STREAM_STOPPED', name: W.streamStopped, description: W.streamStoppedHint },
      { value: 'STREAM_TITLE_UPDATED', name: W.titleUpdated, description: W.titleUpdatedHint },
    ],
  },
  {
    key: 'chat',
    name: W.groupChat,
    events: [
      { value: 'CHAT', name: W.chat, description: W.chatHint },
      { value: 'VISIBILITY-UPDATE', name: W.visibility, description: W.visibilityHint },
    ],
  },
  {
    key: 'people',
    name: W.groupPeople,
    events: [
      { value: 'USER_JOINED', name: W.joined, description: W.joinedHint },
      { value: 'USER_PARTED', name: W.left, description: W.leftHint },
      { value: 'NAME_CHANGE', name: W.renamed, description: W.renamedHint },
      { value: 'FEDIVERSE_ENGAGEMENT_FOLLOW', name: W.follower, description: W.followerHint },
    ],
  },
];
