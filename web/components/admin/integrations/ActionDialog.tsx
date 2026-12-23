import { FC, useEffect, useState } from 'react';
import { Button, Checkbox, Input, Modal } from 'antd';
import { useTranslation } from '../../../utils/useTranslation';
import { ExternalAction } from '../../../interfaces/external-action';
import { Localization } from '../../../types/localization';
import { DEFAULT_TEXTFIELD_URL_PATTERN, isValidUrl } from '../../../utils/validators';
import { ActionButton } from '../../action-buttons/ActionButton/ActionButton';
import SegmentedControl from '../../arc/segmented-control/segmented-control';
import { DialogField } from '../data/DialogField';
import { CodeEditor } from '../ui/CodeEditor';
import styles from './integrations.module.scss';

export type ActionDialogProps = {
  open: boolean;
  // The action to edit. Leave it out to create one.
  action?: ExternalAction | null;
  onClose: () => void;
  // Resolves to an error message when saving failed.
  onSave: (action: ExternalAction) => Promise<string | undefined>;
};

type ActionType = 'url' | 'html';

const EMPTY: Required<ExternalAction> = {
  url: '',
  html: '',
  title: '',
  description: '',
  icon: '',
  color: '',
  openExternally: false,
};

const { Actions: A, Data } = Localization.Admin;

const hostOf = (url: string) => (isValidUrl(url) ? new URL(url).hostname : '');

// Builds a button for the public page, with the button itself in view.
export const ActionDialog: FC<ActionDialogProps> = ({ open, action, onClose, onSave }) => {
  const { t } = useTranslation();
  const [type, setType] = useState<ActionType>('url');
  const [draft, setDraft] = useState(EMPTY);
  const [touched, setTouched] = useState<string[]>([]);
  const [tried, setTried] = useState(false);
  const [busy, setBusy] = useState(false);
  const [failure, setFailure] = useState('');

  useEffect(() => {
    if (!open) return;
    setType(action?.html ? 'html' : 'url');
    setDraft({
      url: action?.url || '',
      html: action?.html || '',
      title: action?.title || '',
      description: action?.description || '',
      icon: action?.icon || '',
      color: action?.color || '',
      openExternally: action?.openExternally || false,
    });
    setTouched([]);
    setTried(false);
    setFailure('');
  }, [open]);

  const set = (patch: Partial<ExternalAction>) => setDraft(current => ({ ...current, ...patch }));
  const touch = (field: string) => setTouched(current => [...current, field]);

  const isHtml = type === 'html';
  const wrong = {
    title: draft.title.trim() === '' && t(A.titleMissing),
    url: !isHtml && !isValidUrl(draft.url, ['https:']) && t(A.urlInvalid),
    html: isHtml && draft.html.trim() === '' && t(A.htmlMissing),
  };
  const errorFor = (field: keyof typeof wrong) =>
    (tried || (touched.includes(field) && draft[field] !== '')) && wrong[field]
      ? wrong[field]
      : undefined;

  const save = async () => {
    if (busy) return;
    setTried(true);
    const firstWrong = (['title', 'url', 'html'] as const).find(field => wrong[field]);
    if (firstWrong) {
      document.getElementById(`action-${firstWrong}`)?.focus();
      return;
    }
    setBusy(true);
    setFailure('');
    // Only one of the two is ever stored.
    const error = await onSave({
      ...draft,
      title: draft.title.trim(),
      url: isHtml ? '' : draft.url,
      html: isHtml ? draft.html : '',
    });
    setBusy(false);
    if (error) setFailure(error);
    else onClose();
  };

  const outcome = () => {
    if (isHtml) return t(A.opensHtml);
    const host = hostOf(draft.url);
    if (!host) return t(A.previewHint);
    return t(draft.openExternally ? A.opensTab : A.opensOverlay, { host });
  };

  return (
    <Modal
      destroyOnHidden
      width={880}
      centered
      classNames={{ body: styles.scroll }}
      open={open}
      onCancel={onClose}
      title={t(action ? A.editAction : A.newAction)}
      footer={
        <>
          <Button onClick={onClose}>{t(Data.cancel)}</Button>
          <Button type="primary" loading={busy} onClick={save}>
            {t(action ? Data.save : A.create)}
          </Button>
        </>
      }
    >
      <form
        noValidate
        className={styles.split}
        onSubmit={event => {
          event.preventDefault();
          save();
        }}
      >
        <div>
          <DialogField id="action-title" label={t(A.buttonText)} error={errorFor('title')}>
            <Input
              autoFocus
              id="action-title"
              value={draft.title}
              status={errorFor('title') ? 'error' : undefined}
              aria-describedby="action-title-error"
              placeholder={t(A.buttonTextPlaceholder)}
              onChange={event => set({ title: event.target.value })}
            />
          </DialogField>

          <div className={styles.type}>
            <SegmentedControl
              label={t(A.whatOpens)}
              value={type}
              onValueChange={value => setType(value as ActionType)}
              options={[
                { value: 'url', label: t(A.typeLink) },
                { value: 'html', label: t(A.typeHtml) },
              ]}
            />
          </div>

          {isHtml ? (
            <DialogField
              id="action-html"
              label={t(A.html)}
              hint={t(A.htmlHint)}
              error={errorFor('html')}
            >
              <CodeEditor
                language="html"
                height="200px"
                value={draft.html}
                aria-label={t(A.html)}
                placeholder={t(A.htmlEmbedPlaceholder)}
                onChange={html => set({ html })}
              />
            </DialogField>
          ) : (
            <>
              <DialogField
                id="action-url"
                label={t(A.address)}
                hint={t(A.addressHint)}
                error={errorFor('url')}
              >
                <Input
                  id="action-url"
                  type="url"
                  inputMode="url"
                  pattern={DEFAULT_TEXTFIELD_URL_PATTERN}
                  value={draft.url}
                  status={errorFor('url') ? 'error' : undefined}
                  aria-describedby="action-url-error"
                  placeholder="https://example.com/support"
                  onBlur={() => touch('url')}
                  onChange={event => set({ url: event.target.value.trim() })}
                />
              </DialogField>
              <Checkbox
                className={styles.check}
                checked={draft.openExternally}
                onChange={event => set({ openExternally: event.target.checked })}
              >
                {t(A.newTab)}
              </Checkbox>
            </>
          )}

          <DialogField
            id="action-description"
            label={t(A.details)}
            optional={t(Data.optional)}
            hint={t(A.detailsHint)}
          >
            <Input
              id="action-description"
              value={draft.description}
              onChange={event => set({ description: event.target.value })}
            />
          </DialogField>
          <DialogField
            id="action-icon"
            label={t(A.icon)}
            optional={t(Data.optional)}
            hint={t(A.iconHint)}
          >
            <Input
              id="action-icon"
              type="url"
              inputMode="url"
              value={draft.icon}
              placeholder="https://example.com/icon.png"
              onChange={event => set({ icon: event.target.value })}
            />
          </DialogField>
          <DialogField id="action-color" label={t(A.color)} optional={t(Data.optional)}>
            <span className={styles.color}>
              <input
                id="action-color"
                type="color"
                className={styles.swatch}
                data-empty={!draft.color || undefined}
                value={draft.color || '#808080'}
                onChange={event => set({ color: event.target.value })}
              />
              {draft.color ? <code>{draft.color}</code> : <span>{t(A.colorDefault)}</span>}
              {draft.color && (
                <Button type="text" size="small" onClick={() => set({ color: '' })}>
                  {t(A.colorClear)}
                </Button>
              )}
            </span>
          </DialogField>
        </div>

        <aside className={styles.preview} aria-label={t(A.preview)}>
          <span className={styles.previewLabel}>{t(A.preview)}</span>
          <div className={styles.stage}>
            <ActionButton
              primary={false}
              action={{ ...draft, title: draft.title || t(A.buttonTextPlaceholder) }}
              externalActionSelected={() => {}}
            />
          </div>
          <p>{outcome()}</p>
        </aside>
      </form>
      {failure && (
        <p className={styles.failure} role="alert">
          {failure}
        </p>
      )}
    </Modal>
  );
};
