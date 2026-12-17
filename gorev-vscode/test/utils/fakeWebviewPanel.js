const assert = require('assert');
const vscode = require('vscode');

/**
 * A webview panel that records what the extension posts to its webview and
 * lets a test deliver the messages the webview would send. Stubs
 * vscode.window.createWebviewPanel to return it.
 *
 * panel.onMessage(message) delivers a message from the webview, and
 * panel.didDispose() reports that the user closed the panel.
 */
function createFakeWebviewPanel(sandbox) {
  const panel = {
    title: '',
    iconPath: undefined,
    visible: true,
    webview: {
      html: '',
      cspSource: 'https://webview.test/',
      asWebviewUri: (uri) => uri.with({ scheme: 'https' }),
      postMessage: sandbox.stub().resolves(true),
      onDidReceiveMessage: (handler) => {
        panel.onMessage = handler;
        return { dispose: () => {} };
      },
    },
    reveal: sandbox.stub(),
    onDidChangeViewState: () => ({ dispose: () => {} }),
    onDidDispose: (handler) => {
      panel.didDispose = handler;
      return { dispose: () => {} };
    },
    dispose: sandbox.stub(),
  };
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
