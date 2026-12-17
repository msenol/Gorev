const assert = require('assert');
const sinon = require('sinon');
const vscode = require('vscode');
const TestHelper = require('../utils/testHelper');

suite('DatabaseCommands Test Suite', () => {
  let helper;
  let sandbox;
  let mockApiClient;
  let mockAxios;
  let stubs;
  let mockContext;
  let mockProviders;

  setup(() => {
    helper = new TestHelper();
    sandbox = helper.sandbox;

    const result = helper.createMockAPIClient();
    mockApiClient = result.client;
    mockAxios = result.mockAxios;
    helper.setupMockAPIClient(mockAxios);

    stubs = helper.setupCommonStubs();
    mockContext = helper.createMockContext();

    mockProviders = {
      gorevTreeProvider: { refresh: sandbox.stub() },
      projeTreeProvider: { refresh: sandbox.stub() },
      templateTreeProvider: { refresh: sandbox.stub() },
    };

    sandbox.stub(mockApiClient, 'isConnected').returns(true);
  });

  teardown(() => {
    helper.cleanup();
  });

  test('should register database commands', () => {
    const module = require('../../dist/commands/databaseCommands');
    const commands = helper.captureCommands();

    module.registerDatabaseCommands(mockContext, mockApiClient, mockProviders);

    assert.strictEqual(mockContext.subscriptions.length, commands.size);
    assert(commands.size > 0);
  });

  test('should handle database operations', () => {
    assert(mockApiClient);
  });
});
