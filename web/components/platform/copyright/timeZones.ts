// Every time zone that the browser knows, and where the visitor is.
export const timeZones = (): { own: string; all: string[] } => {
  const own = Intl.DateTimeFormat().resolvedOptions().timeZone || 'UTC';
  const known = Intl.supportedValuesOf?.('timeZone') ?? [];
  // Browsers leave out UTC, and some call a zone by another name than the visitor's
  // system.
  return { own, all: [...new Set([...known, own, 'UTC'])].sort() };
};
