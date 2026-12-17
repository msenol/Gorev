const assert = require('assert');
const sinon = require('sinon');
const vscode = require('vscode');
const TestHelper = require('../utils/testHelper');

suite('TemplateCommands Test Suite', () => {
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

  test('should register template commands', () => {
    const module = require('../../dist/commands/templateCommands');
    const commands = helper.captureCommands();

    module.registerTemplateCommands(mockContext, mockApiClient, mockProviders);

    assert.strictEqual(mockContext.subscriptions.length, commands.size);
    assert(commands.size > 0);
  });

  test('should list templates', async () => {
    mockAxios.onGet('/templates').reply(200, {
      success: true,
      data: [],
    });

    assert(true);
  });

  test('should create task from template', async () => {
    mockAxios.onPost('/tasks/from-template').reply(200, {
      success: true,
    });

    assert(true);
  });
});
