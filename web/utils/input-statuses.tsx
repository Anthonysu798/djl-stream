import type { ReactNode } from 'react';
import { Alert02Icon, AlertCircleIcon, Loading03Icon } from '@hugeicons/core-free-icons';
import { Icon } from '../components/ui/Icon/Icon';
import { Localization } from '../types/localization';

export const STATUS_ERROR = 'error';
export const STATUS_PROCESSING = 'proessing';
export const STATUS_SUCCESS = 'success';
export const STATUS_WARNING = 'warning';

const STATUS_INVALID = 'invalid';

export type InputStatusTypes = 'error' | 'invalid' | 'proessing' | 'success' | 'warning';

export interface StatusState {
  type: InputStatusTypes;
  icon: ReactNode;
  // Text to show as is, or a localization key.
  message: string;
}
interface InputStates {
  [key: string]: StatusState;
}

const INPUT_STATES: InputStates = {
  // FormStatusIndicator draws the check for this one.
  [STATUS_SUCCESS]: {
    type: STATUS_SUCCESS,
    icon: null,
    message: Localization.Admin.StatusMessages.saved,
  },
  [STATUS_ERROR]: {
    type: STATUS_ERROR,
    icon: <Icon icon={AlertCircleIcon} size={16} />,
    message: Localization.Admin.StatusMessages.failed,
  },
  [STATUS_INVALID]: {
    type: STATUS_INVALID,
    icon: <Icon icon={AlertCircleIcon} size={16} />,
    message: Localization.Admin.StatusMessages.failed,
  },
  [STATUS_PROCESSING]: {
    type: STATUS_PROCESSING,
    icon: <Icon icon={Loading03Icon} size={16} />,
    message: Localization.Admin.StatusMessages.saving,
  },
  [STATUS_WARNING]: {
    type: STATUS_WARNING,
    icon: <Icon icon={Alert02Icon} size={16} />,
    message: '',
  },
};

// Don't like any of the default messages in INPUT_STATES? Create a state with custom message by providing an icon style with your message.
export function createInputStatus(type: InputStatusTypes, message?: string): StatusState {
  if (!type || !INPUT_STATES[type]) {
    return null;
  }
  if (!message) {
    return INPUT_STATES[type];
  }
  return {
    type,
    icon: INPUT_STATES[type].icon,
    message,
  };
}
