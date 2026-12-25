import { useEffect, useRef, useState } from 'react';
import { PlatformApiError } from '../../../services/platform-api';
import { useTranslation } from '../../../utils/useTranslation';
import { errorKey } from '../errors';

// What is wrong with each field of a form, and with the whole of it.
type Errors<Name extends string> = Partial<Record<Name | 'form', string>>;

// Keeps the errors of a form where they belong. Give the names that the server
// calls the fields by.
export const useFormErrors = <Name extends string>(...names: Name[]) => {
  const { t } = useTranslation();
  const form = useRef<HTMLFormElement>(null);
  const [errors, setErrors] = useState<Errors<Name>>({});
  const isNew = useRef(false);

  // The focus goes to the first field that has to change.
  useEffect(() => {
    if (!isNew.current) return;
    isNew.current = false;
    form.current?.querySelector<HTMLElement>('[aria-invalid]')?.focus();
  }, [errors]);

  const show = (next: Errors<Name>) => {
    isNew.current = true;
    setErrors(next);
  };

  return {
    form,
    errors,
    show,
    // Shows why the server refused.
    fail: (error: unknown) => {
      const field = error instanceof PlatformApiError ? (error.field as Name) : undefined;
      show({
        [names.includes(field) ? field : 'form']: t(errorKey(error)),
      } as Errors<Name>);
    },
    clear: (...fields: (Name | 'form')[]) =>
      setErrors(current =>
        fields.some(field => current[field])
          ? (Object.fromEntries(
              Object.entries(current).filter(([field]) => !fields.includes(field as Name)),
            ) as Errors<Name>)
          : current,
      ),
  };
};
