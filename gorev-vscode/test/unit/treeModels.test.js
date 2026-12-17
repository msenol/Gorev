const assert = require('assert');
const TestHelper = require('../utils/testHelper');
const {
  TreeViewUtils,
  GroupingStrategy,
  SortingCriteria,
  TreeItemType,
} = require('../../dist/models/treeModels');
const { GorevDurum, GorevOncelik } = require('../../dist/models/common');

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
      TestHelper.gorev('a', {
        durum: GorevDurum.DevamEdiyor,
        proje_id: 'p1',
        etiketler: [{ isim: 'ui' }],
      }),
      TestHelper.gorev('b', { durum: GorevDurum.Beklemede, etiketler: [{ isim: 'api' }] }),
      TestHelper.gorev('c', { durum: GorevDurum.DevamEdiyor, proje_id: 'p1' }),
      TestHelper.gorev('d'),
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
        [
          TestHelper.gorev('a', { oncelik: GorevOncelik.Yuksek }),
          TestHelper.gorev('b'),
          TestHelper.gorev('c'),
        ],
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
          TestHelper.gorev('none'),
          TestHelper.gorev('overdue', { son_tarih: TestHelper.isoDate(-1) }),
          TestHelper.gorev('today', { son_tarih: TestHelper.isoDate(0) }),
          TestHelper.gorev('week', { son_tarih: TestHelper.isoDate(3) }),
          TestHelper.gorev('later', { son_tarih: TestHelper.isoDate(30) }),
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
          TestHelper.gorev('a', { baslik: 'Çömez' }),
          TestHelper.gorev('b', { baslik: 'Ajax' }),
          TestHelper.gorev('c', { baslik: 'beta' }),
        ],
        SortingCriteria.Title,
        true
      );

      assert.deepStrictEqual(ids(sorted), ['b', 'c', 'a']);
    });

    test('sorts by priority from low to high, or reversed', () => {
      const tasks = [
        TestHelper.gorev('high', { oncelik: GorevOncelik.Yuksek }),
        TestHelper.gorev('low', { oncelik: GorevOncelik.Dusuk }),
        TestHelper.gorev('mid'),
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
        TestHelper.gorev('doing', { durum: GorevDurum.DevamEdiyor }),
        TestHelper.gorev('pending'),
        TestHelper.gorev('done', { durum: GorevDurum.Tamamlandi }),
      ];

      assert.deepStrictEqual(ids(TreeViewUtils.sortTasks(tasks, SortingCriteria.Status, true)), [
        'done',
        'pending',
        'doing',
      ]);
    });

    test('sorts by due date and puts tasks without one last', () => {
      const tasks = [
        TestHelper.gorev('none'),
        TestHelper.gorev('soon', { son_tarih: '2026-02-01' }),
        TestHelper.gorev('late', { son_tarih: '2026-03-01' }),
        TestHelper.gorev('none2'),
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
        TestHelper.gorev('new', { olusturma_tarihi: '2026-02-02T00:00:00Z' }),
        TestHelper.gorev('old', { olusturma_tarihi: '2026-01-01T00:00:00Z' }),
      ];

      assert.deepStrictEqual(
        ids(TreeViewUtils.sortTasks(tasks, SortingCriteria.CreatedDate, true)),
        ['old', 'new']
      );
    });

    test('returns a new array in the order given for equal keys', () => {
      const tasks = [TestHelper.gorev('b'), TestHelper.gorev('a'), TestHelper.gorev('c')];

      const sorted = TreeViewUtils.sortTasks(tasks, SortingCriteria.Priority, true);

      assert.notStrictEqual(sorted, tasks);
      assert.deepStrictEqual(ids(sorted), ['b', 'a', 'c']);
    });
  });

  suite('TreeViewUtils.filterTasks', () => {
    const tasks = [
      TestHelper.gorev('a', {
        durum: GorevDurum.DevamEdiyor,
        oncelik: GorevOncelik.Yuksek,
        proje_id: 'p1',
        etiketler: [{ id: '1', isim: 'ui' }],
        aciklama: 'Polish the button',
      }),
      TestHelper.gorev('b', { son_tarih: TestHelper.isoDate(-3) }),
      TestHelper.gorev('c', {
        son_tarih: TestHelper.isoDate(0),
        etiketler: [{ id: '2', isim: 'api' }],
      }),
      TestHelper.gorev('d', { son_tarih: TestHelper.isoDate(2) }),
      TestHelper.gorev('e', {
        son_tarih: TestHelper.isoDate(-1),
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
      const start = new Date(TestHelper.isoDate(-2));
      const end = new Date(TestHelper.isoDate(1));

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
