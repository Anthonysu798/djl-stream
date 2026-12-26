import { RefObject, useEffect } from 'react';

// Whether somebody just came to this page or did nothing on it yet. Whoever is
// busy elsewhere on the page is left alone.
const isArriving = () => {
  const { activeElement: active, body } = document;
  if (!active || active === body || active.id === 'content') return true;
  // The link that leads here can still have the focus.
  return active instanceof HTMLAnchorElement && active.pathname === window.location.pathname;
};

// Puts the cursor in the first empty field of a form that is all there is to do.
// On a touch screen the keyboard would cover the page, so there it takes onTouch.
export const useFirstFocus = (form: RefObject<HTMLFormElement>, onTouch = false) => {
  useEffect(() => {
    if (!isArriving()) return;
    if (!onTouch && !window.matchMedia('(pointer: fine)').matches) return;
    const fields = Array.from(
      form.current.querySelectorAll<HTMLInputElement>('input:not([tabindex="-1"], [readonly])'),
    );
    // With everything filled in, Enter is all that is left to press.
    const field = fields.find(({ value }) => !value) ?? fields.at(-1);
    field?.focus({ preventScroll: true });
  }, [form, onTouch]);
};
