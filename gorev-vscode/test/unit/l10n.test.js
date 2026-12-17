const assert = require('assert');
const path = require('path');
const { initializeL10n, t, getCurrentLocale } = require('../../dist/utils/l10n');

// The test host runs in English, so the English bundle is what t() reads
const ENGLISH_BUNDLE = require('../../l10n/bundle.l10n.json');

suite('L10n Test Suite', () => {
  setup(async () => {
    await initializeL10n({ extensionPath: path.resolve(__dirname, '../..') });
  });

  test('translates a key from the bundle', () => {
    assert.strictEqual(getCurrentLocale(), 'en');
    assert.strictEqual(t('common.cancel'), ENGLISH_BUNDLE['common.cancel']);
  });

  test('returns the key when the bundle has no text for it', () => {
    assert.strictEqual(t('no.such.key'), 'no.such.key');
  });

  test('replaces a positional placeholder', () => {
    assert.strictEqual(t('statusBar.tasksCount', 3), '3 tasks');
    assert.strictEqual(t('progress.loadingTasks', 1, 4), 'Loading tasks (1 of 4)');
  });

  test('replaces a named placeholder', () => {
    assert.strictEqual(
      t('error.importFailed', { error: 'database is locked' }),
      'Import failed: database is locked'
    );
  });

  test('replaces several named placeholders', () => {
    assert.strictEqual(
      t('import.success', { tasks: 4, projects: 1 }),
      'Import completed successfully!\nImported: 4 tasks, 1 projects'
    );
  });

  test('takes the first value of an object given to a positional placeholder', () => {
    assert.strictEqual(t('statusBar.tasksCount', { count: 7 }), '7 tasks');
    assert.strictEqual(t('statusBar.tasksCount', {}), '{0} tasks');
  });

  test('leaves a placeholder that has no value', () => {
    assert.strictEqual(t('error.importFailed'), 'Import failed: {error}');
    assert.strictEqual(t('error.importFailed', { path: '/tmp' }), 'Import failed: {error}');
  });
});
