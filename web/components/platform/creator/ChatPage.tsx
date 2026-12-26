import { FC, useEffect, useId } from 'react';
import { Input, Select, Switch } from 'antd';
import { ChatRules } from '../../../interfaces/platform';
import { Localization } from '../../../types/localization';
import { useDraft } from '../../../utils/useDraft';
import { useTranslation } from '../../../utils/useTranslation';
import { PageHeader, Panel } from '../../admin/ui/AdminPage';
import { ChoiceCards } from '../../admin/ui/ChoiceCards';
import { Field } from '../../admin/ui/Field';
import { useToastStack } from '../../arc/toast-stack/toast-stack';
import { Loader } from '../../ui/Loader/Loader';
import { Button } from '../Button/Button';
import { LoadFailed } from '../discover/Notice/Notice';
import { errorKey } from '../errors';
import { useSession } from '../session';
import { useNumbers } from '../useNumbers';
import { useChatSettings } from './useChatSettings';
import { useFormats } from './useFormats';
import { WordInput } from './WordInput';
import styles from './ChatPage.module.scss';

const { Account, Creator } = Localization.Platform;

// The limits of the server, see services/channels/details.go.
const MAX_WORDS = 500;
const MAX_WORD_LENGTH = 50;
const MAX_RULES = 500;

const TOAST = 'chat-settings';

const HOUR = 60;
const DAY = 24 * HOUR;
const SLOW_MODES = [0, 3, 5, 10, 30, 60, 120, 300, 600];
const FOLLOWERS_ONLY = [-1, 0, 10, DAY, 7 * DAY];
const ACCOUNT_AGES = [0, 10, HOUR, DAY, 7 * DAY, 30 * DAY];
const LEVELS = [0, 2, 3, 5, 10, 20, 30, 50];

// A value that was set some other way is offered, too.
const withCurrent = (values: number[], current: number) =>
  values.includes(current) ? values : [...values, current].sort((a, b) => a - b);

type NumberChoiceProps = {
  label: string;
  hint: string;
  values: number[];
  value: number;
  nameOf: (value: number) => string;
  onChange: (value: number) => void;
};

const NumberChoice: FC<NumberChoiceProps> = ({ label, hint, values, value, nameOf, onChange }) => {
  const id = useId();
  return (
    <Field label={label} tip={hint} htmlFor={id}>
      <Select
        id={id}
        size="large"
        className={styles.select}
        value={value}
        onChange={onChange}
        options={withCurrent(values, value).map(number => ({
          value: number,
          label: nameOf(number),
        }))}
      />
    </Field>
  );
};

// Text is saved with a button: half a sentence would go live otherwise.
const RulesText: FC<{ saved: string; onSave: (rules: string) => void }> = ({ saved, onSave }) => {
  const { t } = useTranslation();
  const numbers = useNumbers();
  const id = useId();
  const [draft, setDraft] = useDraft(saved);
  const isChanged = draft !== saved;

  return (
    <Field label={t(Creator.rules)} tip={t(Creator.rulesHint)} htmlFor={id}>
      <Input.TextArea
        id={id}
        // They need not be in the language of the page.
        dir="auto"
        value={draft}
        maxLength={MAX_RULES}
        autoSize={{ minRows: 4, maxRows: 12 }}
        className={styles.rules}
        onChange={event => setDraft(event.target.value)}
      />
      <div className={styles.rulesFoot}>
        <span>
          {t(Creator.charactersUsed, {
            count: numbers.exact(Array.from(draft).length),
            max: numbers.exact(MAX_RULES),
          })}
        </span>
        {isChanged && (
          <>
            <Button size="small" variant="quiet" onClick={() => setDraft(saved)}>
              {t(Localization.Common.cancel)}
            </Button>
            <Button size="small" variant="primary" onClick={() => onSave(draft)}>
              {t(Account.save)}
            </Button>
          </>
        )}
      </div>
    </Field>
  );
};

// Who can write what in the own chat.
export const ChatPage: FC = () => {
  const { t } = useTranslation();
  const { toast } = useToastStack();
  const numbers = useNumbers();
  const formats = useFormats();
  const { username } = useSession().account;
  const { settings, loadError, load, saveState, error, changeRules, changeWords } =
    useChatSettings(username);
  const linksId = useId();
  const wordsId = useId();

  // One message that is used again, wherever on the page the change was made.
  useEffect(() => {
    if (saveState === 'saved') {
      toast({ id: TOAST, type: 'success', title: t(Account.saved), duration: 2000 });
    }
    if (saveState === 'failed') {
      toast({ id: TOAST, type: 'error', title: t(errorKey(error)) });
    }
  }, [saveState]);

  const header = <PageHeader title={t(Creator.chat)} description={t(Creator.chatHint)} />;

  if (loadError) {
    return (
      <>
        {header}
        <LoadFailed error={loadError} retry={load} />
      </>
    );
  }
  if (!settings) {
    return (
      <>
        {header}
        <div className={styles.loading}>
          <Loader />
        </div>
      </>
    );
  }

  const { rules, blockedWords } = settings;
  const off = t(Creator.off);

  return (
    <div className={styles.page}>
      {header}
      <Panel title={t(Creator.protection)}>
        <ChoiceCards<ChatRules['protection']>
          label={t(Creator.protection)}
          value={rules.protection}
          onChange={protection => changeRules({ protection })}
          choices={[
            { value: 'off', label: off, description: t(Creator.offHint) },
            { value: 'low', label: t(Creator.low), description: t(Creator.lowHint) },
            { value: 'medium', label: t(Creator.medium), description: t(Creator.mediumHint) },
            { value: 'high', label: t(Creator.high), description: t(Creator.highHint) },
          ]}
        />
      </Panel>
      <Panel title={t(Creator.whoCanChat)}>
        <NumberChoice
          label={t(Creator.followersOnly)}
          hint={t(Creator.followersOnlyHint)}
          values={FOLLOWERS_ONLY}
          value={rules.followersOnlyMinutes}
          nameOf={minutes => {
            if (minutes < 0) return off;
            return minutes === 0 ? t(Creator.anyFollower) : formats.span(minutes);
          }}
          onChange={followersOnlyMinutes => changeRules({ followersOnlyMinutes })}
        />
        <NumberChoice
          label={t(Creator.accountAge)}
          hint={t(Creator.accountAgeHint)}
          values={ACCOUNT_AGES}
          value={rules.minAccountAgeMinutes}
          nameOf={minutes => (minutes === 0 ? off : formats.span(minutes))}
          onChange={minAccountAgeMinutes => changeRules({ minAccountAgeMinutes })}
        />
        <NumberChoice
          label={t(Creator.minLevel)}
          hint={t(Creator.minLevelHint)}
          values={LEVELS}
          value={rules.minLevel}
          nameOf={level =>
            level === 0
              ? off
              : t(Localization.Platform.Shell.level, { level: numbers.exact(level) })
          }
          onChange={minLevel => changeRules({ minLevel })}
        />
      </Panel>
      <Panel title={t(Creator.messages)}>
        <NumberChoice
          label={t(Creator.slowMode)}
          hint={t(Creator.slowModeHint)}
          values={SLOW_MODES}
          value={rules.slowModeSeconds}
          nameOf={seconds => (seconds === 0 ? off : formats.secondsLong(seconds))}
          onChange={slowModeSeconds => changeRules({ slowModeSeconds })}
        />
        <Field label={t(Creator.links)} tip={t(Creator.linksHint)} labelId={linksId} compact>
          <Switch
            checked={rules.allowLinks}
            aria-labelledby={linksId}
            onChange={allowLinks => changeRules({ allowLinks })}
          />
        </Field>
        <Field label={t(Creator.blockedWords)} tip={t(Creator.blockedWordsHint)} htmlFor={wordsId}>
          <WordInput
            id={wordsId}
            words={blockedWords}
            maxWords={MAX_WORDS}
            maxLength={MAX_WORD_LENGTH}
            onChange={changeWords}
          />
        </Field>
        <RulesText saved={rules.rules} onSave={text => changeRules({ rules: text })} />
      </Panel>
    </div>
  );
};
