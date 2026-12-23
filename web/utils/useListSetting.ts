import { useContext, useEffect, useRef, useState } from 'react';
import { useTranslation } from './useTranslation';
import { Localization } from '../types/localization';
import { postConfigUpdateToAPI } from './config-constants';
import {
  STATUS_ERROR,
  STATUS_PROCESSING,
  STATUS_SUCCESS,
  STATUS_WARNING,
  StatusState,
} from './input-statuses';
import { ServerStatusContext } from './server-status-context';
import { useSubmitStatus } from './useSubmitStatus';

type ListSettingOptions = {
  apiPath: string;
  fieldName: string;
  path?: string;
  values: string[];
};

type ListSetting = {
  submitStatus: StatusState;
  values: string[];
  handleCreateString: (value: string) => void;
  handleDeleteIndex: (index: number) => void;
};

// A list of words that saves itself. The API takes the whole list each time.
export const useListSetting = ({
  apiPath,
  fieldName,
  path = '',
  values,
}: ListSettingOptions): ListSetting => {
  const { t } = useTranslation();
  const { setFieldInConfigState } = useContext(ServerStatusContext) || {};
  const [submitStatus, setStatus] = useSubmitStatus();

  // What the list shows, ahead of the server, so a second edit made while the
  // first is still saving builds on it instead of undoing it.
  const [current, setCurrent] = useState(values ?? []);
  const latest = useRef(current);
  const queue = useRef(Promise.resolve());
  const show = (list: string[]) => {
    latest.current = list;
    setCurrent(list);
  };

  const saved = JSON.stringify(values ?? []);
  const lastSaved = useRef(saved);
  useEffect(() => {
    lastSaved.current = saved;
    show(JSON.parse(saved));
  }, [saved]);

  const save = (value: string[]) => {
    show(value);
    setStatus(STATUS_PROCESSING);
    queue.current = queue.current.then(() =>
      // A later edit already carries this one.
      latest.current !== value
        ? undefined
        : postConfigUpdateToAPI({
            apiPath,
            data: { value },
            onSuccess: () => {
              lastSaved.current = JSON.stringify(value);
              if (latest.current !== value) return;
              setFieldInConfigState({ fieldName, value, path });
              setStatus(STATUS_SUCCESS);
            },
            onError: (message: string) => {
              if (latest.current === value) {
                // May include an earlier edit that nothing else has shown yet.
                const accepted = JSON.parse(lastSaved.current);
                show(accepted);
                setFieldInConfigState({ fieldName, value: accepted, path });
              }
              setStatus(STATUS_ERROR, message);
            },
          }),
    );
  };

  return {
    submitStatus,
    values: current,
    handleCreateString: value => {
      if (!value) return;
      if (latest.current.some(other => other.toLowerCase() === value.toLowerCase())) {
        setStatus(STATUS_WARNING, t(Localization.Admin.ListSetting.duplicate, { value }));
        return;
      }
      save([...latest.current, value]);
    },
    handleDeleteIndex: index => save(latest.current.filter((_, other) => other !== index)),
  };
};
