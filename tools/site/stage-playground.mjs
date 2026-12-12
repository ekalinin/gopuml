// SPDX-License-Identifier: MIT
// Provenance: original

// Stage the playground loader and the data channels of the shipped libraries.
import { copyFile, mkdir, readFile, readdir, rm, writeFile } from 'node:fs/promises';
import { join } from 'node:path';

const out = process.argv[2];
const root = 'internal/stdlib';
const libraries = (await readFile(join(root, 'home.spm'), 'utf8')).trim().split(/\s+/);
const channels = [];
await rm(join(out, 'stdlib'), { recursive: true, force: true });
for (const lib of libraries) {
  const files = await readdir(join(root, lib));
  if (!files.includes('info.spm')) throw new Error('Missing library metadata: ' + lib);
  for (const file of files.filter(file => file.endsWith('.spm') && file !== 'info.spm')) {
    const name = lib + '/' + file;
    if (!/^[a-z0-9.-]+\/(puml|sprite|image|svg|json)\.spm$/.test(name)) {
      throw new Error('Unknown library channel: ' + name);
    }
    channels.push(name);
    await mkdir(join(out, 'stdlib', lib), { recursive: true });
    await copyFile(join(root, name), join(out, 'stdlib', name));
  }
}
await writeFile(join(out, 'stdlib.json'), JSON.stringify(channels.sort()) + '\n');
await copyFile('cmd/plantuml-wasm/plantuml.mjs', join(out, 'runtime.mjs'));
await copyFile('cmd/plantuml-wasm/playground.mjs', join(out, 'plantuml.mjs'));
