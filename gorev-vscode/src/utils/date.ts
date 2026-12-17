const MS_PER_DAY = 24 * 60 * 60 * 1000;

/**
 * Parses a due date the way the user reads it.
 *
 * The server sends a due date as a calendar date (YYYY-MM-DD). `new Date()`
 * would read that as UTC midnight, which is already the previous day west of
 * UTC and an hour into the day east of it; a calendar date is read here as
 * the local start of that day. Anything else (timestamps) is parsed as is.
 */
export function parseDueDate(value: string): Date {
  const calendarDate = /^(\d{4})-(\d{2})-(\d{2})$/.exec(value);

  if (calendarDate) {
    return new Date(Number(calendarDate[1]), Number(calendarDate[2]) - 1, Number(calendarDate[3]));
  }

  return new Date(value);
}

/** The local midnight that starts today */
function startOfToday(): Date {
  const now = new Date();
  return new Date(now.getFullYear(), now.getMonth(), now.getDate());
}

/** The calendar day of a date in local time, counted from the epoch */
function calendarDay(date: Date): number {
  return Date.UTC(date.getFullYear(), date.getMonth(), date.getDate()) / MS_PER_DAY;
}

/**
 * The days between today and a due date, counted in calendar days: 0 for a
 * date due today, negative for an overdue one.
 *
 * Calendar days rather than elapsed time, so that a date a week away is 7
 * days away even when the clocks change in between, and a timestamp counts
 * by the day it falls on rather than by its hour.
 */
export function daysUntilDue(sonTarih: string): number {
  return calendarDay(parseDueDate(sonTarih)) - calendarDay(startOfToday());
}

export type DueDateBucket = 'overdue' | 'today' | 'tomorrow' | 'this-week' | 'later';

/** A task due within this many days counts as due soon, the seventh day included */
export const DUE_SOON_DAYS = 7;

/**
 * Where a due date lies relative to today: before today, today, tomorrow,
 * within the rest of the week or beyond.
 */
export function dueDateBucket(sonTarih: string): DueDateBucket {
  const days = daysUntilDue(sonTarih);

  if (days < 0) return 'overdue';
  if (days === 0) return 'today';
  if (days === 1) return 'tomorrow';
  if (days < 7) return 'this-week';
  return 'later';
}
