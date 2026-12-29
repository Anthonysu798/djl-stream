import { FC, FormEvent, useEffect, useRef, useState } from 'react';
import { Select, Switch } from 'antd';
import { Category, CreatorChannel } from '../../../interfaces/platform';
import { platformApi } from '../../../services/platform-api';
import { Localization } from '../../../types/localization';
import { languageName } from '../../../utils/format';
import { useSelectedLanguage } from '../../../utils/i18n';
import { useTranslation } from '../../../utils/useTranslation';
import { useToastStack } from '../../arc/toast-stack/toast-stack';
import { searchLanguages } from '../account/searchLanguages';
import { Button } from '../Button/Button';
import { errorKey } from '../errors';
import { Field, TextInput } from '../Field/Field';
import { useCategoryName } from '../useCategoryName';
import { useNumbers } from '../useNumbers';
import { WordInput } from './WordInput';
import styles from './StreamDetails.module.scss';

const { Account, Creator } = Localization.Platform;

// The limits of the server, see services/channels/details.go.
const MAX_TITLE = 140;
const MAX_TAGS = 5;
const MAX_TAG_LENGTH = 25;

const useCategories = () => {
  const [categories, setCategories] = useState<Category[]>([]);
  useEffect(() => {
    platformApi
      .getCategories()
      .then(setCategories)
      .catch(() => undefined);
  }, []);
  return categories;
};

type FormProps = {
  draft: CreatorChannel;
  onDraft: (draft: CreatorChannel) => void;
  categories: Category[];
  onSaved: (details: CreatorChannel) => void;
  // Left out while there is nothing to go back to.
  onCancel?: () => void;
};

const DetailsForm: FC<FormProps> = ({ draft, onDraft, categories, onSaved, onCancel }) => {
  const { t } = useTranslation();
  const { toast } = useToastStack();
  const numbers = useNumbers();
  const nameOf = useCategoryName();
  const [languageSearch, setLanguageSearch] = useState('');
  const [titleError, setTitleError] = useState('');
  const [busy, setBusy] = useState(false);
  const change = (part: Partial<CreatorChannel>) => onDraft({ ...draft, ...part });
  const length = Array.from(draft.title).length;

  const save = async (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    if (busy) return;
    if (!draft.title.trim()) {
      setTitleError(t(Creator.titleMissing));
      event.currentTarget.querySelector('input')?.focus();
      return;
    }
    setBusy(true);
    try {
      // That one is chosen elsewhere on the page, and may have changed since.
      onSaved(await platformApi.updateCreatorChannel({ ...draft, searchEngines: undefined }));
      toast({ type: 'success', title: t(Account.saved) });
    } catch (error) {
      toast({ type: 'error', title: t(errorKey(error)) });
    }
    setBusy(false);
  };

  return (
    <form className={styles.form} onSubmit={save}>
      <Field
        label={t(Creator.title)}
        error={titleError}
        aside={t(Creator.charactersUsed, {
          count: numbers.exact(length),
          max: numbers.exact(MAX_TITLE),
        })}
      >
        {control => (
          <TextInput
            {...control}
            value={draft.title}
            maxLength={MAX_TITLE}
            onChange={event => {
              change({ title: event.target.value });
              setTitleError('');
            }}
          />
        )}
      </Field>
      <div className={styles.pair}>
        <Field label={t(Creator.category)}>
          {control => (
            <Select
              {...control}
              size="large"
              className={styles.select}
              showSearch={{ optionFilterProp: 'label' }}
              // Until the names are there it would show the slug.
              value={draft.categorySlug && categories.length === 0 ? undefined : draft.categorySlug}
              onChange={categorySlug => change({ categorySlug })}
              options={[
                { value: '', label: t(Creator.noCategory) },
                ...categories.map(category => ({ value: category.slug, label: nameOf(category) })),
              ]}
            />
          )}
        </Field>
        <Field label={t(Creator.language)}>
          {control => (
            <Select
              {...control}
              size="large"
              className={styles.select}
              showSearch={{ filterOption: false, onSearch: setLanguageSearch }}
              value={draft.language}
              onChange={language => change({ language })}
              options={[
                ...(languageSearch ? [] : [{ value: '', label: t(Creator.noLanguage) }]),
                ...searchLanguages(languageSearch).map(({ code, name }) => ({
                  value: code,
                  label: name,
                })),
              ]}
            />
          )}
        </Field>
      </div>
      <Field
        label={t(Creator.tags)}
        hint={t(Creator.tagsHint, { max: numbers.exact(MAX_TAGS) })}
        aside={t(Creator.charactersUsed, {
          count: numbers.exact(draft.tags.length),
          max: numbers.exact(MAX_TAGS),
        })}
      >
        {control => (
          <WordInput
            {...control}
            words={draft.tags}
            maxWords={MAX_TAGS}
            maxLength={MAX_TAG_LENGTH}
            onChange={tags => change({ tags })}
          />
        )}
      </Field>
      <Field label={t(Creator.mature)} hint={t(Creator.matureHint)} className={styles.switch}>
        {control => (
          <Switch {...control} checked={draft.mature} onChange={mature => change({ mature })} />
        )}
      </Field>
      <div className={styles.actions}>
        <Button type="submit" variant="primary" busy={busy}>
          {t(Account.save)}
        </Button>
        {onCancel && (
          <Button variant="quiet" onClick={onCancel}>
            {t(Localization.Common.cancel)}
          </Button>
        )}
      </div>
    </form>
  );
};

export type StreamDetailsProps = {
  details: CreatorChannel;
  // What is in the form, null while it is closed. The page keeps it, so that
  // nothing typed is lost when the stream starts meanwhile.
  draft: CreatorChannel | null;
  onDraft: (draft: CreatorChannel | null) => void;
  onSaved: (details: CreatorChannel) => void;
};

// What the stream is about: in short, with a form behind "Edit".
export const StreamDetails: FC<StreamDetailsProps> = ({ details, draft, onDraft, onSaved }) => {
  const { t } = useTranslation();
  const { lang } = useSelectedLanguage();
  const categories = useCategories();
  const nameOf = useCategoryName();
  const root = useRef<HTMLDivElement>(null);
  const isEditing = !!draft;
  const wasEditing = useRef(isEditing);

  // The button and the form replace each other, and the focus goes along.
  useEffect(() => {
    if (wasEditing.current === isEditing) return;
    wasEditing.current = isEditing;
    root.current?.querySelector<HTMLElement>(isEditing ? 'input' : 'button')?.focus();
  }, [isEditing]);

  if (draft) {
    return (
      <div ref={root}>
        <DetailsForm
          draft={draft}
          onDraft={onDraft}
          categories={categories}
          onSaved={saved => {
            onSaved(saved);
            onDraft(null);
          }}
          onCancel={details.title ? () => onDraft(null) : undefined}
        />
      </div>
    );
  }

  const category = categories.find(({ slug }) => slug === details.categorySlug);
  const facts = new Set(
    [
      // Nothing until the names are there.
      category ? nameOf(category) : !details.categorySlug && t(Creator.noCategory),
      details.language && languageName(details.language, lang),
      details.mature && t(Creator.mature),
      ...details.tags,
    ].filter(Boolean),
  );

  return (
    <div ref={root} className={styles.summary}>
      <div className={styles.text}>
        <strong>{details.title}</strong>
        <ul>
          {[...facts].map(fact => (
            <li key={fact}>{fact}</li>
          ))}
        </ul>
      </div>
      <Button size="small" onClick={() => onDraft(details)}>
        {t(Creator.edit)}
      </Button>
    </div>
  );
};
