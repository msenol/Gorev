const assert = require('assert');
const fs = require('fs');
const path = require('path');
const ts = require('typescript');
const { initializeL10n, t } = require('../../dist/utils/l10n');

const ROOT = path.resolve(__dirname, '../..');

// The test host runs in English, so the English bundle is what t() reads
const ENGLISH_BUNDLE = require('../../l10n/bundle.l10n.json');
const TURKISH_BUNDLE = require('../../l10n/bundle.l10n.tr.json');

/** The TypeScript sources of the extension, as [file, text], read once */
let cachedSources;
function sources() {
  if (cachedSources) {
    return cachedSources;
  }
  const found = [];
  const walk = (dir) =>
    fs.readdirSync(dir, { withFileTypes: true }).forEach((entry) => {
      const full = path.join(dir, entry.name);
      if (entry.isDirectory()) {
        walk(full);
      } else if (entry.name.endsWith('.ts')) {
        found.push([full, fs.readFileSync(full, 'utf8')]);
      }
    });
  walk(path.join(ROOT, 'src'));
  cachedSources = found;
  return found;
}

/** The sources with the webview scripts of media/ among them */
function sourcesWithMedia() {
  const media = fs
    .readdirSync(path.join(ROOT, 'media'))
    .filter((name) => name.endsWith('.js'))
    .map((name) => {
      const full = path.join(ROOT, 'media', name);
      return [full, fs.readFileSync(full, 'utf8')];
    });
  return sources().concat(media);
}

const NOTIFICATIONS = new Set(['showInformationMessage', 'showErrorMessage', 'showWarningMessage']);
const PICKS = new Set(['showQuickPick', 'showInputBox', 'createQuickPick', 'createInputBox']);
const TEXT_PROPERTIES = new Set([
  'label',
  'description',
  'placeHolder',
  'placeholder',
  'prompt',
  'title',
  'tooltip',
]);

/** The literal text of a string or template literal; undefined for anything else */
function literalText(node) {
  if (ts.isStringLiteral(node) || ts.isNoSubstitutionTemplateLiteral(node)) return node.text;
  if (ts.isTemplateExpression(node)) {
    return [node.head.text, ...node.templateSpans.map((span) => span.literal.text)].join(' ');
  }
  return undefined;
}

/** Whether a literal shows words to the user: a codicon, a number, a date or a url alone does not */
function showsWords(text) {
  const plain = text.replace(/\$\([^)]*\)/g, ' ').trim();
  if (!plain || !/[a-z]/i.test(plain)) return false;
  return !/^(https?:\/\/\S+|\d[\d./:-]*\d|\d)$/.test(plain);
}

/** Whether an expression adds something to a translated text in code: t('...') + ... */
function concatenatesTranslation(node) {
  if (!ts.isBinaryExpression(node) || node.operatorToken.kind !== ts.SyntaxKind.PlusToken) {
    return false;
  }
  return [node.left, node.right].some(
    (side) =>
      (ts.isCallExpression(side) &&
        ts.isIdentifier(side.expression) &&
        side.expression.text === 't') ||
      concatenatesTranslation(side)
  );
}

/**
 * The places in a source where a notification or a quick pick shows a literal:
 * a message or a button that is a literal with words, a text property of an
 * item or an option that is one, or a translation with text added in code.
 * Returns [line, what].
 */
function literalTexts(file, text) {
  const found = [];
  const source = ts.createSourceFile(file, text, ts.ScriptTarget.Latest, true);
  const report = (node, what) => [
    source.getLineAndCharacterOfPosition(node.getStart()).line + 1,
    what,
  ];

  /** The object literals among the nodes, down into arrow functions */
  function objects(nodes, depth = 0) {
    const foundObjects = [];
    if (depth > 6) return foundObjects;
    nodes.forEach((node) => {
      if (node === undefined) return; // forEachChild hands out optional tokens as undefined
      if (ts.isObjectLiteralExpression(node)) foundObjects.push(node);
      if (ts.isArrowFunction(node) || ts.isParenthesizedExpression(node)) {
        foundObjects.push(...objects([node.body], depth + 1));
      } else {
        foundObjects.push(...objects(node.getChildren(source), depth + 1));
      }
    });
    return foundObjects;
  }

  function visit(node) {
    if (node === undefined) return;
    if (ts.isCallExpression(node) && ts.isPropertyAccessExpression(node.expression)) {
      const name = node.expression.name.text;
      if (NOTIFICATIONS.has(name)) {
        node.arguments.forEach((argument) => {
          const literal = literalText(argument);
          if (literal !== undefined && showsWords(literal)) report(argument, `${name}: ${literal}`);
          if (concatenatesTranslation(argument)) {
            report(argument, `${name}: a translation with text added in code`);
          }
        });
      }
      if (PICKS.has(name)) {
        objects(node.arguments).forEach((object) =>
          object.properties.forEach((property) => {
            if (
              ts.isPropertyAssignment(property) &&
              ts.isIdentifier(property.name) &&
              TEXT_PROPERTIES.has(property.name.text)
            ) {
              const literal = literalText(property.initializer);
              if (literal !== undefined && showsWords(literal)) {
                report(property.initializer, `${name} ${property.name.text}: ${literal}`);
              }
            }
          })
        );
      }
    }
    // A text given to a quick pick after it was created: pick.placeholder = '...'
    if (
      ts.isBinaryExpression(node) &&
      node.operatorToken.kind === ts.SyntaxKind.EqualsToken &&
      ts.isPropertyAccessExpression(node.left) &&
      TEXT_PROPERTIES.has(node.left.name.text)
    ) {
      const literal = literalText(node.right);
      if (literal !== undefined && showsWords(literal)) {
        report(node.right, `${node.left.name.text} = ${literal}`);
      }
    }
    ts.forEachChild(node, visit);
  }

  visit(source);
  return found;
}

/** The sorted placeholders of a text */
function placeholders(text) {
  return (text.match(/\{\w+\}/g) || []).sort();
}

/** Whether a bundle key is the singular form of another key */
function isSingular(key) {
  return key.endsWith('.one');
}

/** The key a singular form is the singular of */
function baseKey(key) {
  return key.slice(0, -'.one'.length);
}

suite('L10n Test Suite', () => {
  setup(async () => {
    await initializeL10n({ extensionPath: ROOT });
  });

  test('translates a key from the bundle', () => {
    assert.strictEqual(t('common.cancel'), ENGLISH_BUNDLE['common.cancel']);
  });

  test('returns the key when the bundle has no text for it', () => {
    assert.strictEqual(t('no.such.key'), 'no.such.key');
  });

  test('replaces a positional placeholder', () => {
    assert.strictEqual(t('grouping.taskCount', 3), '3 tasks');
    assert.strictEqual(t('bulk.updatedTasks', 2, 'Done'), 'Updated 2 tasks to Done');
  });

  test('a count of one reads singular, every other count plural', () => {
    assert.strictEqual(t('grouping.taskCount', 1), '1 task');
    assert.strictEqual(t('grouping.taskCount', 2), '2 tasks');
    assert.strictEqual(t('grouping.taskCount', 0), '0 tasks');
    assert.strictEqual(t('statusBar.taskCount', '1', ''), '$(checklist) Gorev: 1 task');
    assert.strictEqual(
      t('statusBar.taskCount', '3', ' in X'),
      '$(checklist) Gorev: 3 tasks in X'
    );
    assert.strictEqual(t('taskDetail.minutesAgo', 1), '1 minute ago');
    assert.strictEqual(t('taskDetail.minutesAgo', 2), '2 minutes ago');
    assert.strictEqual(
      t('selectAll.currentlySelected', { count: '1' }),
      '1 task selected'
    );
    assert.strictEqual(
      t('selectAll.currentlySelected', { count: '5' }),
      '5 tasks selected'
    );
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
    assert.strictEqual(t('grouping.taskCount', { count: 7 }), '7 tasks');
    assert.strictEqual(t('grouping.taskCount', {}), '{0} tasks');
  });

  test('leaves a placeholder that has no value', () => {
    assert.strictEqual(t('error.importFailed'), 'Import failed: {error}');
    assert.strictEqual(t('error.importFailed', { path: '/tmp' }), 'Import failed: {error}');
  });

  test('every key the extension uses is in the English and the Turkish bundle', () => {
    const used = new Set();
    sources().forEach(([, text]) => {
      for (const match of text.matchAll(/\bt\(\s*'([^']+)'/g)) {
        used.add(match[1]);
      }
    });

    const missing = [...used].filter((key) => !(key in ENGLISH_BUNDLE));
    assert(used.size > 0);
    assert.deepStrictEqual(missing, []);
    // The Turkish bundle holds every key of the English one but its
    // singular forms: Turkish has no plural, so it needs no `.one` keys
    assert.deepStrictEqual(
      Object.keys(TURKISH_BUNDLE).sort(),
      Object.keys(ENGLISH_BUNDLE)
        .filter((key) => !isSingular(key))
        .sort()
    );
    // And every singular form belongs to a key of the English bundle
    const orphanSingular = Object.keys(ENGLISH_BUNDLE)
      .filter(isSingular)
      .filter((key) => !(baseKey(key) in ENGLISH_BUNDLE));
    assert.deepStrictEqual(orphanSingular, []);
  });

  test('every key of the bundles is named in the sources', () => {
    // A key is named when its literal stands in a source of the extension
    // or in a webview script. The singular forms are the exception: the
    // manager addresses them as their base key with a `.one` suffix, so
    // no source names them.
    const haystack = sourcesWithMedia()
      .map(([, text]) => text)
      .join('\n');
    const unnamed = Object.keys(ENGLISH_BUNDLE).filter(
      (key) => !isSingular(key) && !haystack.includes(key)
    );
    assert.deepStrictEqual(unnamed, []);
  });

  test('both bundles give every key the same placeholders', () => {
    const differing = Object.keys(TURKISH_BUNDLE).filter(
      (key) => placeholders(ENGLISH_BUNDLE[key]).join() !== placeholders(TURKISH_BUNDLE[key]).join()
    );
    assert.deepStrictEqual(differing, []);
    // A singular form takes the placeholders of the form it is singular for
    const differingSingular = Object.keys(ENGLISH_BUNDLE)
      .filter(isSingular)
      .filter(
        (key) =>
          placeholders(ENGLISH_BUNDLE[key]).join() !==
          placeholders(ENGLISH_BUNDLE[baseKey(key)]).join()
      );
    assert.deepStrictEqual(differingSingular, []);
  });

  test('no notification or quick pick shows a literal', () => {
    const shown = sources().flatMap(([file, text]) =>
      literalTexts(file, text).map(([line, what]) => `${path.relative(ROOT, file)}:${line} ${what}`)
    );
    assert.deepStrictEqual(shown, []);
  });
});
