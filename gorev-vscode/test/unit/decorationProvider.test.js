const assert = require('assert');
const vscode = require('vscode');
const TestHelper = require('../utils/testHelper');
const { TaskDecorationProvider } = require('../../dist/providers/decorationProvider');
const { TaskTreeViewItem } = require('../../dist/providers/enhancedGorevTreeProvider');
const { COLORS } = require('../../dist/utils/constants');

const ENGLISH = TestHelper.ENGLISH;

/** The text of a message with its placeholders filled, in order */
function text(key, ...values) {
  return ENGLISH[key].replace(/\{\d\}/g, () => values.shift());
}

/** The decoration of a task with the given fields */
function decorationFor(provider, overrides) {
  const gorev = TestHelper.gorev('t1', overrides);
  provider.updateTaskDecoration(gorev);
  return provider.provideFileDecoration(vscode.Uri.parse(`gorev:task/${gorev.id}`));
}

/** Subtasks of a parent, the first `done` of `total` completed */
function subtasks(done, total) {
  return Array.from({ length: total }, (_, index) =>
    TestHelper.gorev(`s${index}`, { durum: index < done ? 'tamamlandi' : 'beklemede' })
  );
}

suite('DecorationProvider Test Suite', () => {
  let helper;
  let provider;

  setup(async () => {
    helper = new TestHelper();
    provider = new TaskDecorationProvider();
  });

  teardown(() => {
    helper.cleanup();
  });

  test('gives a task the uri its decoration is kept under, the one its tree item carries', () => {
    const uri = TaskDecorationProvider.taskUri('t1');
    const item = new TaskTreeViewItem(TestHelper.gorev('t1'), { selectedTasks: new Set() });

    assert.strictEqual(uri.toString(), 'gorev:task/t1');
    assert.strictEqual(item.resourceUri.toString(), 'gorev:task/t1');
  });

  test('returns no decoration for a task it has not decorated', () => {
    assert.strictEqual(
      provider.provideFileDecoration(vscode.Uri.parse('gorev:task/unknown')),
      undefined
    );
  });

  test('fires a change for the task uri when a decoration is updated', () => {
    const changed = helper.sandbox.stub();
    provider.onDidChangeFileDecorations(changed);

    decorationFor(provider, { son_tarih: TestHelper.isoDate(0) });

    const uri = vscode.Uri.parse('gorev:task/t1');
    assert(changed.calledOnce);
    assert.strictEqual(changed.firstCall.args[0].toString(), uri.toString());
    assert.strictEqual(provider.provideFileDecoration(uri).badge, '!');
  });

  suite('the badge: one fact, at most two characters', () => {
    test('names nothing for a task with nothing due; its priority is its colour', () => {
      const decoration = decorationFor(provider, {
        oncelik: 'yuksek',
        etiketler: [{ id: '1', isim: 'ui' }],
      });

      assert.strictEqual(decoration.badge, undefined);
      assert.strictEqual(decoration.color.id, COLORS.HIGH_PRIORITY);
      assert.strictEqual(decoration.tooltip, ENGLISH['decoration.highPriority']);
      assert.strictEqual(decoration.propagate, false);
    });

    test('a task in progress says so in its tooltip', () => {
      const decoration = decorationFor(provider, { durum: 'devam_ediyor' });

      assert.strictEqual(decoration.badge, undefined);
      assert.strictEqual(decoration.color.id, COLORS.MEDIUM_PRIORITY);
      assert.strictEqual(
        decoration.tooltip,
        [ENGLISH['decoration.inProgress'], ENGLISH['decoration.mediumPriority']].join('\n')
      );
    });

    test('a completed task has no badge and no colour, whatever is due', () => {
      const decoration = decorationFor(provider, {
        durum: 'tamamlandi',
        oncelik: 'dusuk',
        son_tarih: TestHelper.isoDate(-3),
      });

      assert.strictEqual(decoration.badge, undefined);
      assert.strictEqual(decoration.color, undefined);
      assert.strictEqual(decoration.tooltip, ENGLISH['decoration.completed']);
    });

    test('an overdue task: an exclamation mark in the error colour', () => {
      const decoration = decorationFor(provider, {
        son_tarih: TestHelper.isoDate(-3),
        oncelik: 'orta',
      });

      assert.strictEqual(decoration.badge, '!');
      assert.strictEqual(decoration.color.id, 'errorForeground');
      assert.strictEqual(
        decoration.tooltip,
        [ENGLISH['decoration.mediumPriority'], text('decoration.daysOverdue', 3)].join('\n')
      );
    });

    test('a task due today: an exclamation mark in the warning colour', () => {
      const decoration = decorationFor(provider, { son_tarih: TestHelper.isoDate(0) });

      assert.strictEqual(decoration.badge, '!');
      assert.strictEqual(decoration.color.id, 'warningForeground');
      assert.strictEqual(
        decoration.tooltip,
        [ENGLISH['decoration.mediumPriority'], ENGLISH['decoration.dueToday']].join('\n')
      );
    });

    test('a task due this week: the days left, with no colour of the date', () => {
      const tomorrow = decorationFor(provider, { son_tarih: TestHelper.isoDate(1) });
      const nextWeek = decorationFor(provider, { son_tarih: TestHelper.isoDate(4) });

      assert.strictEqual(tomorrow.badge, text('decoration.daysShort', 1));
      assert.strictEqual(tomorrow.color.id, COLORS.MEDIUM_PRIORITY);
      assert.strictEqual(
        tomorrow.tooltip,
        [ENGLISH['decoration.mediumPriority'], ENGLISH['decoration.dueTomorrow']].join('\n')
      );
      assert.strictEqual(nextWeek.badge, text('decoration.daysShort', 4));
      assert.strictEqual(
        nextWeek.tooltip,
        [ENGLISH['decoration.mediumPriority'], text('decoration.dueInDays', 4)].join('\n')
      );
    });

    test('a task due later: no badge, the date in the tooltip', () => {
      const decoration = decorationFor(provider, { son_tarih: TestHelper.isoDate(21) });

      assert.strictEqual(decoration.badge, undefined);
      assert.strictEqual(decoration.color.id, COLORS.MEDIUM_PRIORITY);
      assert.strictEqual(
        decoration.tooltip,
        [ENGLISH['decoration.mediumPriority'], text('decoration.dueInDays', 21)].join('\n')
      );
    });

    test('a task that waits on a dependency: a lock', () => {
      const locked = decorationFor(provider, {
        bagimli_gorev_sayisi: 2,
        tamamlanmamis_bagimlilik_sayisi: 1,
        bu_goreve_bagimli_sayisi: 3,
      });
      const unlocked = decorationFor(provider, { bagimli_gorev_sayisi: 2 });

      assert.strictEqual(locked.badge, '🔒');
      assert.strictEqual(locked.color.id, COLORS.MEDIUM_PRIORITY);
      assert.strictEqual(
        locked.tooltip,
        [
          ENGLISH['decoration.mediumPriority'],
          text('decoration.incompleteDependencies.one', 1),
          text('decoration.tasksWaiting', 3),
        ].join('\n')
      );
      assert.strictEqual(unlocked.badge, undefined);
      assert.strictEqual(
        unlocked.tooltip,
        [ENGLISH['decoration.mediumPriority'], text('decoration.allDependenciesCompleted', 2)].join(
          '\n'
        )
      );
    });

    test('subtasks show their progress as a pie glyph', () => {
      const glyph = (done, total) =>
        decorationFor(provider, { alt_gorevler: subtasks(done, total) });

      assert.deepStrictEqual(
        [
          glyph(0, 4).badge,
          glyph(1, 4).badge,
          glyph(2, 4).badge,
          glyph(3, 4).badge,
          glyph(4, 4).badge,
        ],
        ['○', '◔', '◑', '◕', '●']
      );
      assert.strictEqual(
        glyph(1, 4).tooltip,
        [ENGLISH['decoration.mediumPriority'], text('decoration.subtasksProgress', 1, 4, 25)].join(
          '\n'
        )
      );
    });

    test('a due date comes before the lock, and the lock before the progress', () => {
      const fields = { tamamlanmamis_bagimlilik_sayisi: 1, alt_gorevler: subtasks(1, 4) };

      assert.strictEqual(
        decorationFor(provider, { ...fields, son_tarih: TestHelper.isoDate(-1) }).badge,
        '!'
      );
      assert.strictEqual(decorationFor(provider, fields).badge, '🔒');
    });

    test('every badge is at most two characters, or the workbench drops it with its colour', () => {
      const badges = [
        decorationFor(provider, { son_tarih: TestHelper.isoDate(-3) }),
        decorationFor(provider, { son_tarih: TestHelper.isoDate(0) }),
        decorationFor(provider, { son_tarih: TestHelper.isoDate(6) }),
        decorationFor(provider, { tamamlanmamis_bagimlilik_sayisi: 12 }),
        decorationFor(provider, { alt_gorevler: subtasks(3, 4) }),
      ].map((decoration) => decoration.badge);

      for (const badge of badges) {
        assert(badge !== undefined);
        assert(badge.length <= 2, `${badge} is too long`);
      }
    });
  });

  suite('the end of its life', () => {
    test('dispose() ends the change event', () => {
      const changed = helper.sandbox.stub();
      provider.onDidChangeFileDecorations(changed);

      provider.dispose();
      provider.updateTaskDecoration(TestHelper.gorev('t1'));

      assert.strictEqual(changed.callCount, 0);
    });
  });
});
