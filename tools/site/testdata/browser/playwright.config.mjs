// SPDX-License-Identifier: MIT
// Provenance: original

import { fileURLToPath } from 'node:url';
import { defineConfig } from '@playwright/test';

const baseURL = 'http://127.0.0.1:4173/gopuml/';
export default defineConfig({
  use: { channel: 'chrome', baseURL },
  outputDir: '../../../../.cache/playground-tests',
  webServer: {
    command: 'python3 -m http.server 4173 --bind 127.0.0.1',
    cwd: fileURLToPath(new URL('../../../../dist/', import.meta.url)),
    url: baseURL,
  },
});
