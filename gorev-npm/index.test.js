// The wrapper and the postinstall name a platform directory per platform and
// architecture. A combination no workflow builds must be refused as
// unsupported, not named: windows-arm64 has no binary in any release, and
// naming it ended in a missing-binary error which never said why.

const { test } = require('node:test');
const assert = require('node:assert');
const os = require('node:os');

const { getPlatform } = require('./index');
const { getPlatformInfo } = require('./postinstall');

function withOs(platform, arch, fn) {
    const realPlatform = os.platform;
    const realArch = os.arch;
    os.platform = () => platform;
    os.arch = () => arch;
    try {
        fn();
    } finally {
        os.platform = realPlatform;
        os.arch = realArch;
    }
}

test('windows-arm64 is unsupported, in the wrapper and in the postinstall', () => {
    withOs('win32', 'arm64', () => {
        assert.throws(() => getPlatform(), /Unsupported platform/);
        assert.throws(() => getPlatformInfo(), /Unsupported platform/);
    });
});

test('the built combinations keep their names', () => {
    const cases = [
        ['win32', 'x64', 'windows-amd64'],
        ['darwin', 'x64', 'darwin-amd64'],
        ['darwin', 'arm64', 'darwin-arm64'],
        ['linux', 'x64', 'linux-amd64'],
        ['linux', 'arm64', 'linux-arm64'],
    ];
    for (const [platform, arch, expected] of cases) {
        withOs(platform, arch, () => {
            assert.strictEqual(getPlatform(), expected);
            assert.strictEqual(getPlatformInfo().fullPlatform, expected);
        });
    }
});

test('an unknown platform is unsupported', () => {
    withOs('freebsd', 'x64', () => {
        assert.throws(() => getPlatform(), /Unsupported platform/);
        assert.throws(() => getPlatformInfo(), /Unsupported platform/);
    });
});
