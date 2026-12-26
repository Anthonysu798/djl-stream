const DAY = 86_400_000;

// The last 7 days as the server counts them, in UTC, today last.
export const lastDays = (now: number): string[] =>
  Array.from({ length: 7 }, (_, index) =>
    new Date(now - (6 - index) * DAY).toISOString().slice(0, 10),
  );

// When the next day starts.
export const nextDay = (now: number): Date => new Date((Math.floor(now / DAY) + 1) * DAY);
