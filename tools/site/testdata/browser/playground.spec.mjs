// SPDX-License-Identifier: MIT
// Provenance: original

import { readFile } from 'node:fs/promises';
import { test, expect } from '@playwright/test';
import { examples } from '../../../../dist/gopuml/examples.mjs';

const sourceWith = (message) => `@startuml\nAlice -> Bob : ${message}\n@enduml`;

for (const { name, source, preview } of examples) {
  test(`browse and download ${name} without loading the editor`, async ({ page }) => {
    const requests = [];
    page.on('request', request => requests.push(new URL(request.url()).pathname));
    await page.goto('./');
    const menu = page.locator('#pg-example');
    const image = page.locator('#pg-image');
    const save = page.getByRole('link', { name: 'Download SVG' });
    await menu.scrollIntoViewIfNeeded();
    await menu.focus();
    await expect(page.locator('#pg-source')).toHaveValue(examples[0].source);
    await expect(image).toHaveAttribute('src', examples[0].preview);
    await image.evaluate(img => img.decode());
    expect(new Set(requests.filter(path => path.startsWith('/gopuml/examples/'))).size).toBe(1);

    await menu.selectOption({ label: name });
    await expect(page.locator('#pg-source')).toHaveValue(source);
    await expect(image).toHaveAttribute('src', preview);
    await image.evaluate(img => img.decode());
    await expect(save).toHaveAttribute('href', preview);
    const downloading = page.waitForEvent('download');
    await save.click();
    const download = await downloading;
    expect(download.suggestedFilename()).toBe('diagram.svg');
    const expected = new URL(`../../../../dist/gopuml/${preview}`, import.meta.url);
    expect(await readFile(await download.path())).toEqual(await readFile(expected));
    expect(requests.filter(path => path.startsWith('/gopuml/wasm/'))).toEqual([]);
  });
}

for (const focus of ['click', 'Tab']) {
  test(`${focus} loads once and renders text edited during loading`, async ({ page }) => {
    const requests = [];
    page.on('request', (r) => {
      if (r.url().includes('/wasm/')) requests.push(new URL(r.url()).pathname);
    });
    let release;
    const pending = new Promise(resolve => { release = resolve; });
    await page.route('**/plantuml.wasm', async route => {
      await pending;
      await route.continue();
    });
    await page.goto('./#playground');
    const editor = page.locator('#pg-source');
    const save = page.locator('#pg-download');
    await expect(save).toBeVisible();
    const fetching = page.waitForRequest('**/plantuml.wasm');
    if (focus === 'click') {
      await editor.click();
    } else {
      await save.focus();
      await page.keyboard.press('Tab');
    }
    await expect(editor).toBeFocused();
    await fetching;
    await editor.fill(sourceWith('hello'));
    await editor.fill(sourceWith('goodbye'));
    await expect(save).toBeHidden();
    expect(await save.getAttribute('href')).toBeNull();
    await expect(page.locator('#pg-status')).toContainText('load');
    await page.locator('#pg-example').focus();
    await editor.focus();
    release();
    await expect(save).toHaveAttribute('href', /^blob:/, { timeout: 15_000 });
    const svg = await save.evaluate(async link => (await fetch(link.href)).text());
    expect(svg).toContain('>goodbye</text>');
    expect(requests.filter(path => path.endsWith('/plantuml.wasm'))).toHaveLength(1);
    await editor.fill('@startuml\nAlice -> Bob : hello\nthis is not a valid line ->>>\n@enduml');
    await expect(page.locator('#pg-status')).toContainText(/line 3/i);
    await expect(save).toBeHidden();
  });
}

test('a late render cannot replace a newly selected example', async ({ page }) => {
  await page.route('**/wasm/plantuml.mjs', route => route.fulfill({
    contentType: 'text/javascript',
    body: `export function load() {
      return { render: () => new Promise(resolve => {
        window.finishRender = () => resolve({ data: new TextEncoder().encode('<svg/>') });
      }) };
    }`,
  }));
  await page.goto('./#playground');
  await page.locator('#pg-source').fill(sourceWith('hello'));
  await page.waitForFunction(() => window.finishRender);
  await page.locator('#pg-example').selectOption({ label: 'Gantt chart' });
  const save = page.locator('#pg-download');
  const href = await save.getAttribute('href');
  await page.evaluate(() => window.finishRender());
  await expect(save).toHaveAttribute('href', href);
  await expect(page.locator('#pg-image')).toHaveAttribute('src', href);
});

test('a failed loader preserves edits and the static menu', async ({ page }) => {
  await page.route('**/plantuml.wasm', route => route.abort());
  await page.goto('./#playground');
  const editor = page.locator('#pg-source');
  const save = page.locator('#pg-download');
  await editor.fill(sourceWith('keep me'));
  await expect(page.locator('#pg-status')).toContainText('could not be loaded');
  await expect(editor).toHaveValue(sourceWith('keep me'));
  await expect(save).toBeHidden();
  await page.locator('#pg-example').selectOption({ label: 'Class diagram' });
  await expect(save).toHaveAttribute('href', /^examples\//);
  await page.locator('#pg-image').evaluate((img) => img.decode());
});
