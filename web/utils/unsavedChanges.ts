import { useEffect } from 'react';

// One entry for each form on the page that holds something unsaved.
const unsaved = new Set<symbol>();

export const hasUnsavedChanges = () => unsaved.size > 0;

export const useUnsavedChanges = (isDirty: boolean) => {
  useEffect(() => {
    if (!isDirty) return undefined;
    const entry = Symbol('unsaved');
    unsaved.add(entry);
    return () => {
      unsaved.delete(entry);
    };
  }, [isDirty]);
};
