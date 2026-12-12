// SPDX-License-Identifier: MIT
// Provenance: original

//go:build !js || !wasm || !playground

package stdlib

import (
	"embed"
	"sync"
)

// The library files, unchanged from upstream's stdlib/ folder, except
// home.spm, which lists the bundled libraries only.
//
//go:embed home.spm */*.spm
var files embed.FS

// lazy is a value decoded once.
type lazy[T any] struct {
	once sync.Once
	v    T
	err  error
}

func (l *lazy[T]) get(load func() (T, error)) (T, error) {
	l.once.Do(func() { l.v, l.err = load() })
	return l.v, l.err
}
