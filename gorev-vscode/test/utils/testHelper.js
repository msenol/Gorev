const vscode = require('vscode');
const sinon = require('sinon');
const MockAdapter = require('axios-mock-adapter');

class TestHelper {
  constructor() {
    this.sandbox = sinon.createSandbox();
    this.stubs = {};
  }

  /**
   * Create a mock API client with axios mock adapter
   */
  createMockAPIClient() {
    // The compiled extension lives in dist (tsconfig outDir); pretest compiles it
    const clientModule = require('../../dist/api/client');
    const ApiClient = clientModule.ApiClient;

    const client = new ApiClient('http://localhost:5082');
    const mockAxios = new MockAdapter(client.axiosInstance);

    return { client, mockAxios };
  }

  /**
   * Setup mock API client with default responses
   */
  setupMockAPIClient(mockAxios) {
    // Health check
    mockAxios.onGet('/health').reply(200, { status: 'ok' });

    // Task operations
    mockAxios.onGet(/\/tasks\/[^/]+$/).reply(200, {
      success: true,
      data: {
        id: 'test-id',
        baslik: 'Test Task',
        aciklama: 'Test Description',
        durum: 'beklemede',
        oncelik: 'orta',
        olusturma_tarihi: '2025-01-01T00:00:00Z',
        guncelleme_tarihi: '2025-01-01T00:00:00Z',
      },
    });

    mockAxios.onGet('/tasks').reply(200, {
      success: true,
      data: [],
      total: 0,
    });

    mockAxios.onPost('/tasks').reply(200, {
      success: true,
      message: '✅ Görev başarıyla oluşturuldu!',
    });

    mockAxios.onPut(/\/tasks\/[^/]+$/).reply(200, {
      success: true,
      message: '✅ Görev güncellendi!',
    });

    mockAxios.onDelete(/\/tasks\/[^/]+$/).reply(200, {
      success: true,
      message: '✅ Görev silindi!',
    });

    mockAxios.onPost('/tasks/subtask').reply(200, {
      success: true,
      message: '✅ Alt görev oluşturuldu!',
    });

    mockAxios.onGet(/\/tasks\/[^/]+\/hierarchy$/).reply(200, {
      success: true,
      data: {
        task: {},
        parents: [],
        children: [],
        stats: { total: 0, completed: 0, in_progress: 0 },
      },
    });

    // Project operations
    mockAxios.onGet(/\/projects\/[^/]+$/).reply(200, {
      success: true,
      data: {
        id: 'test-project-id',
        isim: 'Test Project',
        tanim: 'Test Description',
      },
    });

    mockAxios.onGet('/projects').reply(200, {
      success: true,
      data: [],
      total: 0,
    });

    mockAxios.onPost('/projects').reply(200, {
      success: true,
      message: '✅ Proje başarıyla oluşturuldu!',
    });

    mockAxios.onGet(/\/projects\/[^/]+\/tasks$/).reply(200, {
      success: true,
      data: [],
      total: 0,
    });

    mockAxios.onGet('/projects/active').reply(200, {
      success: true,
      data: null,
    });

    mockAxios.onPost('/projects/active').reply(200, {
      success: true,
      message: '✅ Aktif proje ayarlandı!',
    });

    // Template operations
    mockAxios.onGet(/\/templates\/[^/]+$/).reply(200, {
      success: true,
      data: {
        id: 'test-template-id',
        isim: 'Test Template',
        kategori: 'Test',
      },
    });

    mockAxios.onGet('/templates').reply(200, {
      success: true,
      data: [],
      total: 0,
    });

    mockAxios.onPost('/tasks/from-template').reply(200, {
      success: true,
      message: '✅ Template kullanılarak görev oluşturuldu!',
    });

    // Summary
    mockAxios.onGet('/summary').reply(200, {
      success: true,
      data: {
        total_tasks: 0,
        total_projects: 0,
        status_counts: {},
        priority_counts: {},
      },
    });

    // Export/Import operations, in the shape the server answers with
    mockAxios.onPost('/export').reply(200, {
      success: true,
      message: 'Export completed successfully',
      data: {
        path: '/tmp/gorev-export.json',
        format: 'json',
        tasks: 0,
        projects: 0,
        tags: 0,
        templates: 0,
      },
    });

    mockAxios.onPost('/import').reply(200, {
      success: true,
      message: 'Import completed successfully',
      data: {
        success: true,
        total_tasks: 0,
        total_projects: 0,
        imported_tasks: 0,
        imported_projects: 0,
        imported_tags: 0,
        imported_templates: 0,
      },
    });

    // Dependencies
    mockAxios.onPost('/tasks/dependency').reply(200, {
      success: true,
      message: '✅ Bağımlılık eklendi!',
    });

    return mockAxios;
  }

  /**
   * Setup common stubs for tests
   */
  setupCommonStubs() {
    // Stub VS Code window methods
    this.stubs.showInformationMessage = this.sandbox.stub(vscode.window, 'showInformationMessage');
    this.stubs.showErrorMessage = this.sandbox.stub(vscode.window, 'showErrorMessage');
    this.stubs.showWarningMessage = this.sandbox.stub(vscode.window, 'showWarningMessage');
    this.stubs.showInputBox = this.sandbox.stub(vscode.window, 'showInputBox');
    this.stubs.showQuickPick = this.sandbox.stub(vscode.window, 'showQuickPick');

    return this.stubs;
  }

  /**
   * Capture the commands a registration function registers instead of
   * registering them for real: the extension itself activates in the test
   * host, and a second registration of a command fails there.
   * Returns a Map of command id to callback.
   */
  captureCommands() {
    const commands = new Map();
    this.sandbox.stub(vscode.commands, 'registerCommand').callsFake((id, callback) => {
      commands.set(id, callback);
      return { dispose: this.sandbox.stub() };
    });
    return commands;
  }

  /**
   * Stub vscode.window.createStatusBarItem to hand out fake items that
   * record what the extension writes to them. Returns the items created so far.
   */
  fakeStatusBarItems() {
    const items = [];
    this.sandbox.stub(vscode.window, 'createStatusBarItem').callsFake(() => {
      const item = {
        text: '',
        tooltip: '',
        command: undefined,
        backgroundColor: undefined,
        show: this.sandbox.stub(),
        hide: this.sandbox.stub(),
        dispose: this.sandbox.stub(),
      };
      items.push(item);
      return item;
    });
    return items;
  }

  /**
   * Clean up after tests
   */
  cleanup() {
    this.sandbox.restore();
  }

  /**
   * Create a mock context for commands
   */
  createMockContext(data = {}) {
    return {
      subscriptions: [],
      workspaceState: {
        get: this.sandbox.stub(),
        update: this.sandbox.stub(),
      },
      globalState: {
        get: this.sandbox.stub(),
        update: this.sandbox.stub(),
      },
      extensionPath: __dirname,
      ...data,
    };
  }
}

module.exports = TestHelper;
