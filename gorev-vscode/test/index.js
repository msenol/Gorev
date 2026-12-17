const path = require('path');
const fs = require('fs');
const vscode = require('vscode');

const EXTENSION_ID = `${require('../package.json').publisher}.${require('../package.json').name}`;
// The extension tries to start its server before it finishes activating
const ACTIVATION_TIMEOUT_MS = 30000;
const POLL_INTERVAL_MS = 200;

/**
 * The extension under test activates in the host once the workbench has
 * started, and reports its startup (no server is running here) with
 * notifications and command registrations. The tests stub those, so the
 * activation has to finish before the first test runs.
 */
async function waitForActivation() {
  const extension = vscode.extensions.getExtension(EXTENSION_ID);
  const deadline = Date.now() + ACTIVATION_TIMEOUT_MS;
  while (extension && !extension.isActive && Date.now() < deadline) {
    await new Promise((resolve) => setTimeout(resolve, POLL_INTERVAL_MS));
  }
}

module.exports = {
  run: async function () {
    await waitForActivation();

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
