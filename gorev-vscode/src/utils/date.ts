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
