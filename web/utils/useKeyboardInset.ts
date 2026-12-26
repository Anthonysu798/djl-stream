import { useEffect, useState } from 'react';

// Phones slide the keyboard over the page instead of resizing it, so whatever
// holds a text field at the bottom has to be told how much is covered. It gets
// that as --djl-keyboard, and whether the keyboard is there as the answer.
export const useKeyboardInset = (): boolean => {
  const [isOpen, setIsOpen] = useState(false);

  useEffect(() => {
    const viewport = window.visualViewport;
    if (!viewport) return undefined;
    const root = document.documentElement;
    const update = () => {
      // Pinch zoom shrinks the visual viewport too.
      const covered =
        viewport.scale > 1.05 ? 0 : window.innerHeight - viewport.height - viewport.offsetTop;
      root.style.setProperty('--djl-keyboard', `${Math.max(0, Math.round(covered))}px`);
      setIsOpen(covered > 120);
    };
    update();
    viewport.addEventListener('resize', update);
    viewport.addEventListener('scroll', update);
    return () => {
      viewport.removeEventListener('resize', update);
      viewport.removeEventListener('scroll', update);
      root.style.removeProperty('--djl-keyboard');
    };
  }, []);

  return isOpen;
};
