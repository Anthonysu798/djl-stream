import { useCallback, useEffect, useRef, useState } from 'react';
import { RESET_TIMEOUT } from './config-constants';
import {
  createInputStatus,
  InputStatusTypes,
  StatusState,
  STATUS_PROCESSING,
} from './input-statuses';

// The status of a save. Progress stays until it is replaced; results clear
// themselves after a moment.
export const useSubmitStatus = (): [
  StatusState,
  (type: InputStatusTypes | null, message?: string) => void,
] => {
  const [status, setStatus] = useState<StatusState>(null);
  const timer = useRef<ReturnType<typeof setTimeout>>(undefined);

  useEffect(() => () => clearTimeout(timer.current), []);

  const update = useCallback((type: InputStatusTypes | null, message?: string) => {
    clearTimeout(timer.current);
    setStatus(type ? createInputStatus(type, message) : null);
    if (type && type !== STATUS_PROCESSING) {
      timer.current = setTimeout(() => setStatus(null), RESET_TIMEOUT);
    }
  }, []);

  return [status, update];
};
