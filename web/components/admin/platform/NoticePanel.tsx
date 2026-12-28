import { FC, useCallback, useEffect, useId, useState } from 'react';
import { Button, Input } from 'antd';
import { format } from 'date-fns';
import { SiteNoticeSettings } from '../../../interfaces/platform';
import { PlatformApiError, platformApi } from '../../../services/platform-api';
import { Localization } from '../../../types/localization';
import { useUnsavedChanges } from '../../../utils/unsavedChanges';
import { useTranslation } from '../../../utils/useTranslation';
import { useToastStack } from '../../arc/toast-stack/toast-stack';
import { LoadFailed } from '../data/LoadFailed';
import { Panel } from '../ui/AdminPage';
import { Field, FieldFooter } from '../ui/Field';
import { noticeSignedOut, useProblemText } from './usePlatformRequest';
import styles from './platform.module.scss';

const { Announcements, Form, Shell } = Localization.Admin;

// The limits of the server, see webserver/handlers/platform/announcements.go.
const MAX_TEXT = 300;

// The notice with the day instead of the moment it ends, which is midnight where
// the operator is.
type Draft = { text: string; linkUrl: string; day: string };

const toDraft = ({ text, linkUrl, until }: SiteNoticeSettings): Draft => ({
  text,
  linkUrl,
  day: until ? format(new Date(new Date(until).getTime() - 1), 'yyyy-MM-dd') : '',
});

const toSettings = ({ text, linkUrl, day }: Draft): SiteNoticeSettings => {
  if (!day) return { text, linkUrl };
  const [year, month, date] = day.split('-').map(Number);
  return { text, linkUrl, until: new Date(year, month - 1, date + 1).toISOString() };
};

// What everybody reads on top of every page.
export const NoticePanel: FC = () => {
  const { t } = useTranslation();
  const { toast } = useToastStack();
  const textOf = useProblemText();
  const id = useId();
  // Null until the server has answered.
  const [saved, setSaved] = useState<Draft | null>(null);
  const [draft, setDraft] = useState<Draft | null>(null);
  const [failed, setFailed] = useState(false);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<{ text: string; field?: string } | null>(null);

  const show = (settings: SiteNoticeSettings) => {
    setSaved(toDraft(settings));
    setDraft(toDraft(settings));
  };

  const load = useCallback(async () => {
    setFailed(false);
    try {
      show(await platformApi.getSiteNotice());
    } catch (problem) {
      noticeSignedOut(problem);
      setFailed(true);
    }
  }, []);

  useEffect(() => {
    load();
  }, [load]);

  const isDirty = JSON.stringify(draft) !== JSON.stringify(saved);
  useUnsavedChanges(isDirty);

  const change = (part: Partial<Draft>) => {
    setDraft({ ...draft, ...part });
    setError(null);
  };
  const statusOf = (field: string) => (error?.field === field ? ('error' as const) : undefined);

  const save = async () => {
    setBusy(true);
    setError(null);
    try {
      show(await platformApi.updateSiteNotice(toSettings(draft)));
      toast({ type: 'success', title: t(Shell.saved) });
    } catch (problem) {
      if (!noticeSignedOut(problem)) {
        setError({
          text: textOf(problem),
          field: problem instanceof PlatformApiError ? problem.field : undefined,
        });
      }
    }
    setBusy(false);
  };

  return (
    <Panel title={t(Announcements.notice)} description={t(Announcements.noticeHint)}>
      {failed && <LoadFailed onRetry={load} />}
      {draft && (
        <>
          <Field label={t(Announcements.noticeText)} htmlFor={`${id}-text`}>
            <Input
              id={`${id}-text`}
              value={draft.text}
              maxLength={MAX_TEXT}
              autoComplete="off"
              status={statusOf('text')}
              onChange={event => change({ text: event.target.value })}
            />
          </Field>
          <Field
            label={t(Announcements.noticeLink)}
            tip={t(Announcements.noticeLinkHint)}
            htmlFor={`${id}-link`}
          >
            <Input
              id={`${id}-link`}
              value={draft.linkUrl}
              maxLength={MAX_TEXT}
              autoComplete="off"
              spellCheck={false}
              status={statusOf('linkUrl')}
              onChange={event => change({ linkUrl: event.target.value.trim() })}
            />
          </Field>
          <Field
            label={t(Announcements.noticeUntil)}
            tip={t(Announcements.noticeUntilHint)}
            htmlFor={`${id}-until`}
          >
            <Input
              id={`${id}-until`}
              className={styles.day}
              type="date"
              value={draft.day}
              min={format(new Date(), 'yyyy-MM-dd')}
              status={statusOf('until')}
              onChange={event => change({ day: event.target.value })}
            />
          </Field>
          <FieldFooter open={isDirty}>
            {error && (
              <p className={styles.failure} role="alert">
                {error.text}
              </p>
            )}
            <Button
              type="text"
              onClick={() => {
                setDraft(saved);
                setError(null);
              }}
            >
              {t(Form.reset)}
            </Button>
            <Button type="primary" loading={busy} onClick={save}>
              {t(Form.save)}
            </Button>
          </FieldFooter>
        </>
      )}
    </Panel>
  );
};
