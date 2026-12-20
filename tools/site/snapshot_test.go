// SPDX-License-Identifier: MIT
// Provenance: original

//go:build snapshot

package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestReleaseSnapshot assembles the two inputs of the browser tests from a
// clean GoReleaser snapshot. The page still names the published release.
func TestReleaseSnapshot(t *testing.T) {
	dist := filepath.Join("..", "..", "dist")
	data, err := os.ReadFile(filepath.Join(dist, "metadata.json"))
	if err != nil {
		t.Fatal(err)
	}
	var meta struct {
		Version string `json:"version"`
	}
	if err := json.Unmarshal(data, &meta); err != nil {
		t.Fatal(err)
	}
	if meta.Version == "" {
		t.Fatal("missing snapshot version in metadata.json")
	}
	tag := "v" + meta.Version
	prefix := "gopuml_" + meta.Version
	standalone := prefix + "_wasm.tar.gz"
	files, err := readFiles(dist, []string{"checksums.txt", standalone, prefix + "_playground.tar.gz"})
	if err != nil {
		t.Fatal(err)
	}
	module, err := downloadModule(releaseServerFor(t, tag, files), tag)
	if err != nil {
		t.Fatal(err)
	}
	if module["stdlib.json"] == nil {
		t.Fatalf("snapshot %s selected the standalone fallback instead of the playground", tag)
	}
	if err := write(filepath.Join("..", "..", "site"), filepath.Join(dist, "gopuml"), module); err != nil {
		t.Fatal(err)
	}

	// Exercise the old release layout with the actual standalone archive
	// and its original checksum. Only these three files are available to
	// the offline renderer used for comparison.
	legacy := map[string][]byte{standalone: files[standalone]}
	for line := range strings.SplitSeq(string(files["checksums.txt"]), "\n") {
		if fields := strings.Fields(line); len(fields) == 2 && fields[1] == standalone {
			legacy["checksums.txt"] = []byte(line)
		}
	}
	offline, err := downloadModule(releaseServerFor(t, tag, legacy), tag)
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(dist, "wasm")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, name := range wasmFiles {
		if err := os.WriteFile(filepath.Join(dir, name), offline[name], 0o644); err != nil {
			t.Fatal(err)
		}
	}
}
