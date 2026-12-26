import { FC, useId, useMemo } from 'react';
import cn from 'classnames';
import { useTranslation } from '../../../utils/i18n';
import CodeMirror, { EditorView } from '@uiw/react-codemirror';
import { createTheme } from '@uiw/codemirror-themes';
import { tags } from '@lezer/highlight';
import { css } from '@codemirror/lang-css';
import { html } from '@codemirror/lang-html';
import { javascript } from '@codemirror/lang-javascript';
import { markdown, markdownLanguage } from '@codemirror/lang-markdown';
import { languages } from '@codemirror/language-data';
import { Localization } from '../../../types/localization';
import styles from './CodeEditor.module.scss';

export type CodeEditorProps = {
  value: string;
  onChange: (value: string) => void;
  language: 'css' | 'html' | 'javascript' | 'markdown';
  placeholder?: string;
  height?: string;
  'aria-label': string;
};

// Colors come from the page's own tokens, so the editor follows the theme.
const theme = createTheme({
  theme: 'dark',
  settings: {
    background: 'transparent',
    foreground: 'var(--ui-text)',
    caret: 'var(--ui-text)',
    selection: 'var(--ui-wash-strong)',
    selectionMatch: 'var(--ui-wash-strong)',
    lineHighlight: 'var(--ui-wash)',
    gutterBackground: 'transparent',
    gutterForeground: 'var(--ui-text-3)',
    gutterBorder: 'transparent',
    fontFamily: 'var(--ui-mono)',
    fontSize: '0.8125rem',
  },
  styles: [
    { tag: [tags.comment, tags.meta], color: 'var(--ui-text-3)' },
    { tag: [tags.keyword, tags.tagName, tags.heading], color: 'var(--ui-series-1)' },
    { tag: [tags.string, tags.url, tags.link], color: 'var(--ui-series-3)' },
    { tag: [tags.propertyName, tags.attributeName], color: 'var(--ui-series-2)' },
    { tag: [tags.number, tags.color, tags.bool, tags.unit], color: 'var(--ui-series-4)' },
    { tag: [tags.heading, tags.strong], fontWeight: '600' },
    { tag: tags.emphasis, fontStyle: 'italic' },
  ],
});

// Spacing the editor measures to place its gutter, so it cannot live in the
// stylesheet.
const layout = EditorView.theme({
  '.cm-content': { padding: '0.75rem 0' },
  '.cm-line': { padding: '0 0.875rem' },
  '.cm-scroller': { lineHeight: '1.6' },
  '&:not(.cm-focused) .cm-activeLine, &:not(.cm-focused) .cm-activeLineGutter': {
    backgroundColor: 'transparent',
  },
});

const languageSupport = {
  css: () => css(),
  html: () => html(),
  javascript: () => javascript(),
  markdown: () => markdown({ base: markdownLanguage, codeLanguages: languages }),
};

export const CodeEditor: FC<CodeEditorProps> = ({
  value,
  onChange,
  language,
  placeholder,
  height = '14rem',
  'aria-label': ariaLabel,
}) => {
  const { t } = useTranslation();
  const hintId = useId();
  // In prose, Tab moves on as it does in any other field. Code needs it to
  // indent, so there the way out is spelled out.
  const isProse = language === 'markdown';
  const extensions = useMemo(
    () => [
      languageSupport[language](),
      layout,
      EditorView.lineWrapping,
      EditorView.contentAttributes.of({
        'aria-label': ariaLabel,
        ...(isProse ? {} : { 'aria-describedby': hintId }),
      }),
    ],
    [language, isProse, ariaLabel, hintId],
  );

  return (
    <div className={styles.root}>
      <CodeMirror
        className={cn(styles.editor, isProse && styles.prose)}
        value={value}
        placeholder={placeholder}
        theme={theme}
        height={height}
        onChange={onChange}
        extensions={extensions}
        indentWithTab={!isProse}
        basicSetup={{ foldGutter: false, lineNumbers: !isProse }}
      />
      {!isProse && (
        <p id={hintId} className={styles.hint}>
          {t(Localization.Admin.Form.leaveEditor)}
        </p>
      )}
    </div>
  );
};
