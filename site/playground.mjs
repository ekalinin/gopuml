// SPDX-License-Identifier: MIT
// Provenance: original

// Playground logic of the landing page, without the DOM, so that Node.js
// can test it: loading the module once, rendering sources as SVG, the
// examples, and the download of a result. page.mjs connects it to the page.

export { examples } from './examples.mjs';

// describe returns the text of a render error: its message, with its line
// when the message does not name it.
export function describe(error) {
  if (error.line && !error.message.includes(`line ${error.line}`)) {
    return `Line ${error.line}: ${error.message}`;
  }
  return error.message;
}

// download returns the file of a successful result, or null for an error.
export function download(result) {
  if (!result || result.error || !result.svg) {
    return null;
  }
  return { filename: 'diagram.svg', blob: result.svg };
}

// createPlayground returns a playground whose module comes from load, a
// function that resolves to an object with render(source, options), as
// load() of plantuml.mjs does. Nothing is loaded before activate or render.
export function createPlayground(load) {
  let module;
  let status = 'idle';
  let latest = 0;
  return {
    // status is idle, loading, ready or failed.
    get status() {
      return status;
    },

    // activate loads the module once. It resolves when it is loaded and
    // rejects when it cannot be.
    activate() {
      if (!module) {
        status = 'loading';
        module = Promise.resolve()
          .then(load)
          .then(
            (m) => {
              status = 'ready';
              return m;
            },
            (err) => {
              status = 'failed';
              throw err;
            },
          );
      }
      return module;
    },

    // An edit or a static selection can supersede a render before another starts.
    invalidate() {
      ++latest;
    },

    // render renders source as SVG. It resolves to null when a newer render
    // started in the meantime, else to { svg, error, width, height }: svg is
    // a Blob of the SVG (the error image for an error), error is null or
    // { kind, message, line, text }.
    async render(source, signal) {
      const n = ++latest;
      const plantuml = await this.activate();
      let r;
      try {
        r = await plantuml.render(source, { format: 'svg', signal });
      } catch (err) {
        if (n !== latest) {
          return null;
        }
        throw err;
      }
      if (n !== latest) {
        return null;
      }
      return {
        svg: r.data ? new Blob([r.data], { type: 'image/svg+xml' }) : null,
        error: r.error ? { ...r.error, text: describe(r.error) } : null,
        width: r.width,
        height: r.height,
      };
    },
  };
}
