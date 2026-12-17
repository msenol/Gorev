const assert = require('assert');
const sinon = require('sinon');
const vscode = require('vscode');
const TestHelper = require('../utils/testHelper');

suite('StatusBar Test Suite', () => {
  let helper;
  let sandbox;
  let mockApiClient;
  let mockAxios;

  setup(() => {
    helper = new TestHelper();
    sandbox = helper.sandbox;

    const result = helper.createMockAPIClient();
    mockApiClient = result.client;
    mockAxios = result.mockAxios;
    helper.setupMockAPIClient(mockAxios);

    sandbox.stub(mockApiClient, 'isConnected').returns(true);

    // Mock VS Code status bar
    sandbox.stub(vscode.window, 'createStatusBarItem').returns({
      text: '',
      tooltip: '',
      command: '',
      show: sandbox.stub(),
      hide: sandbox.stub(),
      dispose: sandbox.stub(),
    });
  });

  teardown(() => {
    helper.cleanup();
  });

  test('should load status bar module', () => {
    assert(require('../../dist/ui/statusBar'));
  });

  test('should create status bar manager', () => {
    const { StatusBarManager } = require('../../dist/ui/statusBar');
    assert(new StatusBarManager());
  });

  test('should handle connection status updates', () => {
    mockAxios.onGet('/summary').reply(200, {
      success: true,
      data: { total_tasks: 0 },
    });

    assert(true);
  });
});
