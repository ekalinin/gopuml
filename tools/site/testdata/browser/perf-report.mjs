// SPDX-License-Identifier: MIT
// Provenance: original

import assert from 'node:assert/strict';
import { readFile, readdir } from 'node:fs/promises';
import { fileURLToPath } from 'node:url';
import { join } from 'node:path';
import { gzipSync } from 'node:zlib';

export const dist = fileURLToPath(new URL('../../../../dist/', import.meta.url));
export const variants = ['standalone', 'playground'];
export const edits = ['plain', 'sprite', 'repeat'];
export const visits = 3;

// Gzip each file separately for size comparisons. The server keeps the
// original library channels, which are already compressed.
export async function bundle(root, sizes) {
  const bodies = new Map();
  for (const name of (await readdir(root, { recursive: true })).sort()) {
    if (!/\.(wasm|m?js|json|spm)$/.test(name)) continue;
    const raw = await readFile(join(root, name));
    const gzip = gzipSync(raw, { level: 6 });
    sizes[name] = { raw: raw.length, gzip: gzip.length };
    bodies.set(name, name.endsWith('.spm') ? raw : gzip);
  }
  return bodies;
}

// Match Chrome's resource timing entries with both the requests the
// server received and the sizes computed before launching the browser.
export function checkTransfer(variant, edit, files, requests, entries) {
  const names = Object.keys(files);
  let expected = [];
  if (edit === 'plain') {
    expected = names.filter(n => !n.endsWith('.spm'));
  } else if (edit === 'sprite' && variant === 'playground') {
    const catalog = names.find(n => n.endsWith('/stdlib.json'));
    assert.ok(catalog, 'missing playground catalog');
    expected = ['puml', 'sprite'].map(type => catalog.replace(/stdlib\.json$/, 'stdlib/tupadr3/' + type + '.spm'));
  }
  assert.deepEqual(requests.slice().sort(), expected.sort(), variant + ' ' + edit + ' requests');
  assert.deepEqual(entries.map(e => e.name).sort(), expected, variant + ' ' + edit + ' resources');
  for (const { name, bytes } of entries) {
    const file = files[name];
    assert.equal(bytes, name.endsWith('.spm') ? file.raw : file.gzip, 'encoded bytes of ' + name);
  }
}
