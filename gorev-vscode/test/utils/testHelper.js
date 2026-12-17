const path = require('path');
const vscode = require('vscode');
const sinon = require('sinon');
const MockAdapter = require('axios-mock-adapter');

class TestHelper {
  /** The root of the extension: the compiled code in dist/, the bundle in l10n/ */
  static EXTENSION_ROOT = path.resolve(__dirname, '../..');

  /** The English messages of the extension, by key; the test host runs in English */
  static ENGLISH = require('../../l10n/bundle.l10n.json');
  /**
   * Wait for the pending promises of the extension to settle: work the
   * extension starts without awaiting it (a panel loading its data) is done.
   */
  static settle() {
    return new Promise((resolve) => setImmediate(resolve));
  }

  /**
   * A task in the shape the REST server sends it (English field names),
   * with the given id and the given fields replaced.
   */
  static apiTask(id, overrides = {}) {
    return {
      id,
      title: `Task ${id}`,
      description: '',
      status: 'beklemede',
      priority: 'orta',
      created_at: '2026-01-01T00:00:00Z',
      updated_at: '2026-01-01T00:00:00Z',
      project_id: 'p1',
      tags: [],
      ...overrides,
    };
  }

  /**
   * A project in the shape the REST server sends it (English field names),
   * with the given fields replaced.
   */
  static apiProject(overrides = {}) {
    return {
      id: 'p1',
      name: 'Website',
      definition: 'The company site',
      created_at: '2026-01-01T00:00:00Z',
      updated_at: '2026-01-02T00:00:00Z',
      task_count: 2,
      ...overrides,
    };
  }

  /**
   * A task in the shape of the extension's model (Turkish field names), with
   * the given id and the given fields replaced.
   */
  static gorev(id, overrides = {}) {
    return {
      id,
      baslik: `Task ${id}`,
      aciklama: '',
      durum: 'beklemede',
      oncelik: 'orta',
      olusturma_tarihi: '2026-01-01T00:00:00Z',
      guncelleme_tarihi: '2026-01-01T00:00:00Z',
      ...overrides,
    };
  }

  /** The ids of the tasks behind tree items */
  static taskIds(items) {
    return items.map((item) => item.task.id);
  }

  /**
   * A local calendar date (YYYY-MM-DD) the given number of days from today,
   * or from `from` when a test freezes the clock somewhere else
   */
  static isoDate(daysFromToday, from = new Date()) {
    const date = new Date(from);
    date.setDate(date.getDate() + daysFromToday);
    const part = (value) => String(value).padStart(2, '0');
    return `${date.getFullYear()}-${part(date.getMonth() + 1)}-${part(date.getDate())}`;
  }

  /**
   * The requests the extension sent with `method` (get, post, put, ...),
   * one [url, body] per request, the body parsed and undefined when none
   * was sent. `url` keeps the requests to one endpoint.
   */
  static sent(mockAxios, method, url) {
    return mockAxios.history[method]
      .filter((request) => !url || request.url === url)
      .map((request) => [request.url, request.data ? JSON.parse(request.data) : undefined]);
  }

  /** The urls of the requests the extension sent with `method` */
  static sentUrls(mockAxios, method) {
    return mockAxios.history[method].map((request) => request.url);
  }

  constructor() {
    this.sandbox = sinon.createSandbox();
    this.stubs = {};
  }

  /**
   * Create a mock API client with axios mock adapter
   */
  createMockAPIClient() {
    // The compiled extension lives in dist (tsconfig outDir); the npm test script compiles it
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
   * Make the nth quick pick resolve with an item of the pick: an index, or a
   * function choosing from the offered items. Returns the items of every
   * quick pick made so far.
   */
  pickQuickPick(call, choose) {
    const offered = [];
    this.stubs.showQuickPick.onCall(call).callsFake((items) => {
      offered.push(items);
      return Promise.resolve(typeof choose === 'function' ? choose(items) : items[choose]);
    });
    return offered;
  }

  /**
   * Stub the connection state of an API client as connected (or not);
   * the returned stub can be switched with .returns()
   */
  stubConnected(client, connected = true) {
    return this.sandbox.stub(client, 'isConnected').returns(connected);
  }

  /**
   * Stub vscode.window.showSaveDialog (showOpenDialog) to resolve with the
   * given uri or uris; undefined (an empty array) is a dismissed dialog
   */
  stubSaveDialog(result) {
    return this.sandbox.stub(vscode.window, 'showSaveDialog').resolves(result);
  }

  stubOpenDialog(uris) {
    return this.sandbox.stub(vscode.window, 'showOpenDialog').resolves(uris);
  }

  /**
   * Stub vscode.workspace.getConfiguration to hand out a configuration
   * reading `values`: get(key, fallback) answers the value or the fallback,
   * update(key, value) writes the value. Returns the stubs and the values.
   */
  fakeConfiguration(values = {}) {
    const get = this.sandbox.stub().callsFake((key, fallback) => values[key] ?? fallback);
    const update = this.sandbox.stub().callsFake((key, value) => {
      values[key] = value;
      return Promise.resolve();
    });
    this.sandbox.stub(vscode.workspace, 'getConfiguration').callsFake(() => ({ get, update }));
    return { get, update, values };
  }

  /**
   * A refresh provider for the RefreshManager: refresh is a stub resolving
   * to undefined, and it supports the given targets
   */
  fakeRefreshProvider(name, targets) {
    return {
      refresh: this.sandbox.stub().resolves(),
      getName: () => name,
      supportsTarget: (target) => targets.includes(target),
    };
  }

  /**
   * Fake tree providers, status bar and filter toolbar for the command
   * registration functions: each method is a stub resolving to undefined.
   */
  fakeProviders() {
    const method = () => this.sandbox.stub().resolves();
    const tree = (extra) => Object.assign({ refresh: method() }, extra);
    return {
      gorevTreeProvider: tree({
        updateFilter: method(),
        getFilter: method(),
        selectTask: method(),
        setGrouping: method(),
        setSorting: method(),
        clearSelection: method(),
        getSelectedTasks: method(),
      }),
      projeTreeProvider: tree(),
      templateTreeProvider: tree(),
      statusBarManager: {
        update: method(),
        setConnected: method(),
        setDisconnected: method(),
        setConnecting: method(),
      },
      filterToolbar: {
        showSearchInput: method(),
        showFilterMenu: method(),
        showFilterProfiles: method(),
        clearAllFilters: method(),
      },
    };
  }

  /**
   * Run a withProgress task at once with a recording progress object.
   * Returns the stub and the record function of the progress.
   */
  stubProgress() {
    const report = this.sandbox.stub();
    const withProgress = this.sandbox
      .stub(vscode.window, 'withProgress')
      .callsFake(async (_options, task) => task({ report }));
    return { withProgress, report };
  }

  /**
   * A fake output channel that records what is written to it in `lines`,
   * and whether it was shown, hidden or disposed
   */
  fakeOutputChannel() {
    const channel = {
      lines: [],
      show: this.sandbox.stub(),
      hide: this.sandbox.stub(),
      append: this.sandbox.stub(),
      appendLine: this.sandbox.stub(),
      clear: this.sandbox.stub(),
      replace: this.sandbox.stub(),
      dispose: this.sandbox.stub(),
    };
    channel.append.callsFake((text) => channel.lines.push(text));
    channel.appendLine.callsFake((line) => channel.lines.push(line));
    return channel;
  }

  /**
   * Stub vscode.window.createOutputChannel to hand out fake channels
   * (`fakeOutputChannel()`) that know their name. Returns the channels
   * created so far.
   */
  fakeOutputChannels() {
    const channels = [];
    this.sandbox.stub(vscode.window, 'createOutputChannel').callsFake((name) => {
      const channel = this.fakeOutputChannel();
      channel.name = name;
      channels.push(channel);
      return channel;
    });
    return channels;
  }

  /**
   * Stub vscode.commands.executeCommand (resolves) and return the stub
   */
  stubExecuteCommand() {
    this.stubs.executeCommand = this.sandbox.stub(vscode.commands, 'executeCommand').resolves();
    return this.stubs.executeCommand;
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
   * Create a mock context for commands, rooted at the extension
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
      extensionPath: TestHelper.EXTENSION_ROOT,
      extensionUri: vscode.Uri.file(TestHelper.EXTENSION_ROOT),
      ...data,
    };
  }
}

module.exports = TestHelper;
