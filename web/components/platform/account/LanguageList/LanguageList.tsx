import { FC, KeyboardEvent, useId, useMemo, useRef, useState } from 'react';
import { Search01Icon, Tick02Icon } from '@hugeicons/core-free-icons';
import { Language } from '../../../../i18n/languages';
import { Localization } from '../../../../types/localization';
import { languageTag, textDirection } from '../../../../utils/format';
import { useTranslation } from '../../../../utils/useTranslation';
import { Icon } from '../../../ui/Icon/Icon';
import { searchLanguages, suggestedLanguages } from '../searchLanguages';
import styles from './LanguageList.module.scss';

const { Account, Shell } = Localization.Platform;

export type LanguageListProps = {
  // The code of the language that is shown now.
  current: string;
  onChoose: (code: string) => void;
};

type Group = { label?: string; languages: Language[] };

// Every language there is, each in its own words. The one that is shown and those
// of the browser come first: somebody who chose a wrong one finds back even when
// they can't read the page. The focus stays in the search while the arrow keys go
// through the list.
export const LanguageList: FC<LanguageListProps> = ({ current, onChoose }) => {
  const { t } = useTranslation();
  const id = useId();
  const list = useRef<HTMLDivElement>(null);
  const [text, setText] = useState('');
  const [active, setActive] = useState(current);

  const groups = useMemo<Group[]>(() => {
    if (text.trim()) return [{ languages: searchLanguages(text) }];
    const suggested = suggestedLanguages(current, window.navigator.languages ?? []);
    return [
      { label: t(Account.suggested), languages: suggested },
      {
        label: t(Account.allLanguages),
        languages: searchLanguages('').filter(language => !suggested.includes(language)),
      },
    ].filter(({ languages }) => languages.length > 0);
  }, [text, t, current]);
  const shown = groups.flatMap(({ languages }) => languages);

  // Scrolls the list and never the page around it.
  const reveal = (code: string) => {
    const option = list.current?.querySelector<HTMLElement>(`[data-code="${code}"]`);
    if (!option) return;
    const { scrollTop, clientHeight } = list.current;
    const { offsetTop, offsetHeight } = option;
    if (code === shown[0].code) {
      // With the label above it.
      list.current.scrollTop = 0;
    } else if (offsetTop < scrollTop) {
      list.current.scrollTop = offsetTop;
    } else if (offsetTop + offsetHeight > scrollTop + clientHeight) {
      list.current.scrollTop = offsetTop + offsetHeight - clientHeight;
    }
  };

  const search = (next: string) => {
    setText(next);
    setActive(next.trim() ? (searchLanguages(next)[0]?.code ?? '') : current);
    list.current.scrollTop = 0;
  };

  const onKeyDown = (event: KeyboardEvent) => {
    // Enter and the arrows choose the characters of a name first.
    if (event.nativeEvent.isComposing) return;
    if (event.key === 'Enter') {
      event.preventDefault();
      if (shown.some(({ code }) => code === active)) onChoose(active);
      return;
    }
    const step = { ArrowDown: 1, ArrowUp: -1 }[event.key];
    if (!step || !shown.length) return;
    event.preventDefault();
    const at = shown.findIndex(({ code }) => code === active);
    const next = shown[(at + step + shown.length) % shown.length].code;
    setActive(next);
    reveal(next);
  };

  const option = ({ code, name, english }: Language) => (
    // The keyboard reaches it through the search field.
    // eslint-disable-next-line jsx-a11y/click-events-have-key-events
    <div
      key={code}
      id={`${id}-${code}`}
      role="option"
      tabIndex={-1}
      aria-selected={code === current}
      data-code={code}
      data-active={code === active || undefined}
      className={styles.option}
      onClick={() => onChoose(code)}
      onPointerMove={() => setActive(code)}
    >
      <span className={styles.names}>
        <bdi lang={languageTag(code)} dir={textDirection(code)}>
          {name}
        </bdi>
        {english !== name && (
          <span lang="en" dir="ltr" className={styles.english}>
            {english}
          </span>
        )}
      </span>
      {code === current && <Icon icon={Tick02Icon} size={18} className={styles.tick} />}
    </div>
  );

  return (
    <div className={styles.root}>
      <div className={styles.search}>
        <Icon icon={Search01Icon} size={18} />
        <input
          type="text"
          role="combobox"
          aria-expanded="true"
          aria-controls={`${id}-list`}
          aria-activedescendant={shown.length ? `${id}-${active}` : undefined}
          aria-autocomplete="list"
          aria-label={t(Account.searchLanguages)}
          placeholder={t(Account.searchLanguages)}
          autoComplete="off"
          autoCapitalize="none"
          spellCheck={false}
          value={text}
          onChange={event => search(event.target.value)}
          onKeyDown={onKeyDown}
          // On a phone the keyboard would cover half of the list.
          data-autofocus={window.matchMedia('(pointer: fine)').matches || undefined}
        />
      </div>
      <div
        ref={list}
        id={`${id}-list`}
        role="listbox"
        aria-label={t(Shell.language)}
        className={styles.list}
      >
        {groups.map(({ label, languages }) =>
          label ? (
            <div key={label} role="group" aria-label={label}>
              <div className={styles.label} aria-hidden="true">
                {label}
              </div>
              {languages.map(option)}
            </div>
          ) : (
            languages.map(option)
          ),
        )}
      </div>
      <p role="status" className={styles.none}>
        {shown.length === 0 && t(Account.noLanguage)}
      </p>
    </div>
  );
};
