const assert = require('assert');
const net = require('net');
const os = require('os');
const fs = require('fs');
const path = require('path');
const vscode = require('vscode');
const childProcess = require('child_process');
const { EventEmitter } = require('events');
const TestHelper = require('../utils/testHelper');

const { UnifiedServerManager } = require('../../dist/managers/unifiedServerManager');

/** The timers of the manager: its health check, the grace after a spawn, the poll for the port, the wait for a stop */
const HEALTH_INTERVAL_MS = 30000;
const SPAWN_GRACE_MS = 2000;
const POLL_MS = 1000;
const START_TIMEOUT_MS = 60000;
const STOP_GRACE_MS = 5000;
const START = new Date('2026-12-17T10:00:00Z');

const HEALTHY = { status: 'ok' };
const LOGS_COMMAND = 'workbench.action.output.show';
const SETTINGS_COMMAND = 'workbench.action.openSettings';
const NPM_PACKAGE = '@mehmetsenol/gorev-mcp-server';

/** Resolves with the arguments the emitter fires `event` with the next time */
function once(emitter, event) {
  return new Promise((resolve) => emitter.once(event, resolve));
}

/** A port nobody listens on: a server took it, and is closed again */
async function unusedPort() {
  const probe = net.createServer();
  await new Promise((resolve) => probe.listen(0, '127.0.0.1', resolve));
  const { port } = probe.address();
  await new Promise((resolve) => probe.close(resolve));
  return port;
}

/** A fake server process: it records the signals it is killed with and exits when a test says so */
function fakeServerProcess() {
  const proc = new EventEmitter();
  proc.stdout = new EventEmitter();
  proc.stderr = new EventEmitter();
  proc.killed = false;
  proc.signals = [];
  proc.kill = (signal) => {
    proc.signals.push(signal);
    proc.killed = true;
    return true;
  };
  return proc;
}

suite('UnifiedServerManager Test Suite', () => {
  let helper;
  let sandbox;
  let clock;
  let config;
  let spawn;
  let processes;
  /** The TCP servers the test started, by port */
  let tcpServers;
  let workspaceDir;
  let home;
  let managers;
  let manager;
  let client;
  let mockAxios;

  const healthChecks = () => mockAxios.history.get.filter((request) => request.url === '/health');
  const status = () => manager.getServerStatus();

  /**
   * The manager for `port`, with the REST calls it makes answered from now
   * on by `mockAxios`
   */
  function createManager(port) {
    manager = new UnifiedServerManager('127.0.0.1', port);
    managers.push(manager);
    client = manager.getApiClient();
    mockAxios = helper.mockApi(client);
    return manager;
  }

  /**
   * Something that listens on `port` and closes every connection: the port
   * is taken, but the thing on it is not the server
   */
  async function listenOn(port) {
    const server = net.createServer((socket) => socket.destroy());
    await new Promise((resolve) => server.listen(port, '127.0.0.1', resolve));
    tcpServers.push(server);
  }

  /** Gives the workspace one folder in the directory the test created */
  function workspaceFolder() {
    const folder = { uri: vscode.Uri.file(workspaceDir), name: 'project', index: 0 };
    sandbox.stub(vscode.workspace, 'workspaceFolders').value([folder]);
    return folder;
  }

  /** Lets the fake server the spawn handed out take the port, past the grace of the spawn */
  async function serverTakesThePort(port) {
    await TestHelper.waitFor(() => spawn.called, 'the server was not spawned');
    await listenOn(port);
    clock.tick(SPAWN_GRACE_MS);
  }

  /**
   * Drives the clock until the promise of `initialize` settles, one poll of
   * the port at a time: the manager waits between its polls with a timer
   */
  async function pollUntilSettled(ready) {
    let done = false;
    ready.then(
      () => (done = true),
      () => (done = true)
    );
    while (!done) {
      const checks = healthChecks().length;
      clock.tick(POLL_MS);
      await TestHelper.waitFor(() => done || healthChecks().length > checks, 'no poll came');
    }
    return ready;
  }

  /** A manager for a free port whose server dies with `code` after writing `stderr` */
  async function initializeDyingServer(code, stderr) {
    const ready = manager.initialize();
    await TestHelper.waitFor(() => spawn.called, 'the server was not spawned');
    const proc = processes.at(-1);
    proc.stderr.emit('data', stderr);
    proc.emit('exit', code, null);
    // The manager notices the death once its grace after the spawn passed
    clock.tick(SPAWN_GRACE_MS);
    return ready;
  }

  setup(() => {
    helper = new TestHelper();
    sandbox = helper.sandbox;
    clock = sandbox.useFakeTimers({
      now: START,
      toFake: ['setTimeout', 'clearTimeout', 'setInterval', 'clearInterval', 'Date'],
    });
    helper.setupCommonStubs();
    helper.stubExecuteCommand();
    // The manager chains what the user answers to its messages
    helper.stubs.showInformationMessage.resolves();
    helper.stubs.showErrorMessage.resolves();
    sandbox.stub(vscode.env, 'openExternal').resolves(true);
    config = helper.fakeConfiguration({ 'gorev.connectionMode': 'auto' });
    processes = [];
    spawn = sandbox.stub(childProcess, 'spawn').callsFake(() => {
      const proc = fakeServerProcess();
      processes.push(proc);
      return proc;
    });
    tcpServers = [];
    managers = [];
    workspaceDir = fs.mkdtempSync(path.join(os.tmpdir(), 'gorev-workspace-'));
    // The database directory of a start without a workspace goes to the home directory: that of the test
    home = process.env.HOME;
    process.env.HOME = workspaceDir;
  });

  teardown(async () => {
    process.env.HOME = home;
    const disposals = managers.map((manager) => manager.dispose());
    // A manager asks the server how many clients it has before it waits for it to stop
    await TestHelper.settle();
    clock.tick(STOP_GRACE_MS);
    await Promise.all(disposals);
    for (const server of tcpServers) {
      await new Promise((resolve) => server.close(resolve));
    }
    fs.rmSync(workspaceDir, { recursive: true, force: true });
    helper.cleanup();
  });

  suite('construction', () => {
    test('makes an API client for the host and port and starts disconnected', async () => {
      const port = await unusedPort();
      createManager(port);

      assert.strictEqual(client.axiosInstance.defaults.baseURL, `http://127.0.0.1:${port}/api/v1`);
      assert.strictEqual(manager.getApiClient(), client);
      assert.deepStrictEqual(status(), { connected: false, workspaceRegistered: false });
      assert.strictEqual(manager.getWorkspaceContext(), undefined);
      assert.strictEqual(client.isConnected(), false);
    });

    test('mirrors the API client into its status and events', () => {
      createManager(5082);
      const events = [];
      for (const event of ['serverConnected', 'serverDisconnected', 'serverError']) {
        manager.on(event, (payload) => events.push([event, payload]));
      }

      client.emit('connected');
      assert.strictEqual(status().connected, true);
      assert.strictEqual(status().lastHealthCheck.getTime(), START.getTime());
      assert.strictEqual(status().workspaceRegistered, false);

      client.emit('disconnected');
      assert.strictEqual(status().connected, false);

      const error = new Error('socket hang up');
      client.emit('error', error);

      assert.deepStrictEqual(events, [
        ['serverConnected', undefined],
        ['serverDisconnected', undefined],
        ['serverError', error],
      ]);
    });
  });

  suite('initialize', () => {
    test('connects to a running server without starting one, emits initialized and watches its health', async () => {
      const port = await unusedPort();
      await listenOn(port);
      createManager(port);
      mockAxios.onGet('/health').reply(200, HEALTHY);
      const initialized = once(manager, 'initialized');

      await manager.initialize();

      assert(spawn.notCalled);
      assert.strictEqual(client.isConnected(), true);
      assert.deepStrictEqual(status(), {
        connected: true,
        workspaceRegistered: false,
        lastHealthCheck: START,
      });
      assert.deepStrictEqual(await initialized, status());
      assert.strictEqual(healthChecks().length, 2);
      // No workspace folder: nothing to register
      assert.strictEqual(mockAxios.history.post.length, 0);
      assert.strictEqual(manager.getWorkspaceContext(), undefined);
    });

    test('checks the health every thirty seconds, reconnecting a client that was disconnected', async () => {
      const port = await unusedPort();
      await listenOn(port);
      createManager(port);
      mockAxios.onGet('/health').reply(200, HEALTHY);
      await manager.initialize();

      clock.tick(HEALTH_INTERVAL_MS);
      assert.strictEqual(healthChecks().length, 2, 'a connected client is not asked again');
      assert.strictEqual(status().lastHealthCheck.getTime(), START.getTime() + HEALTH_INTERVAL_MS);

      client.disconnect();
      clock.tick(HEALTH_INTERVAL_MS);
      await TestHelper.waitFor(() => client.isConnected(), 'the client was not reconnected');

      assert.strictEqual(healthChecks().length, 3);
      assert.strictEqual(status().connected, true);
    });

    test('reports a failed health check and marks the server disconnected', async () => {
      const port = await unusedPort();
      await listenOn(port);
      createManager(port);
      mockAxios.onGet('/health').reply(200, HEALTHY);
      await manager.initialize();
      const failed = once(manager, 'healthCheckFailed');
      client.disconnect();
      mockAxios.onGet('/health').reply(500, { error: true, message: 'down' });

      clock.tick(HEALTH_INTERVAL_MS);

      const error = await failed;
      assert(String(error).includes('API Error 500 at /health: down'));
      assert.deepStrictEqual(status(), {
        connected: false,
        workspaceRegistered: false,
        lastHealthCheck: START,
      });
    });

    test('a server that answers but is not healthy is not started again, and connecting fails', async () => {
      const port = await unusedPort();
      await listenOn(port);
      createManager(port);
      mockAxios.onGet('/health').reply(200, { status: 'starting' });

      await assert.rejects(manager.initialize(), /Server is not healthy: starting/);

      assert(spawn.notCalled);
      assert.deepStrictEqual(status(), { connected: false, workspaceRegistered: false });
    });

    test('registers the workspace of a new folder, saves its id and sends it with every request', async () => {
      const port = await unusedPort();
      await listenOn(port);
      createManager(port);
      const folder = workspaceFolder();
      mockAxios.onGet('/health').reply(200, HEALTHY);
      mockAxios.onPost('/workspaces/register').reply(200, {
        success: true,
        workspace_id: 'ws-abc123',
        workspace: {
          id: 'ws-abc123',
          name: 'project',
          path: folder.uri.fsPath,
          database_path: path.join(folder.uri.fsPath, '.gorev', 'gorev.db'),
          last_accessed: '2026-12-17T10:00:00Z',
          created_at: '2026-01-01T00:00:00Z',
          task_count: 0,
        },
      });
      mockAxios.onGet('/projects').reply(200, { success: true, data: [], total: 0 });
      const registered = once(manager, 'workspaceRegistered');

      await manager.initialize();
      await client.getProjects();

      const [url, body] = TestHelper.sent(mockAxios, 'post')[0];
      assert.strictEqual(url, '/workspaces/register');
      assert.deepStrictEqual(body, { path: folder.uri.fsPath, name: 'project' });
      assert.deepStrictEqual(config.update.args, [
        ['gorev.workspaceId', 'ws-abc123', vscode.ConfigurationTarget.Workspace],
      ]);
      assert.deepStrictEqual(manager.getWorkspaceContext(), {
        workspaceId: 'ws-abc123',
        workspacePath: folder.uri.fsPath,
        workspaceName: 'project',
      });
      const workspace = await registered;
      assert.strictEqual(workspace.id, 'ws-abc123');
      assert.strictEqual(status().workspaceRegistered, true);
      const headers = mockAxios.history.get.at(-1).headers;
      assert.strictEqual(headers.get('X-Workspace-Id'), 'ws-abc123');
      assert.strictEqual(headers.get('X-Workspace-Path'), folder.uri.fsPath);
      assert.strictEqual(headers.get('X-Workspace-Name'), 'project');
    });

    test('reuses the workspace id the settings saved, without saving it again', async () => {
      const port = await unusedPort();
      await listenOn(port);
      createManager(port);
      workspaceFolder();
      config.values['gorev.workspaceId'] = 'ws-saved';
      mockAxios.onGet('/health').reply(200, HEALTHY);
      mockAxios.onPost('/workspaces/register').reply(200, {
        success: true,
        workspace_id: 'ws-other',
        workspace: { path: '/elsewhere/project', name: 'Elsewhere' },
      });

      await manager.initialize();

      const [, body] = TestHelper.sent(mockAxios, 'post')[0];
      assert.strictEqual(body.workspace_id, 'ws-saved');
      assert(config.update.notCalled);
      // The server's answer names the workspace and where it lives
      assert.deepStrictEqual(manager.getWorkspaceContext(), {
        workspaceId: 'ws-saved',
        workspacePath: '/elsewhere/project',
        workspaceName: 'Elsewhere',
      });
    });

    test('fails when the workspace cannot be registered, and stays disconnected', async () => {
      const port = await unusedPort();
      await listenOn(port);
      createManager(port);
      workspaceFolder();
      mockAxios.onGet('/health').reply(200, HEALTHY);
      mockAxios.onPost('/workspaces/register').reply(500, { error: true, message: 'db locked' });
      const initialized = sandbox.stub();
      manager.on('initialized', initialized);

      await assert.rejects(
        manager.initialize(),
        /API Error 500 at \/workspaces\/register: db locked/
      );

      assert(config.update.notCalled);
      assert.strictEqual(manager.getWorkspaceContext(), undefined);
      assert.deepStrictEqual(status(), {
        connected: false,
        workspaceRegistered: false,
        lastHealthCheck: START,
      });
      assert(initialized.notCalled);
    });
  });

  suite('starting the server', () => {
    test('starts the npm package in the auto mode, waits for it and connects', async () => {
      const port = await unusedPort();
      createManager(port);
      mockAxios.onGet('/health').reply(200, HEALTHY);
      const initialized = once(manager, 'initialized');

      const ready = manager.initialize();
      await serverTakesThePort(port);
      await ready;

      assert(spawn.calledOnce);
      const [command, args, options] = spawn.firstCall.args;
      assert.strictEqual(command, process.platform === 'win32' ? 'npx.cmd' : 'npx');
      assert.deepStrictEqual(args, [NPM_PACKAGE, 'serve', '--debug']);
      assert.strictEqual(options.shell, process.platform === 'win32');
      assert.deepStrictEqual(options.stdio, ['pipe', 'pipe', 'pipe']);
      assert.deepStrictEqual(options.env, {
        ...process.env,
        GOREV_DB_PATH: path.join(workspaceDir, '.gorev', 'gorev.db'),
      });
      // Without a workspace folder the database goes to the home directory, which is created
      assert(fs.existsSync(path.join(workspaceDir, '.gorev')));
      assert.strictEqual(client.isConnected(), true);
      assert.deepStrictEqual(await initialized, status());
      assert.strictEqual(status().connected, true);
      helper.stubs.showInformationMessage.calledWith('Gorev: Starting server...', 'Show Logs');
    });

    test('tells the user it starts a server and shows the logs on request', async () => {
      const port = await unusedPort();
      createManager(port);
      mockAxios.onGet('/health').reply(200, HEALTHY);
      helper.stubs.showInformationMessage
        .withArgs('Gorev: Starting server...', 'Show Logs')
        .resolves('Show Logs');

      const ready = manager.initialize();
      await serverTakesThePort(port);
      await ready;

      assert.deepStrictEqual(helper.stubs.executeCommand.args, [[LOGS_COMMAND]]);
    });

    test('puts the database of a workspace folder into the folder', async () => {
      const port = await unusedPort();
      createManager(port);
      workspaceFolder();
      mockAxios.onGet('/health').reply(200, HEALTHY);
      mockAxios.onPost('/workspaces/register').reply(200, { success: true, workspace: {} });

      const ready = manager.initialize();
      await serverTakesThePort(port);
      await ready;

      const dbPath = spawn.firstCall.args[2].env.GOREV_DB_PATH;
      assert.strictEqual(dbPath, path.join(workspaceDir, '.gorev', 'gorev.db'));
      assert(fs.existsSync(path.dirname(dbPath)));
    });

    test('runs the configured binary in the local mode', async () => {
      const port = await unusedPort();
      config.values['gorev.connectionMode'] = 'local';
      config.values['gorev.serverPath'] = path.join(TestHelper.EXTENSION_ROOT, 'package.json');
      createManager(port);
      mockAxios.onGet('/health').reply(200, HEALTHY);

      const ready = manager.initialize();
      await serverTakesThePort(port);
      await ready;

      assert.deepStrictEqual(spawn.firstCall.args.slice(0, 2), [
        config.values['gorev.serverPath'],
        ['serve', '--debug'],
      ]);
      assert.strictEqual(spawn.firstCall.args[2].shell, false);
    });

    test('runs gorev from the PATH in the local mode without a server path', async () => {
      const port = await unusedPort();
      config.values['gorev.connectionMode'] = 'local';
      createManager(port);
      mockAxios.onGet('/health').reply(200, HEALTHY);

      const ready = manager.initialize();
      await serverTakesThePort(port);
      await ready;

      assert.deepStrictEqual(spawn.firstCall.args.slice(0, 2), ['gorev', ['serve', '--debug']]);
    });

    test('runs docker compose with the file of gorev.dockerComposeFile in the docker mode, through a shell', async () => {
      const port = await unusedPort();
      config.values['gorev.connectionMode'] = 'docker';
      // The path of the server is the one of the local mode: the docker mode has a setting of its own
      config.values['gorev.serverPath'] = path.join(TestHelper.EXTENSION_ROOT, 'package.json');
      config.values['gorev.dockerComposeFile'] = '/work/stack.yml';
      createManager(port);
      mockAxios.onGet('/health').reply(200, HEALTHY);

      const ready = manager.initialize();
      await serverTakesThePort(port);
      await ready;

      assert.deepStrictEqual(spawn.firstCall.args.slice(0, 2), [
        'docker',
        ['compose', '-f', '/work/stack.yml', 'up', '-d'],
      ]);
      assert.strictEqual(spawn.firstCall.args[2].shell, true);
    });

    test('runs docker compose with the file of the directory when the setting names none', async () => {
      const port = await unusedPort();
      config.values['gorev.connectionMode'] = 'docker';
      createManager(port);
      mockAxios.onGet('/health').reply(200, HEALTHY);

      const ready = manager.initialize();
      await serverTakesThePort(port);
      await ready;

      assert.deepStrictEqual(spawn.firstCall.args.slice(0, 2), [
        'docker',
        ['compose', '-f', './docker-compose.yml', 'up', '-d'],
      ]);
    });

    test('warns instead of starting in the remote mode, and waits for the server', async () => {
      const port = await unusedPort();
      await listenOn(port);
      config.values['gorev.connectionMode'] = 'remote';
      createManager(port);
      mockAxios.onGet('/health').reply(404, {});

      const ready = manager.initialize();
      await TestHelper.waitFor(
        () => helper.stubs.showWarningMessage.called,
        'the remote mode was not announced'
      );
      await assert.rejects(pollUntilSettled(ready), /60000ms timeout/);

      assert(spawn.notCalled);
      assert.deepStrictEqual(helper.stubs.showWarningMessage.args, [
        [
          'Gorev: Remote mode enabled. Please ensure the Gorev server is running on the remote host.',
          'OK',
        ],
      ]);
    });

    test('gives up when the server does not answer within its timeout', async () => {
      const port = await unusedPort();
      await listenOn(port);
      createManager(port);
      // Something is on the port, but it is not the server
      mockAxios.onGet('/health').reply(404, {});

      const ready = manager.initialize();
      await TestHelper.waitFor(() => spawn.called, 'the server was not spawned');
      clock.tick(SPAWN_GRACE_MS);
      const checksBeforePolling = healthChecks().length;

      await assert.rejects(
        pollUntilSettled(ready),
        /Server failed to start within 60000ms timeout/
      );

      assert.strictEqual(healthChecks().length - checksBeforePolling, START_TIMEOUT_MS / POLL_MS);
      assert.deepStrictEqual(status(), { connected: false, workspaceRegistered: false });
    });

    test('fails when the process dies right after the spawn, instead of waiting for it', async () => {
      createManager(await unusedPort());
      const ready = manager.initialize();
      await TestHelper.waitFor(() => spawn.called, 'the server was not spawned');
      processes[0].emit('exit', 7, null);
      clock.tick(SPAWN_GRACE_MS);

      await assert.rejects(ready, /Server process terminated immediately after spawn/);
      assert(spawn.calledOnce);
    });

    test('a process that exits cleanly right after the spawn brings no message', async () => {
      createManager(await unusedPort());

      await assert.rejects(initializeDyingServer(0, 'nothing to do'), /terminated immediately/);

      assert(helper.stubs.showErrorMessage.notCalled);
    });

    test('reports a spawn that fails with the help of the auto mode', async () => {
      createManager(await unusedPort());
      helper.stubs.showErrorMessage
        .withArgs(
          `Gorev: Failed to start server. spawn npx ENOENT. Please ensure ${NPM_PACKAGE} is installed.`,
          'Show Logs',
          'Install Package'
        )
        .resolves('Install Package');
      const ready = manager.initialize();
      await TestHelper.waitFor(() => spawn.called, 'the server was not spawned');
      processes[0].emit('error', new Error('spawn npx ENOENT'));

      await assert.rejects(ready, /Failed to start server: spawn npx ENOENT/);
      assert.deepStrictEqual(helper.stubs.showInformationMessage.lastCall.args, [
        `Run: npm install -g ${NPM_PACKAGE}`,
      ]);
    });

    test('a spawn that failed leaves nothing to stop', async () => {
      createManager(await unusedPort());
      const ready = manager.initialize();
      await TestHelper.waitFor(() => spawn.called, 'the server was not spawned');
      processes[0].emit('error', new Error('spawn npx ENOENT'));
      await assert.rejects(ready, /Failed to start server/);

      await manager.dispose();

      assert.deepStrictEqual(TestHelper.sentUrls(mockAxios, 'get'), []);
      assert.deepStrictEqual(processes[0].signals, []);
    });

    test('a failed spawn of the local mode offers the settings, one of the docker mode the Docker docs', async () => {
      config.values['gorev.connectionMode'] = 'local';
      createManager(await unusedPort());
      helper.stubs.showErrorMessage
        .withArgs(
          'Gorev: Failed to start server. spawn gorev ENOENT. Please configure gorev.serverPath or ensure gorev is in PATH.',
          'Show Logs',
          'Configure'
        )
        .resolves('Configure');
      let ready = manager.initialize();
      await TestHelper.waitFor(() => spawn.called, 'the server was not spawned');
      processes.at(-1).emit('error', new Error('spawn gorev ENOENT'));
      await assert.rejects(ready, /Failed to start server/);
      assert.deepStrictEqual(helper.stubs.executeCommand.lastCall.args, [
        SETTINGS_COMMAND,
        'gorev.serverPath',
      ]);

      helper.stubs.executeCommand.resetHistory();
      config.values['gorev.connectionMode'] = 'docker';
      createManager(await unusedPort());
      helper.stubs.showErrorMessage
        .withArgs(
          'Gorev: Failed to start server. spawn docker-compose ENOENT. Please ensure Docker and docker-compose are installed.',
          'Show Logs',
          'Docker Info'
        )
        .resolves('Docker Info');
      ready = manager.initialize();
      await TestHelper.waitFor(() => spawn.callCount === 2, 'the server was not spawned');
      processes.at(-1).emit('error', new Error('spawn docker-compose ENOENT'));
      await assert.rejects(ready, /Failed to start server/);
      assert.deepStrictEqual(helper.stubs.showInformationMessage.lastCall.args, [
        'Install Docker from: https://docs.docker.com/get-docker/',
      ]);
    });

    test('a server of the local mode that exits with an error opens the settings', async () => {
      config.values['gorev.connectionMode'] = 'local';
      createManager(await unusedPort());
      helper.stubs.showErrorMessage
        .withArgs(
          'Gorev: Local binary not found. Please configure gorev.serverPath in settings.',
          'Open Settings'
        )
        .resolves('Open Settings');

      await assert.rejects(initializeDyingServer(127, 'gorev: command not found'), /terminated/);

      assert.deepStrictEqual(helper.stubs.executeCommand.lastCall.args, [
        SETTINGS_COMMAND,
        'gorev.serverPath',
      ]);
    });

    test('a server of the auto mode that exits with an error brings the install instructions', async () => {
      createManager(await unusedPort());
      helper.stubs.showErrorMessage
        .withArgs(
          'Gorev: Server package not found. Please install it first.',
          'Install Instructions'
        )
        .resolves('Install Instructions');

      await assert.rejects(initializeDyingServer(1, 'npm ERR! code ENOENT'), /terminated/);

      assert.deepStrictEqual(helper.stubs.showInformationMessage.lastCall.args, [
        `Run: npm install -g ${NPM_PACKAGE}`,
      ]);
    });

    test('a server of the docker mode that exits with an error opens the Docker docs', async () => {
      config.values['gorev.connectionMode'] = 'docker';
      createManager(await unusedPort());
      helper.stubs.showErrorMessage
        .withArgs(
          'Gorev: Docker or docker-compose not found. Please install Docker.',
          'Docker Install'
        )
        .resolves('Docker Install');

      await assert.rejects(initializeDyingServer(1, 'docker-compose: not found'), /terminated/);

      assert.deepStrictEqual(
        vscode.env.openExternal.args.map(([uri]) => uri.toString()),
        ['https://docs.docker.com/get-docker/']
      );
    });
  });

  suite('dispose', () => {
    /** Starts a server the manager owns, and connects to it */
    async function startedServer() {
      const port = await unusedPort();
      createManager(port);
      mockAxios.onGet('/health').reply(200, HEALTHY);
      const ready = manager.initialize();
      await serverTakesThePort(port);
      await ready;
      return processes[0];
    }

    /**
     * Disposes and waits until the manager asked the process to stop; the
     * promise of the dispose comes back in an object, since awaiting it here
     * would wait for the stop itself
     */
    async function disposeAskingToStop(proc) {
      const disposed = manager.dispose();
      await TestHelper.waitFor(
        () => proc.signals.includes('SIGTERM'),
        'the server was not asked to stop'
      );
      return { disposed };
    }

    test('stops the server it started when no other client is connected', async () => {
      const proc = await startedServer();
      mockAxios.onGet('/daemon/clients/count').reply(200, { success: true, client_count: 1 });

      const { disposed } = await disposeAskingToStop(proc);
      proc.emit('exit', 0, 'SIGTERM');
      await disposed;

      assert.deepStrictEqual(TestHelper.sentUrls(mockAxios, 'get').at(-1), '/daemon/clients/count');
      assert.deepStrictEqual(proc.signals, ['SIGTERM']);
      assert.strictEqual(client.isConnected(), false);
      assert.strictEqual(manager.getWorkspaceContext(), undefined);
      assert.deepStrictEqual(status(), {
        connected: false,
        workspaceRegistered: false,
        lastHealthCheck: new Date(START.getTime() + SPAWN_GRACE_MS),
      });
      // The health check stopped with it
      const checks = healthChecks().length;
      clock.tick(HEALTH_INTERVAL_MS * 2);
      assert.strictEqual(healthChecks().length, checks);
      // Nothing left to stop
      await manager.dispose();
      assert.deepStrictEqual(proc.signals, ['SIGTERM']);
      assert.strictEqual(healthChecks().length, checks);
    });

    test('leaves the server running when other clients are connected', async () => {
      const proc = await startedServer();
      // The extension itself counts as one client: two means another one is connected
      mockAxios.onGet('/daemon/clients/count').reply(200, { success: true, client_count: 2 });

      await manager.dispose();

      assert.deepStrictEqual(proc.signals, []);
      assert.strictEqual(client.isConnected(), false);
      assert.deepStrictEqual(status(), {
        connected: false,
        workspaceRegistered: false,
        lastHealthCheck: new Date(START.getTime() + SPAWN_GRACE_MS),
      });
    });

    test('stops the server when the number of clients cannot be read', async () => {
      const proc = await startedServer();
      mockAxios.onGet('/daemon/clients/count').reply(500, { error: true, message: 'down' });

      const { disposed } = await disposeAskingToStop(proc);
      proc.emit('exit', 0, null);
      await disposed;

      assert.deepStrictEqual(proc.signals, ['SIGTERM']);
    });

    test('kills the server hard when it does not stop within five seconds', async () => {
      const proc = await startedServer();
      mockAxios.onGet('/daemon/clients/count').reply(200, { success: true, client_count: 1 });

      const { disposed } = await disposeAskingToStop(proc);
      clock.tick(STOP_GRACE_MS - 1);
      assert.deepStrictEqual(proc.signals, ['SIGTERM']);
      clock.tick(1);
      await disposed;

      assert.deepStrictEqual(proc.signals, ['SIGTERM', 'SIGKILL']);
    });

    test('of a server it did not start only disconnects', async () => {
      const port = await unusedPort();
      await listenOn(port);
      createManager(port);
      mockAxios.onGet('/health').reply(200, HEALTHY);
      await manager.initialize();

      await manager.dispose();

      assert(spawn.notCalled);
      assert.deepStrictEqual(TestHelper.sentUrls(mockAxios, 'get'), ['/health', '/health']);
      assert.strictEqual(client.isConnected(), false);
      assert.deepStrictEqual(status(), {
        connected: false,
        workspaceRegistered: false,
        lastHealthCheck: START,
      });
    });
  });
});
