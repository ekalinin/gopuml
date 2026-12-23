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

async function readAsset(url, editSignal) {
  if (url.protocol === 'file:') {
    const { readFile } = await import('node:fs/promises');
    return readFile(url);
  }
  // Keep the deadline active until the entire body has arrived.
  const controller = new AbortController();
  const signal = editSignal ? AbortSignal.any([editSignal, controller.signal]) : controller.signal;
  const timer = setTimeout(() => controller.abort(new Error('download timed out')), 30_000);
  try {
    const response = await fetch(url, { mode: 'same-origin', redirect: 'error', signal });
    if (!response.ok) throw new Error('HTTP ' + response.status);
    return new Uint8Array(await response.arrayBuffer());
  } catch (error) {
    signal.throwIfAborted();
    throw error;
  } finally {
    clearTimeout(timer);
  }
}

async function start(wasmURL) {
  const api = await loadRuntime(wasmURL);
  let failedChannels;
  let editSignal;
  api.setLibraryReader(name => {
    if (!channels.has(name)) return undefined;
    if (failedChannels.has(name)) return Promise.reject(failedChannels.get(name));
    return readAsset(new URL('./stdlib/' + name, import.meta.url), editSignal).catch(error => {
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
        editSignal = options?.signal;
        try {
          const result = await api.render(source, options);
          if (failedChannels.size) throw failedChannels.values().next().value;
          return result;
        } finally {
          editSignal = undefined;
        }
      });
      tail = run.catch(() => {});
      return run;
    },
  };
}
