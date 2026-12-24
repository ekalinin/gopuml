// SPDX-License-Identifier: MIT
// Provenance: original

import assert from 'node:assert/strict';
import { mkdir, readFile, readdir, writeFile } from 'node:fs/promises';
import { join } from 'node:path';
import { fileURLToPath } from 'node:url';
import { gzipSync } from 'node:zlib';

export const dist = fileURLToPath(new URL('../../../../dist/', import.meta.url));
export const variants = ['standalone', 'playground'];
export const edits = ['plain', 'sprite', 'repeat'];
export const visits = 3;
export const network = { offline: false, latency: 40, downloadThroughput: 5_000_000, uploadThroughput: 5_000_000 };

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

function summary(data) {
  const lines = [
    '## WASM transfer and first edit',
    '',
    data.error ? '**Failed.** See samples.json and the job log for diagnostics.' : 'All transfer and SVG checks passed.',
    '',
    `Host ${data.go ?? 'Go unavailable'}, Node ${data.node}, Chrome ${data.chrome ?? 'unavailable'}.`,
    `Fresh contexts on loopback, HTTP cache disabled, ${network.downloadThroughput * 8 / 1e6} Mbit/s and ${network.latency} ms latency.`,
    'Each file measured raw and with gzip level 6. Library files travel in their original encoding.',
    '',
    '| Renderer | File group | Files | Raw bytes | Gzip bytes |',
    '| --- | --- | ---: | ---: | ---: |',
  ];
  for (const variant of variants) {
    const files = Object.entries(data.sizes[variant]);
    for (const [label, rows] of [
      ['Module', files.filter(([name]) => name.endsWith('.wasm'))],
      ['Runtime, loaders and catalog', files.filter(([name]) => /\.(m?js|json)$/.test(name))],
      ['Library', files.filter(([name]) => name.endsWith('.spm'))],
      ['Total', files],
    ]) {
      const sum = key => rows.reduce((n, [, file]) => n + file[key], 0);
      lines.push(`| ${variant} | ${label} | ${rows.length} | ${sum('raw')} | ${sum('gzip')} |`);
    }
  }
  lines.push('', 'From editor focus (plain) or input (sprite and repeat) to the matching SVG download link.',
    'Bytes count only encoded renderer response bodies for that edit. Times are informational.', '',
    '| Renderer | Edit | Visits | Median ms | Median bytes | Samples (ms / bytes) |',
    '| --- | --- | ---: | ---: | ---: | --- |');
  for (const variant of variants) {
    for (const edit of edits) {
      const rows = data.samples.map(pair => pair[variant][edit]).map(row => valid(row) ? row : null);
      const samples = rows.map(r => r ? r.ms.toFixed(1) + ' / ' + r.bytes : 'unavailable');
      const count = rows.filter(Boolean).length;
      const median = key => count === visits ? rows.map(r => r[key]).sort((a, b) => a - b)[Math.floor(visits / 2)] : undefined;
      lines.push(`| ${variant} | ${edit} | ${count}/${visits} | ${median('ms')?.toFixed(1) ?? '-'} | ${median('bytes') ?? '-'} | ${samples.join(', ')} |`);
    }
  }
  return lines.join('\n') + '\n';
}

function valid(row) {
  return Number.isFinite(row?.ms) && row.ms >= 0 && Number.isInteger(row.bytes) && row.bytes >= 0;
}

export async function record(dir, run) {
  const pair = () => ({ standalone: {}, playground: {} });
  const data = {
    commit: process.env.GITHUB_SHA, node: process.version, zlib: process.versions.zlib,
    network, httpCache: false, gzipLevel: 6, sizes: pair(), samples: Array.from({ length: visits }, pair),
  };
  try {
    await run(data);
    for (const sample of data.samples) {
      for (const variant of variants) {
        for (const edit of edits) {
          assert.ok(valid(sample[variant][edit]), 'missing ' + variant + ' ' + edit);
        }
      }
      assert.ok(sample.playground.plain.bytes < sample.standalone.plain.bytes, 'plain playground edit must transfer fewer bytes');
    }
  } catch (error) {
    data.error = error.message.split('\n')[0];
    throw error;
  } finally {
    await mkdir(dir, { recursive: true });
    await writeFile(join(dir, 'samples.json'), JSON.stringify(data, null, 2) + '\n');
    await writeFile(join(dir, 'report.md'), summary(data));
  }
}
