import { useEffect, useRef, useState } from 'react';

const same = (a: unknown, b: unknown) => JSON.stringify(a) === JSON.stringify(b);

// An editable copy of a saved value. It follows the saved value only until it
// is edited, so what is typed while a save is under way is kept.
export const useDraft = <T>(saved: T) => {
  const [draft, setDraft] = useState(saved);
  const previous = useRef(saved);

  // Compared by content: callers may build the value anew on every render.
  const key = JSON.stringify(saved);
  useEffect(() => {
    const before = previous.current;
    previous.current = saved;
    setDraft(current => (same(current, before) ? saved : current));
  }, [key]);

  return [draft, setDraft] as const;
};

// The same for a form: each field follows its own saved value, so saving one
// does not throw away an edit in another.
export const useDraftFields = <T extends object>(saved: T) => {
  const [draft, setDraft] = useState<Record<string, any>>(saved);
  const previous = useRef<Record<string, any>>(saved);

  // Compared by content: callers may build the value anew on every render.
  const key = JSON.stringify(saved);
  useEffect(() => {
    const before = previous.current;
    previous.current = saved;
    // A field the server leaves out goes back to being absent.
    const follows = Object.keys({ ...before, ...saved });
    setDraft(current => ({
      ...current,
      ...Object.fromEntries(
        follows
          .filter(name => same(current[name], before[name]))
          .map(name => [name, (saved as Record<string, any>)[name]]),
      ),
    }));
  }, [key]);

  return [draft, setDraft] as const;
};
