const assert = require('assert');
const vscode = require('vscode');

/**
 * A webview panel that records what the extension posts to its webview and
 * lets a test deliver the messages the webview would send. Stubs
 * vscode.window.createWebviewPanel to return it.
 *
 * panel.onMessage(message) delivers a message from the webview,
 * panel.viewStateChanged() a change of the view, and panel.didDispose()
 * reports that the user closed the panel; panel.dispose() tells the
 * listener of the disposal, as the disposal of a real panel does. A listener the extension
 * registers hands out a disposable that records its disposal in
 * panel.listenerDisposables and goes into the array the caller passed, as
 * the API of VS Code does.
 */
function createFakeWebviewPanel(sandbox) {
  /** A listener registration that keeps the handler as `name` on the panel */
  const listener = (name) => (handler, _thisArg, disposables) => {
    panel[name] = handler;
    const disposable = { dispose: sandbox.stub() };
    panel.listenerDisposables.push(disposable);
    if (disposables) {
      disposables.push(disposable);
    }
    return disposable;
  };

  const panel = {
    title: '',
    iconPath: undefined,
    visible: true,
    listenerDisposables: [],
    webview: {
      html: '',
      cspSource: 'https://webview.test/',
      asWebviewUri: (uri) => uri.with({ scheme: 'https' }),
      postMessage: sandbox.stub().resolves(true),
      onDidReceiveMessage: listener('onMessage'),
    },
    reveal: sandbox.stub(),
    onDidChangeViewState: listener('viewStateChanged'),
    onDidDispose: listener('didDispose'),
    dispose: sandbox.stub().callsFake(() => {
      // The disposal is told once, as a real panel does
      if (!disposed) {
        disposed = true;
        panel.didDispose?.();
      }
    }),
  };
  let disposed = false;
  sandbox.stub(vscode.window, 'createWebviewPanel').returns(panel);
  return panel;
}

/** The last message the extension posted to the panel with this command */
function lastPosted(panel, command) {
  const call = panel.webview.postMessage
    .getCalls()
    .filter((c) => c.args[0].command === command)
    .pop();
  assert(call, `nothing was posted with the command ${command}`);
  return call.args[0];
}

module.exports = { createFakeWebviewPanel, lastPosted };
