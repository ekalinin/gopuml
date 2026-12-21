// SPDX-License-Identifier: MIT
// Provenance: original

import { once } from 'node:events';
import { readFile, readdir } from 'node:fs/promises';
import { createServer } from 'node:http';
import { test, expect } from '@playwright/test';
import { examples } from '../../../../dist/gopuml/examples.mjs';
import { load } from '../../../../dist/wasm/plantuml.mjs';

const sequence = text => `@startuml\nAlice -> Bob : ${text}\n@enduml`;
const sprite = text => `@startuml\n!include <tupadr3/font-awesome/server>\nAlice -> Bob : <$server> ${text}\n@enduml`;
const channels = ['tupadr3/puml.spm', 'tupadr3/sprite.spm'];
const expectedSVG = async (source, options = {}) => {
  const result = await (await load()).render(source, options);
  expect(result.error).toBeNull();
  return Buffer.from(result.data);
};

function libraryRequests(page) {
  const requests = [];
  page.on('request', request => {
    const path = new URL(request.url()).pathname;
    if (path.includes('/stdlib/')) requests.push(path.split('/stdlib/')[1]);
  });
  return requests;
}

async function checkDownload(page, source) {
  const save = page.locator('#pg-download');
  await expect(save).toHaveAttribute('href', /^blob:/, { timeout: 15_000 });
  const downloading = page.waitForEvent('download');
  await save.click();
  const download = await downloading;
  expect(await readFile(await download.path())).toEqual(await expectedSVG(source));
}

test('the inventory contains exactly the redistributable data files', async () => {
  const root = new URL('../../../../internal/stdlib/', import.meta.url);
  const bundled = [];
  for (const entry of await readdir(root, { withFileTypes: true })) {
    if (!entry.isDirectory()) continue;
    for (const file of await readdir(new URL(entry.name + '/', root))) {
      if (file.endsWith('.spm') && file !== 'info.spm') bundled.push(entry.name + '/' + file);
    }
  }
  // Check the files visitors receive, including when the site comes from an archive.
  const wasm = new URL('../../../../dist/gopuml/wasm/', import.meta.url);
  const bundles = (await readdir(wasm)).filter(name => /^[0-9a-f]{64}$/.test(name));
  expect(bundles).toHaveLength(1);
  const built = new URL(bundles[0] + '/', wasm);
  expect(JSON.parse(await readFile(new URL('stdlib.json', built)))).toEqual(bundled.sort());
  for (const name of bundled) {
    expect(Buffer.compare(await readFile(new URL('stdlib/' + name, built)), await readFile(new URL(name, root)))).toBe(0);
  }
});

test('both builds render DOT PNGs and report malformed DOT', async ({ page }) => {
  const standalone = await load();
  await page.goto('./');
  for (const [edge, expected] of [
    ['a -> b', { error: null, width: 83, height: 155 }],
    ['"Москва" -> "Казань"', { error: null }],
    ['a ->', { error: { kind: 'graphviz-failed' }, width: 181, height: 26 }],
  ]) {
    const source = `@startdot\ndigraph G {\n${edge}\n}\n@enddot\n`;
    const offline = await standalone.render(source, { format: 'png' });
    expect(offline).toMatchObject(expected);
    const result = await page.evaluate(async source => {
      const renderer = await (await import('./wasm/plantuml.mjs')).load();
      const { data, error, width, height } = await renderer.render(source, { format: 'png' });
      const image = await createImageBitmap(new Blob([data], { type: 'image/png' }));
      return { data: Array.from(data), error, width, height, pixels: [image.width, image.height] };
    }, source);
    expect(result).toMatchObject(expected);
    expect(result.pixels).toEqual([result.width, result.height]);
    expect(result.pixels).toEqual([offline.width, offline.height]);
    expect(Buffer.from(result.data)).toEqual(Buffer.from(offline.data));
  }
});

test('all static and live examples match standalone SVGs', async ({ page }) => {
  await page.goto('./');
  for (const { name, source, preview } of examples) {
    const expected = await expectedSVG(source);
    const staticSVG = await readFile(new URL('../../../../dist/gopuml/' + preview, import.meta.url));
    expect(Buffer.compare(staticSVG, expected), name).toBe(0);
    const same = await page.evaluate(async ({ source, preview }) => {
      const renderer = await (await import('./wasm/plantuml.mjs')).load();
      const { data, error } = await renderer.render(source);
      const saved = new Uint8Array(await (await fetch(preview)).arrayBuffer());
      return !error && data.length === saved.length && data.every((v, i) => v === saved[i]);
    }, { source, preview });
    expect(same, name).toBe(true);
  }
});

test('a later diagram loads its library only when selected', async ({ page }) => {
  const requests = libraryRequests(page);
  await page.route('**/stdlib/tupadr3/sprite.spm', route => route.fulfill({ status: 503 }), { times: 1 });
  await page.goto('./#playground');
  const first = sequence('plain');
  const source = first + '\n' + sprite('later');
  await page.locator('#pg-source').fill(source);
  await checkDownload(page, first);
  expect(requests).toEqual([]);

  // The editor shows diagram 0. Select diagram 1 through the same module.
  const renderSecond = input => page.evaluate(async source => {
    const renderer = await (await import('./wasm/plantuml.mjs')).load();
    const { data, error, diagrams } = await renderer.render(source, { diagram: 1 });
    if (error) throw new Error(error.message);
    return { data: Array.from(data), diagrams };
  }, input);
  const withDef = '@startdef(id=d)\nA -> B : def\n@enddef\n@startuml\n!includedef d\n@enduml\n' + sprite('later');
  const middle = await renderSecond(withDef);
  expect(middle.diagrams).toBe(3);
  expect(Buffer.from(middle.data).toString()).toContain('>def</text>');
  expect(requests).toEqual([]);

  await expect(renderSecond(source)).rejects.toThrow(/sprite\.spm.*HTTP 503/);
  expect(requests).toEqual(channels);
  const second = await renderSecond(source);
  expect(second.diagrams).toBe(2);
  expect(Buffer.from(second.data)).toEqual(await expectedSVG(source, { diagram: 1 }));
  expect(requests).toEqual([...channels, 'tupadr3/sprite.spm']);
});

for (const warm of [true, false]) {
  test(`a sprite include in a ${warm ? 'warm' : 'cold'} editor loads two channels once`, async ({ page }) => {
    const requests = libraryRequests(page);
    await page.goto('./#playground');
    const editor = page.locator('#pg-source');
    if (warm) {
      await editor.fill(sequence('plain'));
      await checkDownload(page, sequence('plain'));
      expect(requests).toEqual([]);
    }
    for (const word of ['hi', 'goodbye']) {
      await editor.fill(sprite(word));
      await checkDownload(page, sprite(word));
      expect(requests).toEqual(channels);
    }
  });
}

for (const channel of channels) {
  test(`a 503 for ${channel} clears the output and the next edit recovers`, async ({ page }) => {
    const requests = libraryRequests(page);
    await page.route('**/stdlib/' + channel, route => route.fulfill({ status: 503 }), { times: 1 });
    await page.goto('./#playground');
    const editor = page.locator('#pg-source');
    await editor.fill(sprite('hi'));
    await expect(page.locator('#pg-status')).toContainText('HTTP 503', { timeout: 15_000 });
    await expect(editor).toHaveValue(sprite('hi'));
    await expect(page.locator('#pg-image')).toBeHidden();
    expect(await page.locator('#pg-download').getAttribute('href')).toBeNull();
    await editor.fill(sprite('retry'));
    await checkDownload(page, sprite('retry'));
    const recovered = [...requests];
    expect(recovered.filter(name => name === channel)).toHaveLength(2);
    await editor.fill(sprite('goodbye'));
    await checkDownload(page, sprite('goodbye'));
    expect(requests).toEqual(recovered);
  });
}

// Hold a real HTTP request open. A Playwright route alone cannot send part
// of a response and leave the browser waiting for the rest of its body.
async function stallLibraryRead(page, channel) {
  const server = createServer();
  server.listen(0, '127.0.0.1');
  await once(server, 'listening');
  page.on('close', () => {
    server.close();
    server.closeAllConnections();
  });
  const path = '/stdlib/' + channel;
  const url = 'http://127.0.0.1:' + server.address().port + path;
  await page.route('**' + path, route => route.continue({ url }), { times: 1 });
  const request = once(server, 'request');
  await page.clock.install();
  await page.goto('./#playground');
  await page.locator('#pg-source').fill(sprite('first'));
  const [, response] = await request;
  if (channel.endsWith('sprite.spm')) {
    const headers = page.waitForResponse(r => r.url().endsWith(path));
    response.writeHead(200, { 'Content-Type': 'application/octet-stream' });
    response.write('partial');
    await headers;
  }
  return response;
}

for (const channel of channels) {
  test(`a stalled ${channel} times out and the next edit retries only missing data`, async ({ page }) => {
    const requests = libraryRequests(page);
    const response = await stallLibraryRead(page, channel);
    await page.clock.fastForward(25_000);
    expect(response.destroyed).toBe(false);
    await page.clock.fastForward(5_100);
    await expect.poll(() => response.destroyed).toBe(true);
    const status = page.locator('#pg-status');
    await expect(status).toContainText(channel);
    await expect(status).toContainText('timed out');
    const editor = page.locator('#pg-source');
    await expect(editor).toHaveValue(sprite('first'));
    await expect(page.locator('#pg-image')).toBeHidden();
    expect(await page.locator('#pg-download').getAttribute('href')).toBeNull();
    await editor.fill(sprite('retry'));
    await checkDownload(page, sprite('retry'));
    expect(requests).toEqual(channel === channels[0] ? [channel, ...channels] : [...channels, channel]);
  });
}

test('a plain edit replaces a stalled sprite without waiting for its deadline', async ({ page }) => {
  const requests = libraryRequests(page);
  const response = await stallLibraryRead(page, 'tupadr3/sprite.spm');
  const plain = sequence('plain');
  const editor = page.locator('#pg-source');
  await editor.fill(plain);
  await page.clock.runFor(1_000);
  await expect.poll(() => response.destroyed).toBe(true);
  await checkDownload(page, plain);
  await page.clock.fastForward(30_000);
  await expect(page.locator('#pg-status')).toHaveText(/^Rendered in this page/);
  await expect(editor).toHaveValue(plain);
  expect(requests).toEqual(channels);
  await editor.fill(sprite('retry'));
  await checkDownload(page, sprite('retry'));
  expect(requests).toEqual([...channels, 'tupadr3/sprite.spm']);
});

test('a stalled sprite timeout leaves the selected example intact', async ({ page }) => {
  const response = await stallLibraryRead(page, 'tupadr3/sprite.spm');
  const gantt = examples.find(e => e.name === 'Gantt chart');
  await page.locator('#pg-example').selectOption({ label: gantt.name });
  await checkSelection(page, gantt);
  await page.clock.fastForward(30_100);
  await expect.poll(() => response.destroyed).toBe(true);
  await checkSelection(page, gantt);
});

async function checkSelection(page, example) {
  await expect(page.locator('#pg-download')).toHaveAttribute('href', example.preview);
  await expect(page.locator('#pg-image')).toHaveAttribute('src', example.preview);
  await expect(page.locator('#pg-status')).toHaveText('');
  await expect(page.locator('#pg-source')).toHaveValue(example.source);
}

for (const outcome of ['latest edit', 'select before success', 'select before failure']) {
  test(`delayed library read: ${outcome}`, async ({ page }) => {
    await page.clock.install();
    let release;
    const held = new Promise(resolve => { release = resolve; });
    const fetching = page.waitForRequest('**/stdlib/tupadr3/sprite.spm');
    await page.route('**/stdlib/tupadr3/sprite.spm', async route => {
      await held;
      if (outcome.endsWith('failure')) await route.fulfill({ status: 503 });
      else await route.continue();
    });
    await page.goto('./#playground');
    const editor = page.locator('#pg-source');
    // Record entry into Go, including the completion of the superseded first render.
    await editor.focus();
    await expect(page.locator('#pg-status')).toHaveText('', { timeout: 15_000 });
    await page.evaluate(() => {
      const render = window.plantuml.render;
      window.renderedSources = [];
      window.plantuml.render = async (...args) => {
        window.renderedSources.push(args[0]);
        try { return await render(...args); } finally { window.renderFinished = true; }
      };
    });
    await editor.fill(sprite('first'));
    await fetching;
    for (const word of ['intermediate', 'latest']) {
      await editor.fill(sprite(word));
      // Wait past the editor debounce while the first render is still running.
      await page.clock.runFor(350);
    }
    if (outcome === 'latest edit') {
      release();
      await checkDownload(page, sprite('latest'));
      expect(await page.evaluate(() => window.renderedSources)).toEqual([sprite('first'), sprite('latest')]);
    } else {
      const gantt = examples.find(e => e.name === 'Gantt chart');
      await page.locator('#pg-example').selectOption({ label: gantt.name });
      await checkSelection(page, gantt);
      release();
      await page.waitForFunction(() => window.renderFinished);
      await checkSelection(page, gantt);
      expect(await page.evaluate(() => window.renderedSources)).toEqual([sprite('first')]);
    }
  });
}

test('nested host includes and C4 use the same reader, unknown includes never fetch', async ({ page }) => {
  await page.goto('./');
  await page.evaluate(async () => { window.renderer = await (await import('./wasm/plantuml.mjs')).load(); });
  for (const [source, options] of [
    ['@startuml\n!include <C4/C4_Container>\nContainer(api, "API", "Go")\n@enduml', {}],
    ['@startuml\n!include local.iuml\nAlice -> Bob : <$server> hi\n@enduml', { files: { 'local.iuml': '!include <tupadr3/font-awesome/server>' } }],
  ]) {
    const result = await page.evaluate(async ([s, o]) => {
      const { data, error } = await window.renderer.render(s, o);
      if (error) throw new Error(error.message);
      return Array.from(data);
    }, [source, options]);
    expect(Buffer.from(result)).toEqual(await expectedSVG(source, options));
  }
  const requests = [];
  page.on('request', r => requests.push(r.url()));
  for (const file of ['local.iuml', '<adaml/missing>', 'https://example.invalid/file']) {
    const err = await page.evaluate(async f => (await window.renderer.render('@startuml\n!include ' + f + '\nAlice -> Bob\n@enduml')).error, file);
    expect(err).toMatchObject({ kind: file.startsWith('https://') ? 'access-denied' : 'syntax', line: 2 });
  }
  expect(requests).toEqual([]);
});

test('standalone includes work offline after loading', async ({ page, context }) => {
  await page.goto('./');
  // The local CI server also serves dist/wasm, the standalone build.
  await page.evaluate(async () => { window.renderer = await (await import('/wasm/plantuml.mjs')).load(); });
  await context.setOffline(true);
  const result = await page.evaluate(async source => {
    const { data, error } = await window.renderer.render(source);
    if (error) throw new Error(error.message);
    return Array.from(data);
  }, sprite('offline'));
  expect(Buffer.from(result)).toEqual(await expectedSVG(sprite('offline')));
});
