// SPDX-License-Identifier: MIT
// Provenance: original

import { load as loadRuntime } from './runtime.mjs';
import inventory from './stdlib.json' with { type: 'json' };

const channels = new Set(inventory);
let loaded;

export function load(wasmURL) {
  loaded ??= start(wasmURL);
  return loaded;
}

async function readAsset(url) {
  if (url.protocol === 'file:') {
    const { readFile } = await import('node:fs/promises');
    return readFile(url);
  }
  const response = await fetch(url, { mode: 'same-origin', redirect: 'error' });
  if (!response.ok) throw new Error('HTTP ' + response.status);
  return new Uint8Array(await response.arrayBuffer());
}

async function start(wasmURL) {
  const api = await loadRuntime(wasmURL);
  let failedChannels;
  api.setLibraryReader(name => {
    if (!channels.has(name)) return undefined;
    if (failedChannels.has(name)) return Promise.reject(failedChannels.get(name));
    return readAsset(new URL('./stdlib/' + name, import.meta.url)).catch(error => {
      const failure = new Error(`Could not load library asset ${name}: ${error.message}`, { cause: error });
      failedChannels.set(name, failure);
      throw failure;
    });
  });
  // Run one Go render at a time so an asset error belongs to the right edit.
  let tail = Promise.resolve();
  return {
    render(source, options = {}) {
      const run = tail.then(async () => {
        failedChannels = new Map();
        const result = await api.render(source, options);
        if (failedChannels.size) throw failedChannels.values().next().value;
        return result;
      });
      tail = run.catch(() => {});
      return run;
    },
  };
}
