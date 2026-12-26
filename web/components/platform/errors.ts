import { Localization, LocalizationKey } from '../../types/localization';
import { PlatformApiError } from '../../services/platform-api';

// The text for a refused request.
export const errorKey = (error: unknown): LocalizationKey => {
  const { Errors } = Localization.Platform;
  const code = error instanceof PlatformApiError ? error.code : 'internal';
  return Errors[code as keyof typeof Errors] ?? Errors.internal;
};
