const assert = require('assert');
const TestHelper = require('../utils/testHelper');
const { parseDueDate, daysUntilDue, dueDateBucket } = require('../../dist/utils/date');

suite('Date utilities', () => {
  let helper;
  let sandbox;
  let clock;
  let originalZone;

  setup(() => {
    helper = new TestHelper();
    sandbox = helper.sandbox;
    originalZone = process.env.TZ;
  });

  teardown(() => {
    if (originalZone === undefined) {
      delete process.env.TZ;
    } else {
      process.env.TZ = originalZone;
    }
    helper.cleanup();
  });

  /** Freezes the clock at `now` and reads it in the given time zone */
  function todayIs(zone, now) {
    if (clock) clock.restore();
    process.env.TZ = zone;
    clock = sandbox.useFakeTimers({ now: new Date(now) });
  }

  suite('parseDueDate', () => {
    test('reads a calendar date as the local start of that day', () => {
      process.env.TZ = 'Europe/Berlin';
      const due = parseDueDate('2026-03-14');

      assert.deepStrictEqual(
        [due.getFullYear(), due.getMonth(), due.getDate(), due.getHours(), due.getTimezoneOffset()],
        [2026, 2, 14, 0, -60]
      );
    });

    test('parses a timestamp as is', () => {
      assert.strictEqual(
        parseDueDate('2026-03-14T10:30:00Z').toISOString(),
        '2026-03-14T10:30:00.000Z'
      );
    });
  });

  suite('daysUntilDue', () => {
    test('counts the days from today, negative for an overdue date', () => {
      todayIs('UTC', '2026-12-17T04:00:00Z');

      assert.strictEqual(daysUntilDue('2026-12-17'), 0);
      assert.strictEqual(daysUntilDue('2026-12-18'), 1);
      assert.strictEqual(daysUntilDue('2027-01-16'), 30);
      assert.strictEqual(daysUntilDue('2026-12-16'), -1);
    });

    test('reads a calendar date in the time zone of the user', () => {
      // At 02:00 UTC the 29th has begun in Tokyo and the 28th is not over in Los Angeles
      todayIs('Asia/Tokyo', '2026-03-29T02:00:00Z');
      assert.strictEqual(daysUntilDue('2026-03-29'), 0);
      assert.strictEqual(daysUntilDue('2026-03-28'), -1);

      todayIs('America/Los_Angeles', '2026-03-29T02:00:00Z');
      assert.strictEqual(daysUntilDue('2026-03-29'), 1);
      assert.strictEqual(daysUntilDue('2026-03-28'), 0);
    });

    test('counts calendar days when the clocks change in between', () => {
      // The night of 25 October 2026 is an hour longer in Berlin
      todayIs('Europe/Berlin', '2026-10-20T12:00:00Z');

      assert.strictEqual(daysUntilDue('2026-10-26'), 6);
      assert.strictEqual(daysUntilDue('2026-10-27'), 7);
    });

    test('counts a timestamp by the day it falls on', () => {
      todayIs('UTC', '2026-03-29T02:00:00Z');

      assert.strictEqual(daysUntilDue('2026-03-29T15:00:00Z'), 0);
      assert.strictEqual(daysUntilDue('2026-03-30T08:00:00Z'), 1);
      assert.strictEqual(daysUntilDue('2026-03-28T15:00:00Z'), -1);
    });
  });

  suite('dueDateBucket', () => {
    test('names where a due date lies relative to today', () => {
      todayIs('UTC', '2026-12-17T04:00:00Z');
      const buckets = [
        '2026-12-15',
        '2026-12-16',
        '2026-12-17',
        '2026-12-18',
        '2026-12-19',
        '2026-12-23',
        '2026-12-24',
        '2027-01-20',
      ].map(dueDateBucket);

      assert.deepStrictEqual(buckets, [
        'overdue',
        'overdue',
        'today',
        'tomorrow',
        'this-week',
        'this-week',
        'later',
        'later',
      ]);
    });

    test('is read in the time zone of the user', () => {
      todayIs('Asia/Tokyo', '2026-03-29T02:00:00Z');
      assert.strictEqual(dueDateBucket('2026-03-29'), 'today');

      todayIs('America/Los_Angeles', '2026-03-29T02:00:00Z');
      assert.strictEqual(dueDateBucket('2026-03-29'), 'tomorrow');
      assert.strictEqual(dueDateBucket('2026-03-28'), 'today');
    });
  });
});
