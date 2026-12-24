// SPDX-License-Identifier: MIT
// Provenance: original

import assert from 'node:assert/strict';
import { execFileSync } from 'node:child_process';
import { once } from 'node:events';
import { readFile } from 'node:fs/promises';
import { createServer } from 'node:http';
import { extname, join } from 'node:path';
import { chromium } from '@playwright/test';
import { bundle, checkTransfer, dist, edits, network, record, variants } from './perf-report.mjs';

const site = join(dist, 'gopuml');
const sprite = text => `@startuml\n!include <tupadr3/font-awesome/server>\nAlice -> Bob : <$server> ${text}\n@enduml`;
const sources = {
  plain: '@startuml\nAlice -> Bob : hello\n@enduml',
  sprite: sprite('first'),
  repeat: sprite('again'),
};

// Serve the assembled page unchanged. Only /gopuml/wasm/ differs between
// the two visits. Count requests even when no timing entry gets recorded.
function serve(bodies, requests) {
  const types = {
    '.html': 'text/html', '.css': 'text/css', '.svg': 'image/svg+xml',
    '.js': 'text/javascript', '.mjs': 'text/javascript', '.wasm': 'application/wasm',
    '.json': 'application/json', '.spm': 'application/octet-stream',
  };
  return createServer(async (req, res) => {
    const path = new URL(req.url, 'http://127.0.0.1').pathname;
    if (!path.startsWith('/gopuml/')) return res.writeHead(404).end();
    const name = path.slice('/gopuml/'.length) || 'index.html';
    try {
      let body;
      if (name.startsWith('wasm/')) {
        const file = name.slice('wasm/'.length);
        requests.push(file);
        body = bodies.get(file);
        if (!body) return res.writeHead(404).end();
        if (!file.endsWith('.spm')) res.setHeader('Content-Encoding', 'gzip');
      } else {
        body = await readFile(join(site, name));
      }
      res.writeHead(200, { 'Content-Type': types[extname(name)], 'Content-Length': body.length });
      res.end(body);
    } catch {
      res.writeHead(404).end();
    }
  }).listen(0, '127.0.0.1');
}

async function measureEdit(page, edit, expected) {
  // Measure both boundaries in Chrome. Waiting, saving and byte comparison
  // in Playwright must not become part of the reported latency.
  await page.evaluate(event => {
    performance.clearResourceTimings();
    window.measurement = null;
    document.querySelector('#pg-source').addEventListener(event, () => {
      const start = performance.now();
      const save = document.querySelector('#pg-download');
      new MutationObserver((_, observer) => {
        if (!save.href.startsWith('blob:')) return;
        window.measurement = { ms: performance.now() - start, href: save.href };
        observer.disconnect();
      }).observe(save, { attributes: true, attributeFilter: ['href'] });
    }, { capture: true, once: true });
  }, edit === 'plain' ? 'focus' : 'input');
  const editor = page.locator('#pg-source');
  if (edit === 'plain') await editor.focus();
  await editor.fill(sources[edit]);
  await page.waitForFunction(() => window.measurement !== null);
  const save = page.locator('#pg-download');
  const [download] = await Promise.all([page.waitForEvent('download'), save.click()]);
  assert.equal(download.url(), await page.evaluate(() => window.measurement.href), 'download link changed after timing');
  assert.ok((await readFile(await download.path())).equals(expected), edit + ' SVG differs from standalone');
  return page.evaluate(() => {
    const prefix = location.origin + '/gopuml/wasm/';
    const entries = performance.getEntriesByType('resource').filter(e => e.name.startsWith(prefix))
      .map(e => ({ name: e.name.slice(prefix.length), bytes: e.encodedBodySize }));
    return { ms: window.measurement.ms, bytes: entries.reduce((sum, e) => sum + e.bytes, 0), entries };
  });
}

async function visit(browser, variant, bodies, files, expected, sample) {
  const requests = [];
  const page = await browser.newPage();
  page.setDefaultTimeout(30_000);
  const server = serve(bodies, requests);
  try {
    await once(server, 'listening');
    const session = await page.context().newCDPSession(page);
    await session.send('Network.enable');
    await session.send('Network.setCacheDisabled', { cacheDisabled: true });
    await session.send('Network.emulateNetworkConditions', network);
    await page.goto('http://127.0.0.1:' + server.address().port + '/gopuml/#playground');
    await page.locator('#pg-example').selectOption({ label: 'Gantt chart' });
    await page.locator('#pg-image').evaluate(img => img.decode());
    checkTransfer(variant, 'browse', files, requests, []);
    for (const edit of edits) {
      const step = await measureEdit(page, edit, expected[edit]);
      sample[edit] = step;
      checkTransfer(variant, edit, files, requests.splice(0), step.entries);
    }
  } finally {
    server.close();
    server.closeAllConnections();
    await page.close();
  }
}

const output = join(dist, '../.cache/wasm-perf');
await record(output, async data => {
  data.go = execFileSync('go', ['version'], { encoding: 'utf8' }).trim();
  const bodies = {};
  for (const variant of variants) {
    bodies[variant] = await bundle(join(variant === 'standalone' ? dist : site, 'wasm'), data.sizes[variant]);
  }
  const { load } = await import('../../../../dist/wasm/plantuml.mjs');
  const standalone = await load();
  const expected = {};
  for (const edit of edits) {
    const result = await standalone.render(sources[edit], { format: 'svg' });
    assert.equal(result.error, null);
    expected[edit] = Buffer.from(result.data);
  }

  const browser = await chromium.launch({ channel: 'chrome' });
  try {
    data.chrome = browser.version();
    for (const pair of data.samples) {
      for (const variant of variants) {
        await visit(browser, variant, bodies[variant], data.sizes[variant], expected, pair[variant]);
      }
    }
  } finally {
    await browser.close();
  }
});
console.log(await readFile(join(output, 'report.md'), 'utf8'));
