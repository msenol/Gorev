// Bundles the extension into dist/extension.js, the one file the package
// ships, with the vscode API and the optional native helpers of ws left
// outside. dist is emptied first: in development the compiled sources of
// `npm run compile` share the directory, and a package must not carry them.
import { rmSync } from 'fs';
import { build } from 'esbuild';

rmSync('dist', { recursive: true, force: true });

await build({
  entryPoints: ['src/extension.ts'],
  bundle: true,
  platform: 'node',
  format: 'cjs',
  external: ['vscode', 'bufferutil', 'utf-8-validate'],
  sourcemap: true,
  outfile: 'dist/extension.js',
});
