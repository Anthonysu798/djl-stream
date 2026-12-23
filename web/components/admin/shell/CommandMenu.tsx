import { FC, useEffect, useRef } from 'react';
import { useTranslation } from '../../../utils/useTranslation';
import { Localization } from '../../../types/localization';
import { CommandItem, CommandPalette } from '../../arc/command-palette/command-palette';
import styles from './CommandMenu.module.scss';

export type Command = CommandItem & { run: () => void };

export type CommandMenuProps = { open: boolean; onClose: () => void; commands: Command[] };

// A native dialog, so focus is trapped and returned and the page behind goes
// inert without extra code.
export const CommandMenu: FC<CommandMenuProps> = ({ open, onClose, commands }) => {
  const { t } = useTranslation();
  const dialog = useRef<HTMLDialogElement>(null);

  useEffect(() => {
    const node = dialog.current;
    if (!node) return;
    if (open && !node.open) node.showModal();
    if (!open && node.open) node.close();
  }, [open]);

  return (
    // The backdrop click is a convenience; Escape and the close button do the same.
    // eslint-disable-next-line jsx-a11y/click-events-have-key-events, jsx-a11y/no-noninteractive-element-interactions
    <dialog
      ref={dialog}
      className={styles.dialog}
      aria-label={t(Localization.Admin.Shell.commandPalette)}
      onClose={onClose}
      onClick={event => {
        if (event.target === dialog.current) onClose();
      }}
    >
      {open && (
        <CommandPalette
          autoFocus
          items={commands}
          label={t(Localization.Admin.Shell.commandPalette)}
          text={{
            clear: t(Localization.Admin.Shell.searchClear),
            close: t(Localization.Admin.Shell.searchClose),
            results: t(Localization.Admin.Shell.searchResults),
            count: count => t(Localization.Admin.Shell.searchCount, { count }),
            noResults: query => t(Localization.Admin.Shell.searchNoResults, { query }),
            noResultsHint: t(Localization.Admin.Shell.searchNoResultsHint),
          }}
          placeholder={t(Localization.Admin.Shell.searchPlaceholder)}
          onClose={onClose}
          onSelect={item => {
            onClose();
            const { run } = commands.find(command => command.id === item.id);
            // After the dialog has closed and handed focus back, so a command
            // that moves focus has the last word.
            requestAnimationFrame(run);
          }}
        />
      )}
    </dialog>
  );
};
