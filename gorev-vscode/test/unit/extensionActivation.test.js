const assert = require('assert');
const vscode = require('vscode');

// The public surface of the activation: what a user sees in VS Code,
// whatever file the host loaded as the entry point. The packaged
// extension is one bundle (see the bundle script in package.json);
// these tests hold for the bundle and for the compiled sources alike,
// because they read the host, not the modules.
suite('Extension activation (public API)', () => {
  test('the extension is active', () => {
    const extension = vscode.extensions.getExtension('mehmetsenol.gorev-vscode');
    assert(extension && extension.isActive);
  });

  test('the gorev commands are registered', async () => {
    const commands = await vscode.commands.getCommands(true);
    for (const id of ['gorev.createTask', 'gorev.refreshTasks', 'gorev.createProject', 'gorev.showSummary']) {
      assert(commands.includes(id), id);
    }
  });
});
