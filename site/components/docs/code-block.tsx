import type { Root } from 'hast';
import { toJsxRuntime } from 'hast-util-to-jsx-runtime';
import { Fragment, jsx, jsxs } from 'react/jsx-runtime';
import { bundledLanguages, codeToHast, type ThemeRegistration } from 'shiki';
import { CopyButton } from '@/components/ui/copy-button';

// Paper, sand and grey. Ember is left out: it means on air.
const theme: ThemeRegistration = {
  name: 'djl-warm',
  type: 'dark',
  colors: { 'editor.background': '#00000000', 'editor.foreground': '#dedbd1' },
  settings: [
    { settings: { foreground: '#dedbd1' } },
    { scope: ['comment', 'punctuation.definition.comment'], settings: { foreground: '#a19e94' } },
    { scope: ['string', 'constant.other.option'], settings: { foreground: '#d8c79c' } },
    {
      scope: ['entity.name.command', 'entity.name.function', 'support.function', 'entity.name.tag'],
      settings: { foreground: '#ffffff', fontStyle: 'bold' },
    },
    { scope: ['entity.other.attribute-name'], settings: { foreground: '#c3c0b7' } },
    { scope: ['punctuation', 'keyword.operator'], settings: { foreground: '#a19e94' } },
  ],
};

const names: Record<string, string> = { bash: 'Terminal commands', html: 'HTML' };

export const CodeBlock = async ({ code, lang }: { code: string; lang?: string }) => {
  const text = code.replace(/\n$/, '');
  const tree: Root = await codeToHast(text, {
    lang: lang && lang in bundledLanguages ? lang : 'text',
    theme,
    transformers: [
      {
        pre(node) {
          node.properties = {
            class:
              'min-w-0 flex-1 overflow-x-auto rounded-l-control py-3.5 pl-4 pr-2 font-mono text-sm leading-relaxed',
            tabindex: 0,
            role: 'group',
            'aria-label': names[lang ?? ''] ?? 'Code',
          };
        },
      },
    ],
  });
  return (
    <div className="flex items-start rounded-control bg-surface shadow-[inset_0_0_0_1px_var(--color-line),var(--shadow-edge)]">
      {toJsxRuntime(tree, { Fragment, jsx, jsxs })}
      <CopyButton
        text={text}
        label="Copy code"
        className="m-1 md:mt-[0.4375rem] md:mr-[0.4375rem]"
      />
    </div>
  );
};
