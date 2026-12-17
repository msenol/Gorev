const assert = require('assert');
const {
  TreeViewUtils,
  GroupingStrategy,
  SortingCriteria,
  TreeItemType,
} = require('../../dist/models/treeModels');
const { GorevDurum, GorevOncelik } = require('../../dist/models/common');

function isoDate(daysFromToday) {
  const date = new Date();
  date.setDate(date.getDate() + daysFromToday);
  return date.toISOString().slice(0, 10);
}

function task(id, overrides = {}) {
  return {
    id,
    baslik: `Task ${id}`,
    aciklama: '',
    durum: GorevDurum.Beklemede,
    oncelik: GorevOncelik.Orta,
    olusturma_tarihi: '2026-01-01T00:00:00Z',
    guncelleme_tarihi: '2026-01-01T00:00:00Z',
    ...overrides,
  };
}

const ids = (tasks) => tasks.map((t) => t.id);

suite('TreeModels Test Suite', () => {
  suite('enums', () => {
    test('name the grouping, sorting and item types the tree view uses', () => {
      assert.deepStrictEqual(Object.values(GroupingStrategy), [
        'none',
        'status',
        'priority',
        'project',
        'tag',
        'dueDate',
      ]);
      assert.deepStrictEqual(Object.values(SortingCriteria), [
        'title',
        'priority',
        'dueDate',
        'createdDate',
        'status',
      ]);
      assert.deepStrictEqual(Object.values(TreeItemType), ['group', 'task', 'loadMore', 'empty']);
    });
  });

  suite('TreeViewUtils.groupTasks', () => {
    const tasks = [
      task('a', { durum: GorevDurum.DevamEdiyor, proje_id: 'p1', etiketler: [{ isim: 'ui' }] }),
      task('b', { durum: GorevDurum.Beklemede, etiketler: [{ isim: 'api' }] }),
      task('c', { durum: GorevDurum.DevamEdiyor, proje_id: 'p1' }),
      task('d'),
    ];

    test('puts every task in one group when there is no grouping', () => {
      const groups = TreeViewUtils.groupTasks(tasks, GroupingStrategy.None);

      assert.deepStrictEqual([...groups.keys()], ['all']);
      assert.deepStrictEqual(ids(groups.get('all')), ['a', 'b', 'c', 'd']);
    });

    test('groups by status', () => {
      const groups = TreeViewUtils.groupTasks(tasks, GroupingStrategy.ByStatus);

      assert.deepStrictEqual([...groups.keys()], ['devam_ediyor', 'beklemede']);
      assert.deepStrictEqual(ids(groups.get('devam_ediyor')), ['a', 'c']);
      assert.deepStrictEqual(ids(groups.get('beklemede')), ['b', 'd']);
    });

    test('groups by priority', () => {
      const groups = TreeViewUtils.groupTasks(
        [task('a', { oncelik: GorevOncelik.Yuksek }), task('b'), task('c')],
        GroupingStrategy.ByPriority
      );

      assert.deepStrictEqual([...groups.keys()], ['yuksek', 'orta']);
      assert.deepStrictEqual(ids(groups.get('orta')), ['b', 'c']);
    });

    test('groups by project, with a group for tasks without one', () => {
      const groups = TreeViewUtils.groupTasks(tasks, GroupingStrategy.ByProject);

      assert.deepStrictEqual([...groups.keys()], ['p1', 'no-project']);
      assert.deepStrictEqual(ids(groups.get('p1')), ['a', 'c']);
      assert.deepStrictEqual(ids(groups.get('no-project')), ['b', 'd']);
    });

    test('groups by the first tag, with a group for untagged tasks', () => {
      const groups = TreeViewUtils.groupTasks(tasks, GroupingStrategy.ByTag);

      assert.deepStrictEqual([...groups.keys()], ['ui', 'api', 'no-tag']);
      assert.deepStrictEqual(ids(groups.get('no-tag')), ['c', 'd']);
    });

    test('groups by due date bucket', () => {
      const groups = TreeViewUtils.groupTasks(
        [
          task('none'),
          task('overdue', { son_tarih: isoDate(-1) }),
          task('today', { son_tarih: isoDate(0) }),
          task('week', { son_tarih: isoDate(3) }),
          task('later', { son_tarih: isoDate(30) }),
        ],
        GroupingStrategy.ByDueDate
      );

      assert.deepStrictEqual(
        [...groups.keys()],
        ['no-due-date', 'overdue', 'today', 'this-week', 'later']
      );
      groups.forEach((group) => assert.strictEqual(group.length, 1));
    });

    test('does not modify the task list it is given', () => {
      const copy = [...tasks];
      TreeViewUtils.groupTasks(tasks, GroupingStrategy.ByStatus);

      assert.deepStrictEqual(tasks, copy);
    });
  });

  suite('TreeViewUtils.sortTasks', () => {
    test('sorts by title', () => {
      const sorted = TreeViewUtils.sortTasks(
        [
          task('a', { baslik: 'Çömez' }),
          task('b', { baslik: 'Ajax' }),
          task('c', { baslik: 'beta' }),
        ],
        SortingCriteria.Title,
        true
      );

      assert.deepStrictEqual(ids(sorted), ['b', 'c', 'a']);
    });

    test('sorts by priority from low to high, or reversed', () => {
      const tasks = [
        task('high', { oncelik: GorevOncelik.Yuksek }),
        task('low', { oncelik: GorevOncelik.Dusuk }),
        task('mid'),
      ];

      assert.deepStrictEqual(ids(TreeViewUtils.sortTasks(tasks, SortingCriteria.Priority, true)), [
        'low',
        'mid',
        'high',
      ]);
      assert.deepStrictEqual(ids(TreeViewUtils.sortTasks(tasks, SortingCriteria.Priority, false)), [
        'high',
        'mid',
        'low',
      ]);
    });

    test('sorts by status from completed to in progress', () => {
      const tasks = [
        task('doing', { durum: GorevDurum.DevamEdiyor }),
        task('pending'),
        task('done', { durum: GorevDurum.Tamamlandi }),
      ];

      assert.deepStrictEqual(ids(TreeViewUtils.sortTasks(tasks, SortingCriteria.Status, true)), [
        'done',
        'pending',
        'doing',
      ]);
    });

    test('sorts by due date and puts tasks without one last', () => {
      const tasks = [
        task('none'),
        task('soon', { son_tarih: '2026-02-01' }),
        task('late', { son_tarih: '2026-03-01' }),
        task('none2'),
      ];

      assert.deepStrictEqual(ids(TreeViewUtils.sortTasks(tasks, SortingCriteria.DueDate, true)), [
        'soon',
        'late',
        'none',
        'none2',
      ]);
      assert.deepStrictEqual(ids(TreeViewUtils.sortTasks(tasks, SortingCriteria.DueDate, false)), [
        'none',
        'none2',
        'late',
        'soon',
      ]);
    });

    test('sorts by creation date', () => {
      const tasks = [
        task('new', { olusturma_tarihi: '2026-02-02T00:00:00Z' }),
        task('old', { olusturma_tarihi: '2026-01-01T00:00:00Z' }),
      ];

      assert.deepStrictEqual(
        ids(TreeViewUtils.sortTasks(tasks, SortingCriteria.CreatedDate, true)),
        ['old', 'new']
      );
    });

    test('returns a new array in the order given for equal keys', () => {
      const tasks = [task('b'), task('a'), task('c')];

      const sorted = TreeViewUtils.sortTasks(tasks, SortingCriteria.Priority, true);

      assert.notStrictEqual(sorted, tasks);
      assert.deepStrictEqual(ids(sorted), ['b', 'a', 'c']);
    });
  });

  suite('TreeViewUtils.filterTasks', () => {
    const tasks = [
      task('a', {
        durum: GorevDurum.DevamEdiyor,
        oncelik: GorevOncelik.Yuksek,
        proje_id: 'p1',
        etiketler: [{ id: '1', isim: 'ui' }],
        aciklama: 'Polish the button',
      }),
      task('b', { son_tarih: isoDate(-3) }),
      task('c', { son_tarih: isoDate(0), etiketler: [{ id: '2', isim: 'api' }] }),
      task('d', { son_tarih: isoDate(2) }),
      task('e', {
        son_tarih: isoDate(-1),
        durum: GorevDurum.Tamamlandi,
        bagimliliklar: [{ kaynak_id: 'e', hedef_id: 'a' }],
      }),
    ];

    test('matches the search query in the title, description and tags', () => {
      assert.deepStrictEqual(ids(TreeViewUtils.filterTasks(tasks, { searchQuery: 'TASK A' })), [
        'a',
      ]);
      assert.deepStrictEqual(ids(TreeViewUtils.filterTasks(tasks, { searchQuery: 'button' })), [
        'a',
      ]);
      assert.deepStrictEqual(ids(TreeViewUtils.filterTasks(tasks, { searchQuery: 'API' })), ['c']);
    });

    test('filters by status, priority and project', () => {
      assert.deepStrictEqual(ids(TreeViewUtils.filterTasks(tasks, { durum: 'devam_ediyor' })), [
        'a',
      ]);
      assert.deepStrictEqual(ids(TreeViewUtils.filterTasks(tasks, { oncelik: 'yuksek' })), ['a']);
      assert.deepStrictEqual(ids(TreeViewUtils.filterTasks(tasks, { projeId: 'p1' })), ['a']);
    });

    test('filters by tag', () => {
      assert.deepStrictEqual(ids(TreeViewUtils.filterTasks(tasks, { tags: ['ui', 'api'] })), [
        'a',
        'c',
      ]);
      assert.deepStrictEqual(ids(TreeViewUtils.filterTasks(tasks, { hasTag: true })), ['a', 'c']);
    });

    test('filters by due date range', () => {
      const start = new Date(isoDate(-2));
      const end = new Date(isoDate(1));

      assert.deepStrictEqual(
        ids(TreeViewUtils.filterTasks(tasks, { dueDateRange: { start, end } })),
        ['c', 'e']
      );
    });

    test('filters to tasks that are overdue: due before today and not completed', () => {
      assert.deepStrictEqual(ids(TreeViewUtils.filterTasks(tasks, { overdue: true })), ['b']);
    });

    test('a task due today is due today, not overdue', () => {
      assert.deepStrictEqual(ids(TreeViewUtils.filterTasks(tasks, { dueToday: true })), ['c']);
    });

    test('filters to tasks due this week, including today', () => {
      assert.deepStrictEqual(ids(TreeViewUtils.filterTasks(tasks, { dueThisWeek: true })), [
        'c',
        'd',
      ]);
    });

    test('filters to tasks with a dependency', () => {
      assert.deepStrictEqual(ids(TreeViewUtils.filterTasks(tasks, { hasDependency: true })), ['e']);
    });

    test('combines filters', () => {
      assert.deepStrictEqual(
        ids(TreeViewUtils.filterTasks(tasks, { hasTag: true, durum: 'beklemede' })),
        ['c']
      );
      assert.deepStrictEqual(
        ids(TreeViewUtils.filterTasks(tasks, { hasTag: true, durum: 'tamamlandi' })),
        []
      );
    });

    test('returns every task for an empty filter', () => {
      assert.deepStrictEqual(ids(TreeViewUtils.filterTasks(tasks, {})), ['a', 'b', 'c', 'd', 'e']);
    });
  });
});
