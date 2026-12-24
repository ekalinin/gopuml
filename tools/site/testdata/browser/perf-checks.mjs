// SPDX-License-Identifier: MIT
// Provenance: original

import assert from 'node:assert/strict';
import { mkdtemp, readFile, readdir, rm } from 'node:fs/promises';
import { join } from 'node:path';
import { test } from 'node:test';
import { gzipSync } from 'node:zlib';
import { bundle, checkTransfer, dist, record } from './perf-report.mjs';

test('raw and gzip sizes cover both renderers and the entire shipped catalog once', async () => {
  const standalone = ['plantuml.mjs', 'plantuml.wasm', 'wasm_exec.js'];
  const playground = join(dist, 'gopuml/wasm');
  const hashes = (await readdir(playground)).filter(name => /^[0-9a-f]{64}$/.test(name));
  assert.equal(hashes.length, 1);
  const channels = JSON.parse(await readFile(join(playground, hashes[0], 'stdlib.json')));
  const assets = [...standalone, 'runtime.mjs', 'stdlib.json', ...channels.map(c => 'stdlib/' + c)];
  for (const [dir, names] of [
    [join(dist, 'wasm'), standalone],
    [playground, ['plantuml.mjs', ...assets.map(n => hashes[0] + '/' + n)]],
  ]) {
    const sizes = {};
    const bodies = await bundle(dir, sizes);
    assert.deepEqual(Object.keys(sizes), names.sort());
    for (const name of names) {
      const raw = await readFile(join(dir, name));
      const gzip = gzipSync(raw, { level: 6 });
      assert.deepEqual(sizes[name], { raw: raw.length, gzip: gzip.length }, name);
      assert.ok(bodies.get(name).equals(name.endsWith('.spm') ? raw : gzip), name);
    }
  }
});

test('renderer traffic cannot move before focus or disappear from the byte count', () => {
  const files = { 'plantuml.mjs': { raw: 88, gzip: 60 }, 'x/stdlib.json': { raw: 300, gzip: 140 } };
  const entries = [{ name: 'plantuml.mjs', bytes: 60 }, { name: 'x/stdlib.json', bytes: 140 }];
  const requests = Object.keys(files);
  checkTransfer('playground', 'plain', files, requests, entries);
  assert.throws(() => checkTransfer('playground', 'plain', files, requests, entries.slice(1)), /resources/);
  assert.throws(() => checkTransfer('playground', 'browse', files, requests, []), /requests/);
  const extra = [...requests, 'x/stdlib/tupadr3/puml.spm'];
  assert.throws(() => checkTransfer('playground', 'plain', files, extra, entries), /requests/);
  assert.throws(() => checkTransfer('playground', 'repeat', files, extra.slice(2), []), /requests/);
  entries[0].bytes = 88;
  assert.throws(() => checkTransfer('playground', 'plain', files, requests, entries), /encoded bytes/);
});

test('slower edits are informational but equal plain transfers fail with a report', async t => {
  const dir = await mkdtemp(join(dist, 'perf-test-'));
  t.after(() => rm(dir, { recursive: true, force: true }));
  const run = bytes => record(dir, ({ samples }) => {
    for (const [i, { standalone, playground }] of samples.entries()) {
      standalone.plain = { ms: 10, bytes: 100 };
      playground.plain = { ms: [30, 20, 40][i], bytes };
      standalone.sprite = standalone.repeat = playground.repeat = { ms: 1, bytes: 0 };
      playground.sprite = { ms: 5, bytes: 8 };
    }
  });
  await run(90);
  const summary = await readFile(join(dir, 'report.md'), 'utf8');
  assert.ok(summary.includes('| playground | plain | 3/3 | 30.0 | 90 | 30.0 / 90, 20.0 / 90, 40.0 / 90 |'));
  await assert.rejects(run(100), /fewer bytes/);
  assert.match(await readFile(join(dir, 'report.md'), 'utf8'), /Failed/);
  const result = JSON.parse(await readFile(join(dir, 'samples.json')));
  assert.match(result.error, /fewer bytes/);
  assert.equal(result.samples[2].playground.plain.bytes, 100);
});

test('missing visits fail and partial results stay available without a median', async t => {
  const dir = await mkdtemp(join(dist, 'perf-test-'));
  t.after(() => rm(dir, { recursive: true, force: true }));
  await assert.rejects(record(dir, ({ samples }) => {
    samples[0].standalone.plain = { ms: 17, bytes: 100 };
  }), /missing standalone sprite/);
  const summary = await readFile(join(dir, 'report.md'), 'utf8');
  assert.ok(summary.includes('| standalone | plain | 1/3 | - | - | 17.0 / 100, unavailable, unavailable |'));
  const result = JSON.parse(await readFile(join(dir, 'samples.json')));
  assert.match(result.error, /missing standalone sprite/);
  assert.equal(result.samples[0].standalone.plain.ms, 17);
});
