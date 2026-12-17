const assert = require('assert');
const sinon = require('sinon');
const vscode = require('vscode');
const TestHelper = require('../utils/testHelper');

suite('TreeProviders Test Suite', () => {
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
  });

  teardown(() => {
    helper.cleanup();
  });

  test('should load GorevTreeProvider', () => {
    assert(require('../../dist/providers/gorevTreeProvider'));
  });

  test('should load ProjeTreeProvider', () => {
    assert(require('../../dist/providers/projeTreeProvider'));
  });

  test('should load TemplateTreeProvider', () => {
    assert(require('../../dist/providers/templateTreeProvider'));
  });

  test('should load EnhancedGorevTreeProvider', () => {
    assert(require('../../dist/providers/enhancedGorevTreeProvider'));
  });
});
