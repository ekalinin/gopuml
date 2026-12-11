# Example previews and live editing

## Context

`site/playground.mjs` owns the example catalog. Today `site/page.mjs` starts
the module when the playground scrolls into view or either the menu or editor
gets focus. Even the initial preview and its download wait for a live render.
The WASM loader already supports Node.js. Both GitHub Pages and `make site`
assemble their output through `tools/site`.

## Goals and non-goals

A visitor can browse and save the examples over a slow connection, then click
or tab into the existing editor to render their own text locally. The released
WASM binary, sandbox, upstream renderer and public API are outside this change.

## Decisions

### D1. Generate previews with the module that will serve the editor

During site assembly, render every entry from the existing catalog once with
the assembled module in Node.js, using the playground's SVG options. For Pages
this is the checksum-verified release archive. For local preview it is the
module passed to `tools/site -wasm`. Emit one static SVG per entry alongside
the site and derive the mapping from source to asset from that same catalog.
Use site-relative URLs so the files resolve under the GitHub Pages project path.
Finish rendering before reporting deployment success. If any example fails,
identify it and fail assembly. Preserve the existing unpublished-release skip.

The 22 examples rendered by v0.5.0 total 86,322 uncompressed bytes. Only the
selected SVG needs to be requested. Keeping these files in the assembled site
avoids checking a second copy of the catalog's output into the repository.

Alternative: reusing the landing page's `hero.svg` would cover only the first
example. Its embedded source metadata already differs from the result for the
editor's initial source.

### D2. Separate example selection from editor focus

On initial display or menu selection, set the editor text, image URL and
`diagram.svg` download from the same catalog entry. Use the existing image
and link elements. Keep the valid example available while an unchanged,
focused editor loads the renderer. Start the existing one-time loader on
the textarea's focus event. Remove activation from viewport and menu events.

Alternative: loading on visibility could shorten the first edit for some
visitors, but would still transfer the module to people who only browse.

### D3. Invalidate results when the source changes

On input, immediately mark the preview as pending and clear the stale
download link, including its target. Keep the editor enabled. Reuse the
existing debounce and latest-render handling. Invalidate outstanding results
on input and on example selection, even when no new WASM render has started.
When loading finishes, use the current editor contents. A completion may
publish an image and download only if it still corresponds to that source.
Report syntax and loading errors. Selecting a bundled example restores
its static SVG and download even if the renderer is unavailable.

Alternative: invalidating only at the start of the next WASM render leaves a
window during the debounce or after menu selection when an obsolete download
can reappear.

## Risks and trade-offs

The first live edit still pays the cold download cost. Measure time to first
example and time from editor focus to the first edited SVG separately. Use
zero renderer requests before focus as the reproducible acceptance criterion.
Wall-clock timings depend on the connection.
