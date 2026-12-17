const assert = require('assert');
const fs = require('fs');
const os = require('os');
const path = require('path');
const vscode = require('vscode');
const TestHelper = require('../utils/testHelper');
const { getDebugConfig, showDebugInfo } = require('../../dist/debug/debugConfig');

suite('DebugConfig Test Suite', () => {
  let helper;
  let sandbox;

  setup(() => {
    helper = new TestHelper();
    sandbox = helper.sandbox;
  });

  teardown(async () => {
    const config = vscode.workspace.getConfiguration('gorev');
    await config.update('debug.useWrapper', undefined, vscode.ConfigurationTarget.Global);
    await config.update('debug.logPath', undefined, vscode.ConfigurationTarget.Global);
    helper.cleanup();
  });

  suite('getDebugConfig', () => {
    test('returns the defaults of the gorev.debug settings', () => {
      assert.deepStrictEqual(getDebugConfig(), {
        useDebugWrapper: false,
        debugLogPath: '/tmp/gorev-debug',
        serverTimeout: 30000,
      });
    });

    test('returns the configured values', async () => {
      const config = vscode.workspace.getConfiguration('gorev');
      await config.update('debug.useWrapper', true, vscode.ConfigurationTarget.Global);
      await config.update('debug.logPath', '/tmp/other', vscode.ConfigurationTarget.Global);

      assert.deepStrictEqual(getDebugConfig(), {
        useDebugWrapper: true,
        debugLogPath: '/tmp/other',
        serverTimeout: 30000,
      });
    });
  });

  suite('showDebugInfo', () => {
    test('says nothing while the debug wrapper is off', () => {
      const channel = { appendLine: sandbox.stub() };

      showDebugInfo(channel);

      assert(channel.appendLine.notCalled);
    });

    test('describes the configuration and opens the latest session log', async () => {
      const logDir = fs.mkdtempSync(path.join(os.tmpdir(), 'gorev-debug-'));
      ['mcp-session-1.log', 'mcp-session-3.log', 'mcp-session-2.log', 'other.log'].forEach((name) =>
        fs.writeFileSync(path.join(logDir, name), '')
      );
      const config = vscode.workspace.getConfiguration('gorev');
      await config.update('debug.useWrapper', true, vscode.ConfigurationTarget.Global);
      await config.update('debug.logPath', logDir, vscode.ConfigurationTarget.Global);
      helper.setupCommonStubs();
      const open = sandbox.stub(vscode.commands, 'executeCommand').resolves();
      const channel = { appendLine: sandbox.stub() };

      try {
        showDebugInfo(channel);
      } finally {
        fs.rmSync(logDir, { recursive: true, force: true });
      }

      const lines = channel.appendLine.args.map(([line]) => line);
      assert.deepStrictEqual(lines, [
        '=== Debug Mode Enabled ===',
        `Debug logs will be written to: ${logDir}`,
        'Server timeout: 30000ms',
        '',
        `Latest debug log: ${path.join(logDir, 'mcp-session-3.log')}`,
      ]);
      assert(open.calledOnce);
      assert.strictEqual(open.firstCall.args[0], 'vscode.open');
      assert.strictEqual(open.firstCall.args[1].fsPath, path.join(logDir, 'mcp-session-3.log'));
    });

    test('describes the configuration without a log when the directory does not exist', async () => {
      const config = vscode.workspace.getConfiguration('gorev');
      await config.update('debug.useWrapper', true, vscode.ConfigurationTarget.Global);
      await config.update(
        'debug.logPath',
        path.join(os.tmpdir(), 'gorev-no-such-dir'),
        vscode.ConfigurationTarget.Global
      );
      const channel = { appendLine: sandbox.stub() };

      showDebugInfo(channel);

      assert.strictEqual(channel.appendLine.callCount, 4);
    });
  });
});
