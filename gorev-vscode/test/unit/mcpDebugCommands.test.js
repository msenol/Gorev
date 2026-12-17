const assert = require('assert');
const fs = require('fs');
const os = require('os');
const path = require('path');
const vscode = require('vscode');
const TestHelper = require('../utils/testHelper');

const { initializeL10n, t } = require('../../dist/utils/l10n');
const { registerMCPDebugCommands } = require('../../dist/commands/mcpDebugCommands');

const COMMAND_IDS = [
  'gorev.toggleDebugMode',
  'gorev.showDebugLogs',
  'gorev.clearDebugLogs',
  'gorev.testConnection',
];

suite('MCPDebugCommands Test Suite', () => {
  let helper;
  let sandbox;
  let commands;
  let config;
  let values;
  /** The output channels the commands created, the first of which is the debug channel */
  let channels;

  /** The debug output channel, created by the first debug command that writes to it */
  function output() {
    assert.strictEqual(channels.length, 1);
    assert.strictEqual(channels[0].name, 'Gorev Debug');
    return channels[0];
  }

  function written(name, content = 'log') {
    const file = path.join(logDir, name);
    fs.writeFileSync(file, content);
    return file;
  }

  let logDir;

  setup(async () => {
    helper = new TestHelper();
    sandbox = helper.sandbox;
    helper.setupCommonStubs();
    helper.stubExecuteCommand();

    await initializeL10n({ extensionPath: path.resolve(__dirname, '../..') });

    commands = helper.captureCommands();
    logDir = fs.mkdtempSync(path.join(os.tmpdir(), 'gorev-logs-'));
    values = { 'debug.logPath': logDir };
    config = {
      get: sandbox.stub().callsFake((key, fallback) => values[key] ?? fallback),
      update: sandbox.stub().callsFake((key, value) => {
        values[key] = value;
        return Promise.resolve();
      }),
    };
    sandbox.stub(vscode.workspace, 'getConfiguration').returns(config);
    channels = helper.fakeOutputChannels();
    registerMCPDebugCommands(helper.createMockContext());
  });

  teardown(() => {
    helper.cleanup();
    fs.rmSync(logDir, { recursive: true, force: true });
  });

  suite('registration', () => {
    test('creates its output channel only once a command writes to it', async () => {
      assert.strictEqual(channels.length, 0);

      helper.stubs.showQuickPick.onFirstCall().resolves(undefined);
      await commands.get('gorev.showDebugLogs')();
      assert.strictEqual(channels.length, 0);

      await commands.get('gorev.testConnection')();
      assert.strictEqual(channels.length, 1);
    });

    test('registers the debug commands', () => {
      assert.deepStrictEqual([...commands.keys()].sort(), COMMAND_IDS.slice().sort());
    });
  });

  suite('toggleDebugMode', () => {
    test('enables the debug mode and describes the configuration', async () => {
      await commands.get('gorev.toggleDebugMode')();

      assert.deepStrictEqual(config.update.args, [
        ['debug.useWrapper', true, vscode.ConfigurationTarget.Workspace],
      ]);
      assert.deepStrictEqual(helper.stubs.showInformationMessage.args, [
        [t('mcpDebug.toggleMessage', t('mcpDebug.enabled'))],
      ]);
      assert(output().lines.includes(`Debug logs will be written to: ${logDir}`));
    });

    test('disables the debug mode', async () => {
      values['debug.useWrapper'] = true;

      await commands.get('gorev.toggleDebugMode')();

      assert.strictEqual(config.update.args[0][1], false);
      assert.deepStrictEqual(helper.stubs.showInformationMessage.args, [
        [t('mcpDebug.toggleMessage', t('mcpDebug.disabled'))],
      ]);
      assert.strictEqual(channels.length, 0);
    });
  });

  suite('showDebugLogs', () => {
    test('offers the debug logs, newest first, and opens the chosen one', async () => {
      written('mcp-session-2026.log', '12345');
      written('stdin-2.log', 'ab');
      written('stdout-1.log', 'abc');
      written('notes.txt', 'not a log');
      const offered = helper.pickQuickPick(0, 1);

      await commands.get('gorev.showDebugLogs')();

      assert.deepStrictEqual(
        offered[0].map((item) => [item.label, item.description, item.detail]),
        [
          ['stdout-1.log', t('mcpDebug.outputMessages'), t('mcpDebug.bytes', '3')],
          ['stdin-2.log', t('mcpDebug.inputMessages'), t('mcpDebug.bytes', '2')],
          ['mcp-session-2026.log', t('mcpDebug.mainDebugLog'), t('mcpDebug.bytes', '5')],
        ]
      );
      assert.deepStrictEqual(helper.stubs.executeCommand.args, [
        ['vscode.open', vscode.Uri.file(path.join(logDir, 'stdin-2.log'))],
      ]);
    });

    test('tells when there is no debug log', async () => {
      written('notes.txt');

      await commands.get('gorev.showDebugLogs')();

      assert.deepStrictEqual(helper.stubs.showInformationMessage.args, [
        [t('mcpDebug.noLogsFound')],
      ]);
      assert(helper.stubs.showQuickPick.notCalled);
    });

    test('reports a log directory that cannot be read', async () => {
      values['debug.logPath'] = path.join(logDir, 'missing');

      await commands.get('gorev.showDebugLogs')();

      assert(helper.stubs.showErrorMessage.args[0][0].startsWith(t('mcpDebug.readLogsFailed', '')));
    });
  });

  suite('clearDebugLogs', () => {
    test('deletes the debug logs when confirmed and keeps the other files', async () => {
      written('mcp-session-1.log');
      written('stdin-1.log');
      written('stdout-1.log');
      written('trace.log');
      written('notes.txt');
      helper.stubs.showWarningMessage.onFirstCall().resolves(t('mcpDebug.yes'));

      await commands.get('gorev.clearDebugLogs')();

      assert.deepStrictEqual(fs.readdirSync(logDir), ['notes.txt']);
      assert.deepStrictEqual(helper.stubs.showInformationMessage.args, [
        [t('mcpDebug.clearedLogs', '4')],
      ]);
    });

    test('keeps the logs when declined', async () => {
      written('mcp-session-1.log');
      helper.stubs.showWarningMessage.onFirstCall().resolves(t('mcpDebug.no'));

      await commands.get('gorev.clearDebugLogs')();

      assert.deepStrictEqual(fs.readdirSync(logDir), ['mcp-session-1.log']);
      assert(helper.stubs.showInformationMessage.notCalled);
    });

    test('reports a log directory that cannot be read', async () => {
      values['debug.logPath'] = path.join(logDir, 'missing');
      helper.stubs.showWarningMessage.onFirstCall().resolves(t('mcpDebug.yes'));

      await commands.get('gorev.clearDebugLogs')();

      assert(
        helper.stubs.showErrorMessage.args[0][0].startsWith(t('mcpDebug.clearLogsFailed', ''))
      );
    });
  });

  suite('testConnection', () => {
    test('asks for the server path when none is configured', async () => {
      await commands.get('gorev.testConnection')();

      assert(output().show.calledOnce);
      assert.strictEqual(output().lines.length, 3);
      assert.strictEqual(output().lines[0], t('mcpDebug.testingConnection'));
      assert(output().lines[1].startsWith('Time: '));
      assert.strictEqual(output().lines[2], t('mcpDebug.noServerPath'));
      assert.deepStrictEqual(helper.stubs.showErrorMessage.args, [
        [t('mcpDebug.configureServerPath')],
      ]);
    });

    test('reports a server that does not exist', async () => {
      values['serverPath'] = path.join(logDir, 'missing-gorev');

      await commands.get('gorev.testConnection')();

      assert.deepStrictEqual(output().lines.slice(2), [
        t('mcpDebug.serverPath', path.join(logDir, 'missing-gorev')),
        t('mcpDebug.serverNotFound'),
      ]);
      assert.deepStrictEqual(helper.stubs.showErrorMessage.args, [
        [t('mcpDebug.serverNotFoundAt', path.join(logDir, 'missing-gorev'))],
      ]);
    });

    test('sends an initialize request to the server and reports its answer', async () => {
      const server = path.join(logDir, 'gorev-server.sh');
      fs.writeFileSync(
        server,
        '#!/bin/sh\nread line\nprintf \'%s\' \'{"jsonrpc":"2.0","id":1}\'\n'
      );
      fs.chmodSync(server, 0o755);
      values['serverPath'] = server;

      await commands.get('gorev.testConnection')();

      assert.deepStrictEqual(output().lines.slice(2), [
        t('mcpDebug.serverPath', server),
        t('mcpDebug.serverExecutable'),
        t('mcpDebug.serverResponded'),
        t('mcpDebug.responsePreview', '{"jsonrpc":"2.0","id":1}'),
        t('mcpDebug.testComplete'),
      ]);
    });
  });
});
