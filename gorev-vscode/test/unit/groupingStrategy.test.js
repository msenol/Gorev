const assert = require('assert');
const vscode = require('vscode');
const TestHelper = require('../utils/testHelper');
const { GroupingStrategyProvider } = require('../../dist/providers/groupingStrategy');
const { GroupingStrategy } = require('../../dist/models/treeModels');
const { GorevOncelik } = require('../../dist/models/common');
const { COLORS, ICONS } = require('../../dist/utils/constants');

const ENGLISH = TestHelper.ENGLISH;

function iconName(icon) {
  return icon.id;
}

function iconColor(icon) {
  return icon.color && icon.color.id;
}

function sorted(provider, keys, strategy) {
  return [...keys].sort((a, b) => provider.compareGroups(a, b, strategy));
}

suite('GroupingStrategy Test Suite', () => {
  const provider = GroupingStrategyProvider;

  suite('getGroupLabel', () => {
    test('names the status groups', () => {
      assert.strictEqual(
        provider.getGroupLabel('beklemede', GroupingStrategy.ByStatus),
        ENGLISH['status.pending']
      );
      assert.strictEqual(
        provider.getGroupLabel('devam_ediyor', GroupingStrategy.ByStatus),
        ENGLISH['status.inProgress']
      );
      assert.strictEqual(
        provider.getGroupLabel('tamamlandi', GroupingStrategy.ByStatus),
        ENGLISH['status.completed']
      );
    });

    test('names the priority groups', () => {
      assert.strictEqual(
        provider.getGroupLabel('yuksek', GroupingStrategy.ByPriority),
        ENGLISH['grouping.highPriority']
      );
      assert.strictEqual(
        provider.getGroupLabel('orta', GroupingStrategy.ByPriority),
        ENGLISH['grouping.mediumPriority']
      );
      assert.strictEqual(
        provider.getGroupLabel('dusuk', GroupingStrategy.ByPriority),
        ENGLISH['grouping.lowPriority']
      );
    });

    test('names the due date groups', () => {
      const labels = {
        overdue: ENGLISH['grouping.overdue'],
        today: ENGLISH['grouping.today'],
        'this-week': ENGLISH['grouping.thisWeek'],
        later: ENGLISH['grouping.later'],
        'no-due-date': ENGLISH['grouping.noDueDate'],
      };

      Object.entries(labels).forEach(([key, label]) =>
        assert.strictEqual(provider.getGroupLabel(key, GroupingStrategy.ByDueDate), label)
      );
    });

    test('names tag and project groups after the tag or project', () => {
      assert.strictEqual(provider.getGroupLabel('ui', GroupingStrategy.ByTag), '#ui');
      assert.strictEqual(
        provider.getGroupLabel('no-tag', GroupingStrategy.ByTag),
        ENGLISH['grouping.noTag']
      );
      assert.strictEqual(provider.getGroupLabel('p1', GroupingStrategy.ByProject), 'p1');
      assert.strictEqual(
        provider.getGroupLabel('no-project', GroupingStrategy.ByProject),
        ENGLISH['grouping.noProject']
      );
    });

    test('calls an ungrouped list all tasks and passes unknown keys through', () => {
      assert.strictEqual(
        provider.getGroupLabel('all', GroupingStrategy.None),
        ENGLISH['grouping.allTasks']
      );
      assert.strictEqual(provider.getGroupLabel('other', GroupingStrategy.ByStatus), 'other');
    });
  });

  suite('getGroupIcon', () => {
    test('uses the status icons of the constants', () => {
      assert.strictEqual(
        iconName(provider.getGroupIcon('beklemede', GroupingStrategy.ByStatus)),
        ICONS.TASK_PENDING
      );
      assert.strictEqual(
        iconName(provider.getGroupIcon('devam_ediyor', GroupingStrategy.ByStatus)),
        ICONS.TASK_IN_PROGRESS
      );
      assert.strictEqual(
        iconName(provider.getGroupIcon('tamamlandi', GroupingStrategy.ByStatus)),
        ICONS.TASK_COMPLETED
      );
      assert.strictEqual(
        iconName(provider.getGroupIcon('odd', GroupingStrategy.ByStatus)),
        'question'
      );
    });

    test('colors the priority icons with the priority colors of the theme', () => {
      assert.strictEqual(
        iconName(provider.getGroupIcon('yuksek', GroupingStrategy.ByPriority)),
        'flame'
      );
      assert.strictEqual(
        iconColor(provider.getGroupIcon('yuksek', GroupingStrategy.ByPriority)),
        COLORS.HIGH_PRIORITY
      );
      assert.strictEqual(
        iconColor(provider.getGroupIcon('orta', GroupingStrategy.ByPriority)),
        COLORS.MEDIUM_PRIORITY
      );
      assert.strictEqual(
        iconColor(provider.getGroupIcon('dusuk', GroupingStrategy.ByPriority)),
        COLORS.LOW_PRIORITY
      );
      assert.strictEqual(
        iconColor(provider.getGroupIcon('odd', GroupingStrategy.ByPriority)),
        undefined
      );
    });

    test('marks overdue and today groups with the theme error and warning colors', () => {
      assert.strictEqual(
        iconColor(provider.getGroupIcon('overdue', GroupingStrategy.ByDueDate)),
        'errorForeground'
      );
      assert.strictEqual(
        iconColor(provider.getGroupIcon('today', GroupingStrategy.ByDueDate)),
        'warningForeground'
      );
      assert.strictEqual(
        iconName(provider.getGroupIcon('later', GroupingStrategy.ByDueDate)),
        'calendar-clock'
      );
      assert.strictEqual(
        iconName(provider.getGroupIcon('no-due-date', GroupingStrategy.ByDueDate)),
        'calendar-remove'
      );
    });

    test('uses generic icons for tags, projects and the ungrouped list', () => {
      assert.strictEqual(iconName(provider.getGroupIcon('ui', GroupingStrategy.ByTag)), 'tag');
      assert.strictEqual(
        iconName(provider.getGroupIcon('p1', GroupingStrategy.ByProject)),
        'folder'
      );
      assert.strictEqual(
        iconName(provider.getGroupIcon('all', GroupingStrategy.None)),
        'list-unordered'
      );
    });
  });

  suite('getGroupDescription', () => {
    test('counts the tasks and flags the due date buckets', () => {
      assert.strictEqual(provider.getGroupDescription('beklemede', 3, 0), '3 tasks');
      assert.strictEqual(provider.getGroupDescription('overdue', 2, 0), '2 tasks • Overdue!');
      assert.strictEqual(provider.getGroupDescription('today', 1, 0), '1 tasks • Today');
      assert.strictEqual(provider.getGroupDescription('this-week', 4, 0), '4 tasks • This week');
    });

    test('counts the tasks once: completed out of total while part is done, the total otherwise', () => {
      assert.strictEqual(provider.getGroupDescription('beklemede', 5, 2), '2/5 tasks');
      assert.strictEqual(provider.getGroupDescription('overdue', 4, 1), '1/4 tasks • Overdue!');
      assert.strictEqual(provider.getGroupDescription('overdue', 4, 4), '4 tasks • Overdue!');
    });
  });

  test('the group icons are theme icons', () => {
    assert(provider.getGroupIcon('today', GroupingStrategy.ByDueDate) instanceof vscode.ThemeIcon);
  });
});
