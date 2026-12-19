// SPDX-License-Identifier: MIT
// Provenance: original

//go:build snapshot

package gopuml

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"debug/buildinfo"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/ekalinin/gopuml/internal/version"
)

// TestReleaseSnapshot checks the packages produced by goreleaser release
// --snapshot --clean, including the version of the CLI inside the archive.
func TestReleaseSnapshot(t *testing.T) {
	read := func(name string) []byte {
		t.Helper()
		data, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		return data
	}
	var meta struct {
		Version string `json:"version"`
	}
	if err := json.Unmarshal(read("dist/metadata.json"), &meta); err != nil || meta.Version == "" {
		t.Fatalf("invalid snapshot metadata: version %q, error %v", meta.Version, err)
	}
	sums := map[string]string{}
	for line := range strings.SplitSeq(strings.TrimSpace(string(read("dist/checksums.txt"))), "\n") {
		f := strings.Fields(line)
		if len(f) != 2 || sums[f[1]] != "" {
			t.Fatalf("invalid or duplicate checksum: %q", line)
		}
		sums[f[1]] = f[0]
	}

	// An empty source path denotes a generated file. tools/site checks
	// the playground's library files against its packaged catalog.
	archive := func(suffix string, sources map[string]string) map[string][]byte {
		t.Helper()
		name := "gopuml_" + meta.Version + "_" + suffix
		data := read(filepath.Join("dist", name))
		if got := fmt.Sprintf("%x", sha256.Sum256(data)); sums[name] != got {
			t.Fatalf("%s: SHA-256 %s, checksums.txt has %q", name, got, sums[name])
		}
		delete(sums, name)
		files := snapshotFiles(t, name, data)
		sources["LICENSE"], sources["NOTICE"] = "LICENSE", "NOTICE"
		for file, src := range sources {
			if len(files[file]) == 0 {
				t.Fatalf("%s: missing or empty %s", name, file)
			}
			if src != "" && !bytes.Equal(files[file], read(src)) {
				t.Fatalf("%s: %s differs from %s", name, file, src)
			}
		}
		for file := range files {
			if suffix == "playground.tar.gz" && strings.HasPrefix(file, "stdlib/") {
				continue
			}
			if _, ok := sources[file]; !ok {
				t.Fatalf("%s: unexpected file %s", name, file)
			}
		}
		return files
	}

	for _, goos := range []string{"linux", "darwin", "windows"} {
		bin, ext := "plantuml", ".tar.gz"
		if goos == "windows" {
			bin, ext = "plantuml.exe", ".zip"
		}
		for _, arch := range []string{"amd64", "arm64"} {
			target := goos + "_" + arch
			cli := archive(target+ext, map[string]string{bin: "", "README.md": "README.md"})[bin]
			info, err := buildinfo.Read(bytes.NewReader(cli))
			if err != nil {
				t.Fatalf("%s: %v", target, err)
			}
			settings := map[string]string{}
			for _, s := range info.Settings {
				settings[s.Key] = s.Value
			}
			if settings["GOOS"] != goos || settings["GOARCH"] != arch || settings["CGO_ENABLED"] != "0" {
				t.Fatalf("%s: unexpected build settings %v", target, settings)
			}
			if goos == runtime.GOOS && arch == runtime.GOARCH {
				path := filepath.Join(t.TempDir(), bin)
				if err := os.WriteFile(path, cli, 0o755); err != nil {
					t.Fatal(err)
				}
				out, err := exec.Command(path, "--version").CombinedOutput()
				want := "gopuml v" + meta.Version + " (PlantUML " + version.Upstream + " compatible)"
				if err != nil || strings.TrimSpace(string(out)) != want {
					t.Fatalf("%s --version: %q, %v, want %q", target, out, err, want)
				}
			}
		}
	}
	runtimeJS := filepath.Join(runtime.GOROOT(), "lib", "wasm", "wasm_exec.js")
	archive("wasm.tar.gz", map[string]string{
		"plantuml.wasm": "", "wasm_exec.js": runtimeJS, "plantuml.mjs": "cmd/plantuml-wasm/plantuml.mjs",
	})
	archive("playground.tar.gz", map[string]string{
		"plantuml.wasm": "", "wasm_exec.js": runtimeJS, "plantuml.mjs": "cmd/plantuml-wasm/playground.mjs",
		"runtime.mjs": "cmd/plantuml-wasm/plantuml.mjs", "stdlib.json": "",
	})
	if len(sums) != 0 {
		t.Errorf("unexpected entries in checksums.txt: %v", sums)
	}
}

func snapshotFiles(t *testing.T, name string, data []byte) map[string][]byte {
	t.Helper()
	files := map[string][]byte{}
	add := func(file string, mode fs.FileMode, r io.Reader) {
		if !mode.IsRegular() || !fs.ValidPath(file) || files[file] != nil {
			t.Fatalf("%s: invalid or duplicate entry %q", name, file)
		}
		if file == "plantuml" && mode&0o111 == 0 {
			t.Fatalf("%s: plantuml is not executable", name)
		}
		b, err := io.ReadAll(r)
		if err != nil {
			t.Fatalf("%s: %s: %v", name, file, err)
		}
		files[file] = b
	}
	if strings.HasSuffix(name, ".zip") {
		z, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
		if err != nil {
			t.Fatal(err)
		}
		for _, f := range z.File {
			r, err := f.Open()
			if err != nil {
				t.Fatal(err)
			}
			add(f.Name, f.Mode(), r)
			r.Close()
		}
		return files
	}
	gz, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	defer gz.Close()
	tr := tar.NewReader(gz)
	for {
		h, err := tr.Next()
		if err == io.EOF {
			return files
		}
		if err != nil {
			t.Fatal(err)
		}
		add(h.Name, h.FileInfo().Mode(), tr)
	}
}
