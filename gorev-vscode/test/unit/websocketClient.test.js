const assert = require('assert');
const WebSocket = require('ws');
const TestHelper = require('../utils/testHelper');

const { WebSocketClient, ChangeEventType } = require('../../dist/managers/websocketClient');
const {
  RefreshManager,
  RefreshReason,
  RefreshTarget,
  RefreshPriority,
} = require('../../dist/managers/refreshManager');

/** Resolves with the arguments the emitter fires `event` with the next time */
function once(emitter, event) {
  return new Promise((resolve) => emitter.once(event, resolve));
}

/** Resolves with the arguments of the next call of the stub */
function nextCall(stub) {
  return new Promise((resolve) =>
    stub.onCall(stub.callCount).callsFake((...args) => resolve(args))
  );
}

/**
 * Waits for the line to reach the output channel the given number of
 * times, up to five seconds: the client's socket is its own, so what the
 * client writes is all a test can await for its connection
 */
async function waitForLine(channel, line, times = 1) {
  const written = () => channel.lines.filter((written) => written === line).length;
  const deadline = Date.now() + 5000;
  while (written() < times && Date.now() < deadline) {
    await TestHelper.settle();
  }
  assert(
    written() >= times,
    `${line} was written ${written()} times, not ${times}: ${channel.lines}`
  );
}

/** A port nobody listens on: a server took it, and is closed again */
async function unusedPortNumber() {
  const probe = new WebSocket.Server({ host: '127.0.0.1', port: 0 });
  await once(probe, 'listening');
  const number = probe.address().port;
  await new Promise((resolve) => probe.close(resolve));
  return number;
}

/** An event the daemon sends, of the given type */
function event(type, extra = {}) {
  return JSON.stringify({
    type,
    workspace_id: 'ws-1',
    entity_type: 'task',
    action: 'update',
    timestamp: 1760000000000,
    ...extra,
  });
}

/** What a change event asking for `targets` makes the client refresh */
function realTimeRefresh(targets) {
  return [RefreshReason.EXTERNAL_CHANGE, targets, RefreshPriority.REALTIME];
}

/** How many times `part` occurs in `text` */
function count(text, part) {
  return text.split(part).length - 1;
}

suite('WebSocketClient Test Suite', () => {
  let helper;
  let sandbox;
  let clock;
  let channel;
  let requestRefresh;
  let server;
  let port;
  /** The connections the server received, with the url they asked for */
  let connections;
  let client;

  /** The client for the daemon at `daemonUrl`, with the workspace of the tests */
  function createClient(daemonUrl) {
    return new WebSocketClient(daemonUrl, 'ws-1', channel);
  }

  /** Connects and resolves with the server's socket once the client is open */
  async function connect() {
    const connected = once(server, 'connection');
    client.connect();
    const socket = await connected;
    // The open of the client's own socket shows only in what the client writes
    await waitForLine(channel, '[WebSocket] ✓ Connected');
    return socket;
  }

  const lines = () => channel.lines.join('\n');
  const daemonUrl = (daemonPort = port) => `http://127.0.0.1:${daemonPort}`;
  const connectingTo = (daemonPort = port) =>
    `[WebSocket] Connecting to ws://127.0.0.1:${daemonPort}/ws?workspace_id=ws-1`;

  setup(async () => {
    helper = new TestHelper();
    sandbox = helper.sandbox;
    clock = sandbox.useFakeTimers({
      toFake: ['setTimeout', 'clearTimeout', 'setInterval', 'clearInterval'],
    });
    channel = helper.fakeOutputChannel();
    // The client refreshes through the manager of the extension; what it asks for is the test's concern
    requestRefresh = sandbox.stub(RefreshManager.getInstance(), 'requestRefresh').resolves();
    connections = [];
    server = new WebSocket.Server({ host: '127.0.0.1', port: 0 });
    await once(server, 'listening');
    port = server.address().port;
    server.on('connection', (socket, request) => {
      connections.push({ socket, url: request.url });
    });
    client = createClient(daemonUrl());
  });

  teardown(async () => {
    client.disconnect();
    for (const { socket } of connections) {
      socket.terminate();
    }
    await new Promise((resolve) => server.close(resolve));
    helper.cleanup();
  });

  suite('connect', () => {
    test('is not connected until it connected', async () => {
      assert.strictEqual(client.isConnected(), false);

      await connect();

      assert.strictEqual(client.isConnected(), true);
    });

    test('connects to the ws url of the daemon with the workspace id and logs it', async () => {
      await connect();

      assert.deepStrictEqual(
        connections.map(({ url }) => url),
        ['/ws?workspace_id=ws-1']
      );
      assert.deepStrictEqual(channel.lines.slice(0, 2), [
        connectingTo(),
        '[WebSocket] ✓ Connected',
      ]);
    });

    test('turns an https daemon url into a wss one', async () => {
      const unusedPort = await unusedPortNumber();
      client = createClient(`https://127.0.0.1:${unusedPort}`);

      client.connect();

      await waitForLine(channel, '[WebSocket] Reconnecting in 5s...');
      assert.strictEqual(channel.lines[0], connectingTo(unusedPort).replace('ws://', 'wss://'));
    });

    test('does not connect again while connecting or connected', async () => {
      const connected = once(server, 'connection');
      client.connect();
      client.connect();
      await connected;
      await waitForLine(channel, '[WebSocket] ✓ Connected');
      client.connect();

      assert.strictEqual(count(lines(), 'Connecting to'), 1);
      assert.strictEqual(count(lines(), 'Already connected or connecting'), 2);
      assert.strictEqual(connections.length, 1);
    });
  });

  suite('messages', () => {
    const TARGETS = {
      [ChangeEventType.TASK_CREATED]: RefreshTarget.TASKS,
      [ChangeEventType.TASK_UPDATED]: RefreshTarget.TASKS,
      [ChangeEventType.TASK_DELETED]: RefreshTarget.TASKS,
      [ChangeEventType.PROJECT_CREATED]: RefreshTarget.PROJECTS,
      [ChangeEventType.PROJECT_UPDATED]: RefreshTarget.PROJECTS,
      [ChangeEventType.PROJECT_DELETED]: RefreshTarget.PROJECTS,
      [ChangeEventType.TEMPLATE_CHANGED]: RefreshTarget.TEMPLATES,
      [ChangeEventType.WORKSPACE_SYNC]: RefreshTarget.ALL,
    };
    let socket;

    setup(async () => {
      socket = await connect();
    });

    for (const [type, target] of Object.entries(TARGETS)) {
      test(`${type} refreshes ${target} in real time and is logged`, async () => {
        const refreshed = nextCall(requestRefresh);

        socket.send(event(type));
        await refreshed;

        assert.deepStrictEqual(requestRefresh.args, [realTimeRefresh([target])]);
        assert.strictEqual(
          channel.lines.at(-1),
          `[WebSocket] Event: ${type} | Entity: task | Action: update`
        );
      });
    }

    test('an event of an unknown type is logged and refreshes nothing', async () => {
      const refreshed = nextCall(requestRefresh);

      socket.send(event('something_else', { entity_type: undefined, action: undefined }));
      // Messages arrive in order: once the task event was handled, so was the one before it
      socket.send(event(ChangeEventType.TASK_CREATED));
      await refreshed;

      assert.deepStrictEqual(requestRefresh.args, [realTimeRefresh([RefreshTarget.TASKS])]);
      assert(
        channel.lines.includes('[WebSocket] Event: something_else | Entity: N/A | Action: N/A')
      );
    });

    test('a message that is not JSON is logged and refreshes nothing', async () => {
      const refreshed = nextCall(requestRefresh);

      socket.send('not json');
      socket.send(event(ChangeEventType.TASK_CREATED));
      await refreshed;

      assert.deepStrictEqual(requestRefresh.args, [realTimeRefresh([RefreshTarget.TASKS])]);
      assert(
        channel.lines.some((line) => line.startsWith('[WebSocket] Parse error: SyntaxError')),
        `no parse error in ${channel.lines}`
      );
    });

    test('a message that is JSON but not an event is logged and refreshes nothing', async () => {
      const refreshed = nextCall(requestRefresh);

      socket.send('null');
      socket.send(event(ChangeEventType.TASK_CREATED));
      await refreshed;

      assert.deepStrictEqual(requestRefresh.args, [realTimeRefresh([RefreshTarget.TASKS])]);
      assert(
        channel.lines.some((line) => line.startsWith('[WebSocket] Parse error: TypeError')),
        `no parse error in ${channel.lines}`
      );
    });
  });

  suite('ping', () => {
    test('sends a ping every thirty seconds while connected', async () => {
      const socket = await connect();
      const pings = [];

      for (let round = 0; round < 2; round++) {
        const sent = once(socket, 'message');
        clock.tick(30000);
        pings.push(JSON.parse((await sent).toString()));
      }

      assert.deepStrictEqual(
        pings.map((ping) => ping.type),
        ['ping', 'ping']
      );
      assert(pings.every((ping) => typeof ping.timestamp === 'number'));
    });
  });

  suite('close', () => {
    test('logs the close and reconnects five seconds later', async () => {
      const socket = await connect();
      const reconnected = once(server, 'connection');

      socket.close();
      await waitForLine(channel, '[WebSocket] Reconnecting in 5s...');
      assert.strictEqual(client.isConnected(), false);
      assert.strictEqual(count(lines(), 'Connecting to'), 1);

      clock.tick(4999);
      assert.strictEqual(count(lines(), 'Connecting to'), 1);
      clock.tick(1);
      await reconnected;
      await waitForLine(channel, '[WebSocket] ✓ Connected', 2);

      assert.strictEqual(count(lines(), 'Connecting to'), 2);
      assert.strictEqual(client.isConnected(), true);
    });

    test('a refused connection is logged as an error and retried five seconds later', async () => {
      client = createClient(daemonUrl(await unusedPortNumber()));

      client.connect();
      await waitForLine(channel, '[WebSocket] Reconnecting in 5s...');

      const error = channel.lines.find((line) => line.startsWith('[WebSocket] ✗ Error:'));
      assert(error && error.includes('ECONNREFUSED'), `no refused error in ${channel.lines}`);
      assert(channel.lines.includes('[WebSocket] ✗ Connection closed'));
      clock.tick(4999);
      assert.strictEqual(count(lines(), 'Connecting to'), 1);
      clock.tick(1);
      assert.strictEqual(count(lines(), 'Connecting to'), 2);
    });

    test('disconnect cancels the reconnect the close scheduled', async () => {
      const socket = await connect();
      socket.close();
      await waitForLine(channel, '[WebSocket] Reconnecting in 5s...');

      client.disconnect();
      clock.tick(60000);

      assert.strictEqual(count(lines(), 'Connecting to'), 1);
      assert.strictEqual(connections.length, 1);
    });
  });

  suite('disconnect', () => {
    test('closes the connection and refuses to connect again', async () => {
      const socket = await connect();
      const closed = once(socket, 'close');

      client.disconnect();
      await closed;

      assert.strictEqual(client.isConnected(), false);
      assert.strictEqual(channel.lines.at(-1), '[WebSocket] Disconnected');

      client.connect();

      assert.strictEqual(channel.lines.at(-1), '[WebSocket] Cannot connect - client is disposed');
      assert.strictEqual(count(lines(), 'Connecting to'), 1);
    });

    test('is harmless before a connect', () => {
      client.disconnect();

      assert.deepStrictEqual(channel.lines, ['[WebSocket] Disconnected']);
      assert.strictEqual(client.isConnected(), false);
    });
  });
});
