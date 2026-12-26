import {
  FormEvent,
  forwardRef,
  KeyboardEvent,
  useContext,
  useEffect,
  useImperativeHandle,
  useRef,
  useState,
} from 'react';
import cn from 'classnames';
import { Cancel01Icon, PencilEdit02Icon } from '@hugeicons/core-free-icons';
import { useTranslation } from '../../../utils/i18n';
import { Localization } from '../../../types/localization';
import {
  postConfigUpdateToAPI,
  TEXTFIELD_PROPS_STREAM_TITLE,
} from '../../../utils/config-constants';
import { ServerStatusContext } from '../../../utils/server-status-context';
import { useDraft } from '../../../utils/useDraft';
import { useToastStack } from '../../arc/toast-stack/toast-stack';
import { Icon } from '../../ui/Icon/Icon';
import styles from './StreamTitle.module.scss';

export type StreamTitleHandle = { focus: () => void };

const { apiPath, configPath, maxLength } = TEXTFIELD_PROPS_STREAM_TITLE;
const SAVED_FOR = 1800;

type SaveState = 'idle' | 'saving' | 'saved' | 'error';

export const StreamTitle = forwardRef<StreamTitleHandle, { className?: string }>(
  ({ className }, ref) => {
    const { t } = useTranslation();
    const { toast } = useToastStack();
    const { serverConfig, setFieldInConfigState } = useContext(ServerStatusContext);
    const stored = serverConfig.instanceDetails.streamTitle ?? '';
    const [value, setValue] = useDraft<string>(stored);
    const [state, setState] = useState<SaveState>('idle');
    const input = useRef<HTMLInputElement>(null);
    const dirty = value !== stored;

    useImperativeHandle(ref, () => ({
      focus: () => {
        input.current?.focus();
        input.current?.select();
      },
    }));

    useEffect(() => {
      if (state !== 'saved') return undefined;
      const timer = setTimeout(() => setState('idle'), SAVED_FOR);
      return () => clearTimeout(timer);
    }, [state]);

    const save = async (event: FormEvent) => {
      event.preventDefault();
      if (state === 'saving') return;
      if (!dirty) {
        input.current?.blur();
        return;
      }
      setState('saving');
      await postConfigUpdateToAPI({
        apiPath,
        data: { value },
        onSuccess: () => {
          setFieldInConfigState({ fieldName: 'streamTitle', value, path: configPath });
          setState('saved');
          // Still being typed in: leave it alone.
          if (input.current?.value === value) input.current.blur();
        },
        onError: (message: string) => {
          setState('error');
          toast({
            type: 'error',
            title: t(Localization.Admin.Shell.titleFailed),
            description: message,
          });
          input.current?.focus();
        },
      });
    };

    const revert = () => {
      setValue(stored);
      setState('idle');
    };

    const onKeyDown = (event: KeyboardEvent) => {
      if (event.key !== 'Escape') return;
      revert();
      input.current?.blur();
    };

    const showActions = dirty || state === 'saving';

    return (
      <form className={cn(styles.title, className)} onSubmit={save} data-state={state}>
        <span className={styles.field} data-dirty={showActions || undefined}>
          <input
            ref={input}
            name="streamTitle"
            className={styles.input}
            value={value}
            maxLength={maxLength}
            placeholder={t(Localization.Admin.Shell.streamTitlePlaceholder)}
            aria-label={t(Localization.Admin.Shell.streamTitle)}
            autoComplete="off"
            enterKeyHint="done"
            onChange={event => {
              setValue(event.target.value);
              if (state !== 'saving') setState('idle');
            }}
            onKeyDown={onKeyDown}
          />
          <span className={styles.hint} aria-hidden="true" data-hidden={showActions || undefined}>
            {state === 'saved' ? (
              <svg className={styles.check} viewBox="0 0 24 24" width="16" height="16">
                <path d="M5.5 12.5l4 4 9-9" pathLength="1" />
              </svg>
            ) : (
              <Icon icon={PencilEdit02Icon} size={15} />
            )}
          </span>
        </span>
        {dirty && maxLength - value.length <= 20 && (
          <span className={styles.left} role="status">
            {t(Localization.Admin.Shell.charactersLeft, { count: maxLength - value.length })}
          </span>
        )}
        {showActions && (
          <span className={styles.actions}>
            <button type="submit" className={styles.save} disabled={state === 'saving'}>
              {t(
                state === 'saving'
                  ? Localization.Admin.Shell.saving
                  : Localization.Admin.Shell.save,
              )}
            </button>
            <button
              type="button"
              className={styles.revert}
              aria-label={t(Localization.Admin.Shell.revert)}
              title={t(Localization.Admin.Shell.revert)}
              disabled={state === 'saving'}
              onClick={revert}
            >
              <Icon icon={Cancel01Icon} size={16} />
            </button>
          </span>
        )}
        <span className={styles.srOnly} role="status">
          {state === 'saved' ? t(Localization.Admin.Shell.titleSaved) : ''}
        </span>
      </form>
    );
  },
);
StreamTitle.displayName = 'StreamTitle';
