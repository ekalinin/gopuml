// SPDX-License-Identifier: MIT
// Provenance: original

// The menu uses static previews. Live rendering starts on editor focus.
import { createPlayground, examples, download } from './playground.mjs';

const panel = document.querySelector('#playground .pg');
const source = document.getElementById('pg-source');
const select = document.getElementById('pg-example');
const status = document.getElementById('pg-status');
const image = document.getElementById('pg-image');
const save = document.getElementById('pg-download');

const playground = createPlayground(async () => {
  const { load } = await import('./wasm/plantuml.mjs');
  return load();
});

let edited = false;
let timer;
let loadError;
let rendering = false;
let pending = false;

function setStatus(text, error = false) {
  status.textContent = text;
  status.classList.toggle('error', error);
}

function showImage(url, alt, downloadable) {
  if (image.src.startsWith('blob:')) {
    URL.revokeObjectURL(image.src);
  }
  if (url) {
    image.src = url;
  } else {
    image.removeAttribute('src');
  }
  image.alt = alt;
  image.hidden = !url;
  if (downloadable) {
    save.href = url;
  } else {
    save.removeAttribute('href');
  }
  save.hidden = !downloadable;
}

function showExample() {
  clearTimeout(timer);
  pending = false;
  playground.invalidate();
  edited = false;
  const example = examples[select.selectedIndex];
  source.value = example.source;
  showImage(example.preview, example.name, true);
  setStatus(playground.status === 'loading' ? 'Loading the editor…' : '');
}

async function render() {
  if (rendering) {
    pending = true;
    return;
  }
  rendering = true;
  try {
    const result = await playground.render(source.value);
    if (!result) {
      return;
    }
    const url = result.svg && URL.createObjectURL(result.svg);
    const error = result.error;
    showImage(url, error ? error.text : 'The rendered diagram', download(result) !== null);
    setStatus(error ? error.text : `Rendered in this page, ${result.width} x ${result.height} pixels.`, !!error);
  } catch (err) {
    setStatus(`The diagram could not be rendered: ${err.message}`, true);
  } finally {
    rendering = false;
    if (pending) {
      pending = false;
      render();
    }
  }
}

source.addEventListener('focus', async () => {
  setStatus('Loading the editor…');
  try {
    await playground.activate();
  } catch (err) {
    loadError = `The editor could not be loaded (${err.message}). Reload the page to try again.`;
    setStatus(loadError, true);
    return;
  }
  if (edited) {
    render();
  } else {
    setStatus('');
  }
}, { once: true });

source.addEventListener('input', () => {
  clearTimeout(timer);
  pending = false;
  playground.invalidate();
  edited = true;
  showImage(null, '', false);
  if (playground.status === 'ready') {
    setStatus('Rendering…');
    timer = setTimeout(render, 300);
  } else {
    setStatus(loadError || 'Waiting for the editor to load…', !!loadError);
  }
});

for (const [i, example] of examples.entries()) {
  select.add(new Option(example.name, String(i)));
}
select.addEventListener('change', showExample);
showExample();
panel.hidden = false;
document.getElementById('pg-start').hidden = true;
