// SPDX-License-Identifier: MIT
// Provenance: original

package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// page is the index.html of the test sites.
const page = `<!doctype html><meta name="gopuml-release" content="v0.1.0"><title>t</title>`

// moduleFiles are the files of a fake module.
var moduleFiles = map[string]string{
	"plantuml.wasm": "\x00asm fake module",
	"wasm_exec.js":  "// wasm_exec",
	"plantuml.mjs": `export function load() {
	  return { render: (source) => ({ data: new TextEncoder().encode('<svg>' + source + '</svg>') }) };
	}`,
}

// sources writes a page with a style sheet and an image in a subdirectory
// into the site directory of a temporary repository root, whose LICENSE and
// NOTICE it also writes, and returns the site directory.
func sources(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	src := filepath.Join(root, "site")
	for name, data := range map[string]string{
		"site/index.html":     page,
		"site/style.css":      "body {}",
		"site/img/hero.svg":   "<svg/>",
		"site/playground.mjs": "export {}",
		"site/examples.mjs":   "export const examples = [{name: 'Sequence', source: 'Alice -> Bob'}]",
		"LICENSE":             "license",
		"NOTICE":              "notice",
	} {
		writeFile(t, filepath.Join(root, name), data)
	}
	return src
}

func writeFile(t *testing.T, name, data string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(name), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(name, []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
}

// githubOutput points GITHUB_OUTPUT to a temporary file and returns a
// function that reads it.
func githubOutput(t *testing.T) func() string {
	t.Helper()
	name := filepath.Join(t.TempDir(), "output")
	t.Setenv("GITHUB_OUTPUT", name)
	return func() string {
		data, _ := os.ReadFile(name)
		return string(data)
	}
}

// checkSite checks that out has the files of src and the module files.
func checkSite(t *testing.T, src, out string) {
	t.Helper()
	for _, name := range []string{"index.html", "style.css", "img/hero.svg", "playground.mjs"} {
		want, _ := os.ReadFile(filepath.Join(src, name))
		got, err := os.ReadFile(filepath.Join(out, name))
		if err != nil || !bytes.Equal(got, want) {
			t.Errorf("%s: %q, %v; want %q", name, got, err, want)
		}
	}
	for name, want := range moduleFiles {
		got, err := os.ReadFile(filepath.Join(out, "wasm", name))
		if err != nil || string(got) != want {
			t.Errorf("wasm/%s: %q, %v; want %q", name, got, err, want)
		}
	}
	wantSVG := "<svg>Alice -> Bob</svg>"
	preview := fmt.Sprintf("examples/%x.svg", sha256.Sum256([]byte(wantSVG)))
	got, err := os.ReadFile(filepath.Join(out, filepath.FromSlash(preview)))
	if err != nil || string(got) != wantSVG {
		t.Errorf("preview: %q, %v; want %q", got, err, wantSVG)
	}
	catalog, err := os.ReadFile(filepath.Join(out, "examples.mjs"))
	if err != nil || !strings.Contains(string(catalog), preview) {
		t.Errorf("assembled catalog missing %q: %s, %v", preview, catalog, err)
	}
}

func TestPreviewError(t *testing.T) {
	src := sources(t)
	build := t.TempDir()
	for name, data := range moduleFiles {
		writeFile(t, filepath.Join(build, name), data)
	}
	writeFile(t, filepath.Join(build, "plantuml.mjs"), `export function load() {
	  return { render: () => ({ error: { message: 'bad example' } }) };
	}`)
	output := githubOutput(t)
	out := filepath.Join(t.TempDir(), "site")
	err := run([]string{"-src", src, "-root", filepath.Dir(src), "-out", out, "-wasm", build}, new(bytes.Buffer))
	if err == nil || !strings.Contains(err.Error(), "Sequence: bad example") {
		t.Fatalf("preview failure: %v", err)
	}
	noOutput(t, out)
	if got := output(); got != "" {
		t.Errorf("GITHUB_OUTPUT = %q after failed preview generation", got)
	}
}

func noOutput(t *testing.T, out string) {
	t.Helper()
	if _, err := os.Stat(out); !os.IsNotExist(err) {
		t.Errorf("%s exists: %v", out, err)
	}
}

func TestLocalBuild(t *testing.T) {
	src := sources(t)
	build := t.TempDir()
	for name, data := range moduleFiles {
		writeFile(t, filepath.Join(build, name), data)
	}
	output := githubOutput(t)
	out := filepath.Join(t.TempDir(), "site")
	// A stale file of an earlier run is removed.
	writeFile(t, filepath.Join(out, "stale.txt"), "old")

	var stdout bytes.Buffer
	if err := run([]string{"-src", src, "-root", filepath.Dir(src), "-out", out, "-wasm", build}, &stdout); err != nil {
		t.Fatal(err)
	}
	checkSite(t, src, out)
	if _, err := os.Stat(filepath.Join(out, "stale.txt")); !os.IsNotExist(err) {
		t.Errorf("stale.txt is still in the site: %v", err)
	}
	if got := output(); got != "deploy=true\n" {
		t.Errorf("GITHUB_OUTPUT = %q, want deploy=true", got)
	}

	// A build without one of the module files writes nothing.
	os.Remove(filepath.Join(build, "wasm_exec.js"))
	out2 := filepath.Join(t.TempDir(), "site")
	if err := run([]string{"-src", src, "-root", filepath.Dir(src), "-out", out2, "-wasm", build}, &stdout); err == nil {
		t.Error("no error without wasm_exec.js")
	}
	noOutput(t, out2)
}

func TestUsage(t *testing.T) {
	src := sources(t)
	for _, args := range [][]string{
		{"-src", src},
		{"-src", src, "-out", t.TempDir()},
		{"-src", src, "-out", t.TempDir(), "-wasm", "a", "-download", "http://localhost"},
	} {
		if err := run(args, new(bytes.Buffer)); err == nil {
			t.Errorf("%q: no error", args)
		}
	}
	// A page without its release.
	writeFile(t, filepath.Join(src, "index.html"), strings.Replace(page, "gopuml-release", "release", 1))
	if err := run([]string{"-src", src, "-root", filepath.Dir(src), "-out", filepath.Join(t.TempDir(), "site"), "-wasm", t.TempDir()}, new(bytes.Buffer)); err == nil || !strings.Contains(err.Error(), "0 gopuml-release meta tags") {
		t.Errorf("page without release: %v", err)
	}
}

// archive returns a .tar.gz archive with the files at its root, as
// GoReleaser writes them, and a file that is not part of the module.
func archive(t *testing.T, files map[string]string) []byte {
	t.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	add := func(name, data string) {
		if err := tw.WriteHeader(&tar.Header{Name: name, Mode: 0o644, Size: int64(len(data)), Typeflag: tar.TypeReg}); err != nil {
			t.Fatal(err)
		}
		if _, err := tw.Write([]byte(data)); err != nil {
			t.Fatal(err)
		}
	}
	for name, data := range files {
		add(name, data)
	}
	add("README.md", "not part of the module")
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// releaseServer serves the files of the release v0.1.0 as GitHub serves
// release downloads, and 404 for everything else.
func releaseServer(t *testing.T, files map[string][]byte) string {
	t.Helper()
	return releaseServerFor(t, "v0.1.0", files)
}

func releaseServerFor(t *testing.T, tag string, files map[string][]byte) string {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name, matches := strings.CutPrefix(r.URL.Path, "/"+tag+"/")
		data, ok := files[name]
		if !matches || !ok {
			http.NotFound(w, r)
			return
		}
		w.Write(data)
	}))
	t.Cleanup(srv.Close)
	return srv.URL
}

// published returns the files of a published release v0.1.0 whose WASM
// archive has the files, with sum as its checksum (the right one when sum
// is empty).
func published(t *testing.T, files map[string]string, sum string) map[string][]byte {
	t.Helper()
	data := archive(t, files)
	if sum == "" {
		s := sha256.Sum256(data)
		sum = hex.EncodeToString(s[:])
	}
	return map[string][]byte{
		"checksums.txt":                   []byte(strings.Repeat("0", 64) + "  gopuml_0.1.0_linux_amd64.tar.gz\n" + sum + "  gopuml_0.1.0_wasm.tar.gz\n"),
		"gopuml_0.1.0_wasm.tar.gz":        data,
		"gopuml_0.1.0_linux_amd64.tar.gz": []byte("other archive"),
	}
}

func TestDownloadRelease(t *testing.T) {
	src := sources(t)
	output := githubOutput(t)
	out := filepath.Join(t.TempDir(), "site")
	var stdout bytes.Buffer
	if err := run([]string{"-src", src, "-root", filepath.Dir(src), "-out", out, "-download", releaseServer(t, published(t, moduleFiles, "")) + "/"}, &stdout); err != nil {
		t.Fatal(err)
	}
	checkSite(t, src, out)
	if got := output(); got != "deploy=true\n" {
		t.Errorf("GITHUB_OUTPUT = %q, want deploy=true", got)
	}

	// An archive without one of the module files writes nothing.
	partial := map[string]string{"plantuml.wasm": moduleFiles["plantuml.wasm"], "plantuml.mjs": moduleFiles["plantuml.mjs"]}
	out2 := filepath.Join(t.TempDir(), "site")
	err := run([]string{"-src", src, "-root", filepath.Dir(src), "-out", out2, "-download", releaseServer(t, published(t, partial, ""))}, &stdout)
	if err == nil || !strings.Contains(err.Error(), "has no wasm_exec.js") {
		t.Errorf("archive without wasm_exec.js: %v", err)
	}
	noOutput(t, out2)
}

func TestDownloadMismatch(t *testing.T) {
	src := sources(t)
	output := githubOutput(t)
	out := filepath.Join(t.TempDir(), "site")
	files := published(t, moduleFiles, strings.Repeat("ab", 32))
	err := run([]string{"-src", src, "-root", filepath.Dir(src), "-out", out, "-download", releaseServer(t, files)}, new(bytes.Buffer))
	if err == nil || !strings.Contains(err.Error(), "SHA-256") {
		t.Errorf("mismatch: %v", err)
	}
	noOutput(t, out)
	if got := output(); got != "" {
		t.Errorf("GITHUB_OUTPUT = %q, want nothing", got)
	}

	// A checksums file without the WASM archive writes nothing either.
	delete(files, "gopuml_0.1.0_wasm.tar.gz")
	files["checksums.txt"] = []byte(strings.Repeat("0", 64) + "  gopuml_0.1.0_linux_amd64.tar.gz\n")
	if err := run([]string{"-src", src, "-root", filepath.Dir(src), "-out", out, "-download", releaseServer(t, files)}, new(bytes.Buffer)); err == nil {
		t.Error("no error without the WASM archive in checksums.txt")
	}
	noOutput(t, out)
}

func TestDownloadUnpublished(t *testing.T) {
	// A snapshot must fail on a missing manifest. Only Pages treats
	// errUnpublished as a reason to skip deployment.
	base := releaseServer(t, nil)
	if _, err := downloadModule(base, "v0.1.0"); !errors.Is(err, errUnpublished) {
		t.Fatalf("missing checksums.txt: got %v, want errUnpublished", err)
	}
	src := sources(t)
	output := githubOutput(t)
	out := filepath.Join(t.TempDir(), "site")
	var stdout bytes.Buffer
	if err := run([]string{"-src", src, "-root", filepath.Dir(src), "-out", out, "-download", base}, &stdout); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(stdout.String(), "::notice::release v0.1.0 is not published: ") {
		t.Errorf("stdout = %q, want a notice", stdout.String())
	}
	noOutput(t, out)
	if got := output(); got != "deploy=false\n" {
		t.Errorf("GITHUB_OUTPUT = %q, want deploy=false", got)
	}

	// Another error status is a failure, not an unpublished release.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "unavailable", http.StatusServiceUnavailable)
	}))
	defer srv.Close()
	if err := run([]string{"-src", src, "-root", filepath.Dir(src), "-out", out, "-download", srv.URL}, new(bytes.Buffer)); err == nil {
		t.Error("no error for status 503")
	}
	noOutput(t, out)
}

func TestLicenseFiles(t *testing.T) {
	// The license files of the repository go next to the module, in both
	// modes.
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "LICENSE"), "MIT License of the repository")
	writeFile(t, filepath.Join(root, "NOTICE"), "notices of the repository")
	src := sources(t)
	build := t.TempDir()
	for name, data := range moduleFiles {
		writeFile(t, filepath.Join(build, name), data)
	}
	release := releaseServer(t, published(t, moduleFiles, ""))
	for _, mode := range [][]string{{"-wasm", build}, {"-download", release}} {
		out := filepath.Join(t.TempDir(), "site")
		if err := run(append([]string{"-src", src, "-root", root, "-out", out}, mode...), new(bytes.Buffer)); err != nil {
			t.Fatalf("%s: %v", mode[0], err)
		}
		for _, name := range []string{"LICENSE", "NOTICE"} {
			want, _ := os.ReadFile(filepath.Join(root, name))
			got, err := os.ReadFile(filepath.Join(out, "wasm", name))
			if err != nil || !bytes.Equal(got, want) {
				t.Errorf("%s: wasm/%s = %q, %v; want %q", mode[0], name, got, err, want)
			}
		}
	}

	// A root without NOTICE writes nothing.
	os.Remove(filepath.Join(root, "NOTICE"))
	out := filepath.Join(t.TempDir(), "site")
	if err := run([]string{"-src", src, "-root", root, "-out", out, "-wasm", build}, new(bytes.Buffer)); err == nil {
		t.Error("no error without NOTICE")
	}
	noOutput(t, out)
}

func TestPlaygroundRelease(t *testing.T) {
	const name = "gopuml_0.1.0_playground.tar.gz"
	const channel = "stdlib/tupadr3/sprite.spm"
	for _, tt := range []struct{ name, wantErr string }{
		{"complete", ""}, {"missing archive", "status 404"}, {"wrong checksum", "SHA-256"},
		{"missing channel", channel}, {"missing notice", "NOTICE"}, {"invalid path", "invalid"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			files := maps.Clone(moduleFiles)
			files["stdlib.json"] = `["tupadr3/sprite.spm"]`
			files["runtime.mjs"] = "// runtime"
			files[channel] = "sprite bytes"
			files["LICENSE"], files["NOTICE"] = "release license", "release notice"
			switch tt.name {
			case "missing channel":
				delete(files, channel)
			case "missing notice":
				delete(files, "NOTICE")
			case "invalid path":
				files["stdlib.json"] = `["../sprite.spm"]`
			}
			// Keep a working standalone archive available in all cases.
			release := published(t, moduleFiles, "")
			data := archive(t, files)
			release[name] = data
			sum := sha256.Sum256(data)
			if tt.name == "wrong checksum" {
				sum[0]++
			}
			if tt.name == "missing archive" {
				delete(release, name)
			}
			release["checksums.txt"] = fmt.Appendf(release["checksums.txt"], "%x  %s\n", sum, name)
			src := sources(t)
			out := filepath.Join(t.TempDir(), "gopuml")
			output := githubOutput(t)
			err := run([]string{"-src", src, "-root", filepath.Dir(src), "-out", out, "-download", releaseServer(t, release)}, io.Discard)
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("want %q, got %v", tt.wantErr, err)
				}
				noOutput(t, out)
				if output() != "" {
					t.Fatal("failed archive enabled deployment")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if output() != "deploy=true\n" {
				t.Fatal("complete build did not enable deployment")
			}
			entry, err := os.ReadFile(filepath.Join(out, "wasm", "plantuml.mjs"))
			if err != nil {
				t.Fatal(err)
			}
			bundle := regexp.MustCompile(`'\./([0-9a-f]{64})/plantuml\.mjs'`).FindSubmatch(entry)
			if bundle == nil {
				t.Fatalf("invalid entry point: %s", entry)
			}
			for name, want := range files {
				dir := filepath.Join(out, "wasm")
				if slices.Contains(licenseFiles, name) {
					want = strings.ToLower(name)
				} else {
					dir = filepath.Join(dir, string(bundle[1]))
				}
				data, err := os.ReadFile(filepath.Join(dir, name))
				if err != nil || string(data) != want {
					t.Errorf("%s: %q, %v", name, data, err)
				}
			}
		})
	}
}
