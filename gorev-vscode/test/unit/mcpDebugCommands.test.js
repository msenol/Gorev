const assert = require('assert');
const sinon = require('sinon');
const vscode = require('vscode');
const TestHelper = require('../utils/testHelper');

suite('MCPDebugCommands Test Suite', () => {
  let helper;
  let sandbox;
  let mockContext;

  setup(() => {
    helper = new TestHelper();
    sandbox = helper.sandbox;
    mockContext = helper.createMockContext();
  });

  teardown(() => {
    helper.cleanup();
  });

  test('should handle MCP debug commands', () => {
    assert(require('../../dist/commands/mcpDebugCommands'));
  });
});
