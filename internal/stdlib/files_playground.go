// SPDX-License-Identifier: MIT
// Provenance: original

//go:build js && wasm && playground

package stdlib

import (
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"sync"
	"syscall/js"
)

// The library files, unchanged from upstream's stdlib/ folder, except
// home.spm, which lists the bundled libraries only.
//
//go:embed home.spm */info.spm
var index embed.FS

var errChannelFetch = errors.New("library download failed")

type playgroundFiles struct{}

var files playgroundFiles
var readAsset js.Value

// SetLibraryReader installs the module loader's callback for catalogued channels.
func SetLibraryReader(reader js.Value) { readAsset = reader }

func (playgroundFiles) ReadFile(name string) ([]byte, error) {
	if data, err := index.ReadFile(name); err == nil {
		return data, nil
	}
	promise := readAsset.Invoke(name)
	if promise.IsUndefined() {
		return nil, fs.ErrNotExist
	}
	type result struct {
		data []byte
		err  error
	}
	ready := make(chan result, 1)
	ok := js.FuncOf(func(_ js.Value, args []js.Value) any {
		data := make([]byte, args[0].Length())
		js.CopyBytesToGo(data, args[0])
		ready <- result{data: data}
		return nil
	})
	fail := js.FuncOf(func(_ js.Value, args []js.Value) any {
		ready <- result{err: fmt.Errorf("%w: %s: %s", errChannelFetch, name, args[0].Get("message").String())}
		return nil
	})
	defer ok.Release()
	defer fail.Release()
	promise.Call("then", ok, fail)
	r := <-ready
	return r.data, r.err
}

// Keep decoded channels and permanent errors. A later edit retries failed downloads.
type lazy[T any] struct {
	mu    sync.Mutex
	ready bool
	v     T
	err   error
}

func (l *lazy[T]) get(load func() (T, error)) (T, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if !l.ready {
		l.v, l.err = load()
		l.ready = !errors.Is(l.err, errChannelFetch)
	}
	return l.v, l.err
}
