import { useEffect, useState } from 'react';

// For a dialog that is taken away as soon as it is closed, too early to give the
// focus back itself. It goes to what had it before, or to the
// page if that is gone, like the row of an account that was deleted.
export const useReturnFocus = () => {
  const [before] = useState(() =>
    typeof document === 'undefined' ? null : (document.activeElement as HTMLElement),
  );
  useEffect(
    () => () => {
      // The dialog is still in the page now, and with it the focus.
      setTimeout(() => {
        const { activeElement, body } = document;
        if (activeElement && activeElement !== body) return;
        (before?.isConnected ? before : document.querySelector('main'))?.focus();
      });
    },
    [before],
  );
};
