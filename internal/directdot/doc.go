// SPDX-License-Identifier: MIT
// Provenance: original

// Package directdot reads and draws dot diagrams (@startdot): a Graphviz
// graph that the layout engine of the render draws itself, as upstream's
// directdot package. The SVG is the output of the engine for -Tsvg in the
// INSECURE and INTERNET_WITH_DOTSVG security profiles and upstream's
// suppressed-feature document in the others. Both the built-in engine and
// a named dot render PNG in every security profile.
package directdot
