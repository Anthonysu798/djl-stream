import { FC, FormEvent, InputHTMLAttributes, useEffect, useState } from 'react';
import { format } from 'date-fns';
import { platformApi, PlatformApiError } from '../../../services/platform-api';
import { Localization } from '../../../types/localization';
import { useTranslation } from '../../../utils/useTranslation';
import { looksLikeEmail } from '../account/emailForm';
import { FormProblem } from '../account/FormProblem';
import { useProof } from '../account/proof';
import { TextWithLinks } from '../account/TextWithLinks';
import { useFormErrors } from '../account/useFormErrors';
import { useOperator } from '../info/useOperator';
import { ChannelLink } from '../links';
import { usePlatformInfo } from '../session';
import { Button } from '../Button/Button';
import { Field, TextInput } from '../Field/Field';
import { LIMITS } from './limits';
import { timeZones } from './timeZones';
import forms from '../account/forms/forms.module.scss';
import styles from './copyright.module.scss';

const { Account, Copyright, Errors, Info } = Localization.Platform;

const EMPTY = {
  name: '',
  address: '',
  email: '',
  work: '',
  workLink: '',
  right: '',
  channel: '',
  claim: '',
  date: '',
  time: '',
};

type Name = keyof typeof EMPTY;

const NAMES = Object.keys(EMPTY) as Name[];

export type NoticeFormProps = {
  onSent: (reference: string, email: string) => void;
};

// Asks for what section 41.25 of the Copyright Act of Canada wants in a notice.
export const NoticeForm: FC<NoticeFormProps> = ({ onSent }) => {
  const { t } = useTranslation();
  const { prepare, sendWithProof, isChecking } = useProof();
  const { form, errors, show, fail, clear } = useFormErrors(...NAMES, 'noDemand');
  const [typed, setTyped] = useState(EMPTY);
  const [zones, setZones] = useState<string[]>([]);
  const [timeZone, setTimeZone] = useState('');
  const [today, setToday] = useState('');
  const [noDemand, setNoDemand] = useState(false);
  // The name of a channel that the server does not know, and whether to go on.
  const [unknown, setUnknown] = useState('');
  const [channelGone, setChannelGone] = useState(false);
  const { contact, link } = useOperator();
  const site = usePlatformInfo()?.name || 'DJL Stream';
  // Whether there are too many notices, so that this one has to come by email.
  const [isFull, setIsFull] = useState(false);
  const [website, setWebsite] = useState('');
  const [isBusy, setIsBusy] = useState(false);

  // Where and when the visitor is, which nobody knows while the page is exported.
  useEffect(() => {
    const { own, all } = timeZones();
    setZones(all);
    setTimeZone(own);
    setToday(format(new Date(), 'yyyy-MM-dd'));
  }, []);

  const change = (name: Name, value: string) => {
    setTyped(current => ({ ...current, [name]: value }));
    // Both make one time.
    if (name === 'time') clear('date', 'time', 'form');
    else clear(name, 'form');
  };

  const problems = () => {
    const found: Parameters<typeof show>[0] = {};
    NAMES.forEach(name => {
      if (name !== 'workLink' && !typed[name].trim()) found[name] = t(Account.required);
    });
    if (!found.email && !looksLikeEmail(typed.email)) found.email = t(Errors.email_invalid);
    if (!noDemand) found.noDemand = t(Errors.notice_demand);
    return found;
  };

  const submit = async (event: FormEvent) => {
    event.preventDefault();
    if (isBusy) return;
    const found = problems();
    show(found);
    if (Object.keys(found).length > 0) return;

    setIsBusy(true);
    try {
      const { reference } = await sendWithProof(proof =>
        platformApi.sendCopyrightNotice({
          ...typed,
          timeZone,
          noDemand,
          website,
          channelGone: channelGone && typed.channel === unknown,
          proof,
        }),
      );
      onSent(reference, typed.email.trim());
    } catch (error) {
      const code = error instanceof PlatformApiError ? error.code : '';
      if (code === 'channel_unknown') setUnknown(typed.channel);
      setIsFull(code === 'too_many_notices');
      fail(error);
      setIsBusy(false);
      // The solution is used, whatever the answer was.
      prepare();
    }
  };

  const line = (
    name: Name,
    label: string,
    hint?: string,
    extra: InputHTMLAttributes<HTMLInputElement> = {},
  ) => (
    <Field label={label} hint={hint} error={errors[name]}>
      {control => (
        <TextInput
          {...control}
          name={name}
          maxLength={LIMITS[name as keyof typeof LIMITS]}
          required={name !== 'workLink'}
          value={typed[name]}
          onChange={event => change(name, event.target.value)}
          {...extra}
        />
      )}
    </Field>
  );

  const area = (
    name: 'address' | 'work' | 'right' | 'claim',
    label: string,
    hint: string,
    rows: number,
  ) => (
    <Field label={label} hint={hint} error={errors[name]}>
      {control => (
        <textarea
          {...control}
          name={name}
          className={styles.area}
          rows={rows}
          maxLength={LIMITS[name]}
          autoComplete={name === 'address' ? 'street-address' : 'off'}
          required
          value={typed[name]}
          onChange={event => change(name, event.target.value)}
        />
      )}
    </Field>
  );

  const address = { autoCapitalize: 'none', spellCheck: false };

  return (
    <form
      ref={form}
      method="dialog"
      className={styles.form}
      onSubmit={submit}
      onInput={prepare}
      noValidate
    >
      <fieldset>
        <legend>{t(Copyright.you)}</legend>
        {line('name', t(Copyright.name), undefined, { autoComplete: 'name' })}
        {area('address', t(Copyright.address), '', 3)}
        {line('email', t(Account.email), undefined, {
          ...address,
          type: 'email',
          inputMode: 'email',
          autoComplete: 'email',
        })}
      </fieldset>
      <fieldset>
        <legend>{t(Copyright.theWork)}</legend>
        {area('work', t(Copyright.work), t(Copyright.workHint), 2)}
        {line('workLink', t(Copyright.workLink), undefined, {
          ...address,
          type: 'url',
          inputMode: 'url',
          autoComplete: 'off',
        })}
        {area('right', t(Copyright.right), t(Copyright.rightHint), 2)}
      </fieldset>
      <fieldset>
        <legend>{t(Copyright.theUse)}</legend>
        <div>
          {line('channel', t(Copyright.channel), undefined, {
            ...address,
            type: 'text',
            dir: 'ltr',
            autoComplete: 'off',
          })}
          {unknown && typed.channel === unknown && (
            <label className={forms.check}>
              <input
                type="checkbox"
                name="channelGone"
                checked={channelGone}
                onChange={event => {
                  setChannelGone(event.target.checked);
                  clear('channel', 'form');
                }}
              />
              <span>{t(Copyright.channelGone)}</span>
            </label>
          )}
        </div>
        {area('claim', t(Copyright.claim), '', 4)}
        <div className={styles.when}>
          {line('date', t(Copyright.date), undefined, { type: 'date', max: today || undefined })}
          {line('time', t(Copyright.time), undefined, { type: 'time' })}
          <Field label={t(Copyright.timeZone)} className={styles.zone}>
            {control => (
              <select
                {...control}
                name="timeZone"
                className={styles.select}
                value={timeZone}
                onChange={event => {
                  setTimeZone(event.target.value);
                  clear('date', 'form');
                }}
              >
                {zones.map(zone => (
                  <option key={zone} value={zone}>
                    {zone.replaceAll('_', ' ')}
                  </option>
                ))}
              </select>
            )}
          </Field>
        </div>
      </fieldset>
      {/* Programs fill in every field they find. People never meet this one. */}
      <div className={forms.trap} aria-hidden="true">
        <label htmlFor="website">Website</label>
        <input
          id="website"
          name="website"
          type="text"
          tabIndex={-1}
          autoComplete="off"
          data-1p-ignore
          data-bwignore
          data-form-type="other"
          data-lpignore="true"
          value={website}
          onChange={event => setWebsite(event.target.value)}
        />
      </div>
      <div>
        <label className={forms.check}>
          <input
            type="checkbox"
            name="noDemand"
            checked={noDemand}
            aria-invalid={errors.noDemand ? true : undefined}
            aria-describedby={errors.noDemand ? 'demand-problem' : undefined}
            onChange={event => {
              setNoDemand(event.target.checked);
              clear('noDemand');
            }}
          />
          <span>{t(Copyright.noDemand)}</span>
        </label>
        {errors.noDemand && (
          <p id="demand-problem" role="alert" className={forms.checkProblem}>
            {errors.noDemand}
          </p>
        )}
      </div>
      <p className={styles.kept}>
        <TextWithLinks text={t(Copyright.kept)} links={{ privacy: '/legal/privacy#notices' }} />
      </p>
      {/* Next to the button: the top of this form is a long way up. */}
      <FormProblem>
        {errors.form && isFull ? (
          <>
            {errors.form}{' '}
            {link ? (
              <a href={link}>{t(Info.writeOperator, { contact })}</a>
            ) : (
              <>
                {t(Info.stillStuckText, { name: site })}{' '}
                <ChannelLink handle="main">{t(Info.openSiteChannel)}</ChannelLink>
              </>
            )}
          </>
        ) : (
          errors.form
        )}
      </FormProblem>
      <Button type="submit" variant="primary" size="large" busy={isBusy} className={styles.send}>
        {t(Copyright.send)}
      </Button>
      <p role="status" className={forms.status}>
        {isChecking && t(Account.checkingPerson)}
      </p>
    </form>
  );
};
