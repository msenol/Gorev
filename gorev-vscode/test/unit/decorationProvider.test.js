const assert = require('assert');
const vscode = require('vscode');
const TestHelper = require('../utils/testHelper');
const { TaskDecorationProvider } = require('../../dist/providers/decorationProvider');
const { TaskTreeViewItem } = require('../../dist/providers/enhancedGorevTreeProvider');
const { COLORS } = require('../../dist/utils/constants');

const ENGLISH = TestHelper.ENGLISH;

function decorationFor(provider, overrides) {
  const gorev = TestHelper.gorev('t1', overrides);
  provider.updateTaskDecoration(gorev, new TaskTreeViewItem(gorev, { selectedTasks: new Set() }));
  return provider.provideFileDecoration(vscode.Uri.parse(`gorev:task/${gorev.id}`));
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

  test('returns no decoration for a task it has not decorated', () => {
    assert.strictEqual(
      provider.provideFileDecoration(vscode.Uri.parse('gorev:task/unknown')),
      undefined
    );
  });

  test('fires a change for the task uri when a decoration is updated', () => {
    const changed = helper.sandbox.stub();
    provider.onDidChangeFileDecorations(changed);
    const gorev = TestHelper.gorev('t1');

    provider.updateTaskDecoration(gorev, new TaskTreeViewItem(gorev, { selectedTasks: new Set() }));

    const uri = vscode.Uri.parse('gorev:task/t1');
    assert(changed.calledOnce);
    assert.strictEqual(changed.firstCall.args[0].toString(), uri.toString());
    assert.strictEqual(provider.provideFileDecoration(uri).badge, '⚡');
  });

  suite('badges', () => {
    test('a pending task shows its priority and tags', () => {
      const decoration = decorationFor(provider, {
        oncelik: 'yuksek',
        etiketler: [{ id: '1', isim: 'ui' }],
      });

      assert.strictEqual(decoration.badge, '🔥 #ui');
      assert.strictEqual(decoration.color.id, COLORS.HIGH_PRIORITY);
      assert.strictEqual(decoration.tooltip, ENGLISH['decoration.highPriority']);
      assert.strictEqual(decoration.propagate, false);
    });

    test('a completed task shows a check and no priority', () => {
      const decoration = decorationFor(provider, { durum: 'tamamlandi', oncelik: 'dusuk' });

      assert.strictEqual(decoration.badge, '✓');
      assert.strictEqual(decoration.color, undefined);
      assert.strictEqual(decoration.tooltip, ENGLISH['decoration.completed']);
    });

    test('a task in progress shows a play icon', () => {
      const decoration = decorationFor(provider, { durum: 'devam_ediyor' });

      assert(decoration.badge.startsWith('▶ ⚡'));
    });

    test('an overdue task shows the days overdue in the error color', () => {
      const decoration = decorationFor(provider, { son_tarih: TestHelper.isoDate(-3) });

      assert.strictEqual(
        decoration.badge,
        `⚡ 📅 ${ENGLISH['decoration.daysOverdueShort'].replace('{0}', '3')}`
      );
      assert.strictEqual(decoration.color.id, COLORS.MEDIUM_PRIORITY);
      assert(decoration.tooltip.includes(ENGLISH['decoration.daysOverdue'].replace('{0}', '3')));
    });

    test('a task due today or this week shows when it is due', () => {
      const today = decorationFor(provider, { son_tarih: TestHelper.isoDate(0) });
      const nextWeek = decorationFor(provider, { son_tarih: TestHelper.isoDate(4) });
      const later = decorationFor(provider, { son_tarih: TestHelper.isoDate(21) });

      assert.strictEqual(today.badge, `⚡ 📅 ${ENGLISH['decoration.today']}`);
      assert.strictEqual(today.tooltip.split('\n').pop(), ENGLISH['decoration.dueToday']);
      assert.strictEqual(
        nextWeek.badge,
        `⚡ 📅 ${ENGLISH['decoration.daysShort'].replace('{0}', '4')}`
      );
      assert.strictEqual(
        later.badge,
        `⚡ 📅 ${ENGLISH['decoration.weeksShort'].replace('{0}', '3')}`
      );
    });

    test('dependencies show as locked or unlocked counts', () => {
      const locked = decorationFor(provider, {
        bagimli_gorev_sayisi: 2,
        tamamlanmamis_bagimlilik_sayisi: 1,
        bu_goreve_bagimli_sayisi: 3,
      });
      const unlocked = decorationFor(provider, { bagimli_gorev_sayisi: 2 });

      assert.strictEqual(locked.badge, '⚡ 🔒1 🔗3');
      assert.strictEqual(
        locked.tooltip,
        [
          ENGLISH['decoration.mediumPriority'],
          ENGLISH['decoration.incompleteDependencies'].replace('{0}', '1'),
          ENGLISH['decoration.tasksWaiting'].replace('{0}', '3'),
        ].join('\n')
      );
      assert.strictEqual(unlocked.badge, '⚡ 🔓2');
      assert.strictEqual(
        unlocked.tooltip,
        [
          ENGLISH['decoration.mediumPriority'],
          ENGLISH['decoration.allDependenciesCompleted'].replace('{0}', '2'),
        ].join('\n')
      );
    });

    test('subtasks show their completion percentage', () => {
      const decoration = decorationFor(provider, {
        alt_gorevler: [
          TestHelper.gorev('s1', { durum: 'tamamlandi' }),
          TestHelper.gorev('s2'),
          TestHelper.gorev('s3'),
          TestHelper.gorev('s4'),
        ],
      });

      assert.strictEqual(decoration.badge, '⚡ ◑ 25%');
      assert(
        decoration.tooltip.includes(
          ENGLISH['decoration.subtasksProgress']
            .replace('{0}', '1')
            .replace('{1}', '4')
            .replace('{2}', '25')
        )
      );
    });

    test('shows the first three tags', () => {
      const decoration = decorationFor(provider, {
        etiketler: ['a', 'b', 'c', 'd'].map((isim) => ({ isim })),
      });

      assert.strictEqual(decoration.badge, '⚡ #a #b #c');
    });
  });

  suite('refresh and clear', () => {
    test('refresh() fires a change for every decorated task', () => {
      const changed = helper.sandbox.stub();
      provider.onDidChangeFileDecorations(changed);
      decorationFor(provider, { id: 'a' });
      decorationFor(provider, { id: 'b' });
      changed.resetHistory();

      provider.refresh();

      assert.strictEqual(changed.callCount, 1);
      assert.deepStrictEqual(changed.firstCall.args[0].map((uri) => uri.toString()).sort(), [
        'gorev:task/a',
        'gorev:task/b',
      ]);
    });

    test('clear() forgets every decoration', () => {
      decorationFor(provider);

      provider.clear();

      assert.strictEqual(
        provider.provideFileDecoration(vscode.Uri.parse('gorev:task/t1')),
        undefined
      );
    });

    test('dispose() ends the change event', () => {
      const changed = helper.sandbox.stub();
      provider.onDidChangeFileDecorations(changed);

      provider.dispose();
      provider.updateTaskDecoration(TestHelper.gorev('t1'), undefined);

      assert.strictEqual(changed.callCount, 0);
    });
  });
});
