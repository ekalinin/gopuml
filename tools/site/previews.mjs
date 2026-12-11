// SPDX-License-Identifier: MIT
// Provenance: original

// tools/site runs this module in the assembled site's output directory.
import { createHash } from 'node:crypto';
import { mkdir, writeFile } from 'node:fs/promises';
import { examples } from './examples.mjs';
import { load } from './wasm/plantuml.mjs';

const renderer = await load();
await mkdir('examples', { recursive: true });
const catalog = [];
for (const { name, source } of examples) {
  const { data, error } = await renderer.render(source, { format: 'svg' });
  if (error || !data?.length) {
    throw new Error(`Cannot render ${name}: ${error?.message ?? 'empty SVG'}`);
  }
  const digest = createHash('sha256').update(data).digest('hex');
  const preview = `examples/${digest}.svg`;
  await writeFile(preview, data);
  catalog.push({ name, source, preview });
}
// Keep each exact source and its version of the SVG in a single cache entry.
await writeFile('examples.mjs', `export const examples = ${JSON.stringify(catalog, null, 2)};\n`);
