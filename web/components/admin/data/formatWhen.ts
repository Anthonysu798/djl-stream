import { format, isThisYear, isToday } from 'date-fns';

// As much of a date as it takes to place it: the time today, the day this
// year, the full date before that.
export const formatWhen = (value: string | number | Date): string => {
  const date = new Date(value);
  if (isToday(date)) return format(date, 'p');
  return format(date, isThisYear(date) ? 'MMM d, p' : 'PP');
};
