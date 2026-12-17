const assert = require('assert');
const { COMMANDS, VIEWS, COLORS } = require('../../dist/utils/constants');
const packageJson = require('../../package.json');

const contributes = packageJson.contributes;

function referencedCommands() {
  const references = [...Object.values(contributes.menus).flat(), ...contributes.keybindings];
  return [...new Set(references.map((entry) => entry.command.split('$')[0]))];
}

suite('Constants Test Suite', () => {
  suite('COMMANDS', () => {
    test('every command id is unique and belongs to the extension', () => {
      const ids = Object.values(COMMANDS);

      assert.strictEqual(new Set(ids).size, ids.length);
      ids.forEach((id) => assert(id.startsWith('gorev.'), `${id} is not a gorev command`));
    });

    test('every command the menus and keybindings refer to is declared in the manifest', () => {
      const declared = contributes.commands.map((command) => command.command);

      referencedCommands().forEach((id) => assert(declared.includes(id), `${id} is not declared`));
    });
  });

  suite('VIEWS', () => {
    test('are the views the manifest contributes', () => {
      const declared = contributes.views.gorev.map((view) => view.id).sort();

      assert.deepStrictEqual([...new Set(Object.values(VIEWS))].sort(), declared);
    });
  });

  suite('COLORS', () => {
    test('are the colors the manifest contributes', () => {
      const declared = contributes.colors.map((color) => color.id).sort();

      assert.deepStrictEqual([...new Set(Object.values(COLORS))].sort(), declared);
    });
  });
});
