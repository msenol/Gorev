const path = require('path');
const fs = require('fs');
const vscode = require('vscode');

const EXTENSION_ID = `${require('../package.json').publisher}.${require('../package.json').name}`;
const ACTIVATION_TIMEOUT_MS = 30000;
const POLL_INTERVAL_MS = 200;

/**
 * Waits for the extension under test to finish activating. In the test host
 * it registers its commands and views without starting or reaching a server
 * (ExtensionMode.Test), and the tests stub that vscode API, so the activation
 * has to be over before the first one runs.
 *
 * The host activates the extension on startup; `activate()` from here would
 * run it a second time and fail with "command already exists", so the runner
 * watches `isActive` instead. A host without the extension, or an activation
 * that does not finish in time, fails the run rather than the first test.
 */
async function waitForActivation() {
  const extension = vscode.extensions.getExtension(EXTENSION_ID);
  if (!extension) {
    throw new Error(`The extension ${EXTENSION_ID} is not loaded in the test host`);
  }

  const deadline = Date.now() + ACTIVATION_TIMEOUT_MS;
  while (!extension.isActive && Date.now() < deadline) {
    await new Promise((resolve) => setTimeout(resolve, POLL_INTERVAL_MS));
  }

  if (!extension.isActive) {
    throw new Error(
      `The extension ${EXTENSION_ID} did not activate within ${ACTIVATION_TIMEOUT_MS} ms`
    );
  }
}

/**
 * Loads the English messages once for every test: the extension reads its
 * messages through l10n, and the tests compare against the bundle
 */
async function initializeL10n() {
  const { EXTENSION_ROOT } = require('./utils/testHelper');
  const { initializeL10n: load } = require('../dist/utils/l10n');
  await load({ extensionPath: EXTENSION_ROOT });
}

module.exports = {
  run: async function () {
    await waitForActivation();
    await initializeL10n();

    // Create the mocha test
    const Mocha = require('mocha');

    const mocha = new Mocha({
      ui: 'tdd',
      color: true,
      timeout: 20000,
    });

    const testsRoot = path.resolve(__dirname, './unit');

    // Read all test files directly using fs
    const files = fs.readdirSync(testsRoot).filter((f) => f.endsWith('.test.js'));

    // Add files to the test suite
    files.forEach((f) => mocha.addFile(path.resolve(testsRoot, f)));

    // Run the mocha test
    return new Promise((resolve, reject) => {
      try {
        mocha.run((failures) => {
          if (failures > 0) {
            reject(new Error(`${failures} tests failed.`));
          } else {
            resolve();
          }
        });
      } catch (err) {
        console.error(err);
        reject(err);
      }
    });
  },
};
