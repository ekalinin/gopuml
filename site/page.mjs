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

const editDelay = 300;
let edited = false;
let timer;
let loadError;
let activeRender;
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
  if (activeRender) {
    pending = true;
    // Give a download one more quiet interval to finish and populate the
    // cache. A stuck library read must not hold up the next edit.
    const previous = activeRender;
    timer = setTimeout(() => previous.abort(), editDelay);
    return;
  }
  activeRender = new AbortController();
  try {
    const result = await playground.render(source.value, activeRender.signal);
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
    activeRender = undefined;
    if (pending) {
      clearTimeout(timer);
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
    timer = setTimeout(render, editDelay);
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
