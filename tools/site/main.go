// SPDX-License-Identifier: MIT
// Provenance: original

// Command site assembles the landing page and the WebAssembly module of its
// playground into a directory that GitHub Pages or any static file server
// can serve.
//
// It copies the page (-src, site/ by default) and reads the release it names
// from its gopuml-release meta tag. The module comes either from a local
// build (-wasm for standalone or -playground for the slim build) or from that
// release’s playground archive or its standalone archive for older releases
// (-download), verified against the release checksums. The LICENSE and NOTICE of the
// repository (-root) go next to the module. Node.js renders the example
// previews with that module before the site is published. When the release is not
// published yet (its checksums file answers 404), it prints a notice, writes
// nothing and succeeds. Nothing is written when a check fails.
//
// When GITHUB_OUTPUT is set, it appends deploy=true, or deploy=false when it
// wrote nothing, to the file it names.
//
// Usage: go run ./tools/site -out dir (-wasm dir | -playground dir | -download url) [-src dir] [-root dir]
package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"log"
	"maps"
	"net/http"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// wasmFiles are the files of the module, in the wasm directory of the site.
var wasmFiles = []string{"plantuml.wasm", "wasm_exec.js", "plantuml.mjs"}

// licenseFiles are the files of the repository root that go next to the
// module.
var licenseFiles = []string{"LICENSE", "NOTICE"}

var releaseMeta = regexp.MustCompile(`<meta name="gopuml-release" content="(v\d+\.\d+\.\d+)">`)

//go:embed previews.mjs
var previewScript string

func main() {
	log.SetFlags(0)
	if err := run(os.Args[1:], os.Stdout); err != nil {
		log.Fatal(err)
	}
}

func run(args []string, stdout io.Writer) error {
	fl := flag.NewFlagSet("site", flag.ContinueOnError)
	src := fl.String("src", "site", "directory of the page")
	root := fl.String("root", ".", "repository root, whose LICENSE and NOTICE go next to the module")
	out := fl.String("out", "", "output directory, replaced by the site")
	local := fl.String("wasm", "", "directory of a local build of the module")
	playground := fl.String("playground", "", "directory of a local playground build")
	download := fl.String("download", "", "base URL of the release downloads")
	if err := fl.Parse(args); err != nil {
		return err
	}
	modes := slices.DeleteFunc([]string{*local, *playground, *download}, func(v string) bool { return v == "" })
	if *out == "" || len(modes) != 1 {
		return errors.New("usage: site -out dir (-wasm dir | -playground dir | -download url) [-src dir] [-root dir]")
	}

	tag, err := release(*src)
	if err != nil {
		return err
	}
	notices, err := readFiles(*root, licenseFiles)
	if err != nil {
		return err
	}
	var module map[string][]byte
	if *local != "" {
		module, err = readFiles(*local, wasmFiles)
	} else if *playground != "" {
		inventory, e := os.ReadFile(filepath.Join(*playground, "stdlib.json"))
		if e != nil {
			return e
		}
		names, e := playgroundFiles(inventory)
		if e != nil {
			return e
		}
		module, err = readFiles(*playground, names)
	} else {
		module, err = downloadModule(strings.TrimSuffix(*download, "/"), tag)
	}
	if errors.Is(err, errUnpublished) {
		fmt.Fprintf(stdout, "::notice::%v; nothing to deploy\n", err)
		return setOutput(false)
	}
	if err != nil {
		return err
	}
	maps.Copy(module, notices)
	if err := write(*src, *out, module); err != nil {
		os.RemoveAll(*out)
		return err
	}
	fmt.Fprintf(stdout, "site of %s written to %s\n", tag, *out)
	return setOutput(true)
}

// release returns the release that the page in src names.
func release(src string) (string, error) {
	page, err := os.ReadFile(filepath.Join(src, "index.html"))
	if err != nil {
		return "", err
	}
	m := releaseMeta.FindAllSubmatch(page, -1)
	if len(m) != 1 {
		return "", fmt.Errorf("%s: %d gopuml-release meta tags, want 1", filepath.Join(src, "index.html"), len(m))
	}
	return string(m[0][1]), nil
}

// readFiles reads the named files of dir: the module of a local build, or
// the license files of the repository.
func readFiles(dir string, names []string) (map[string][]byte, error) {
	files := map[string][]byte{}
	for _, name := range names {
		data, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			return nil, err
		}
		files[name] = data
	}
	return files, nil
}

var errUnpublished = errors.New("not published")

// downloadModule downloads the WASM archive of the release tag from base,
// checks it against the checksums file of the release and returns its
// files.
func downloadModule(base, tag string) (map[string][]byte, error) {
	sums, status, err := get(base + "/" + tag + "/checksums.txt")
	if err != nil {
		return nil, err
	}
	if status == http.StatusNotFound {
		return nil, fmt.Errorf("release %s is %w: %s/%s/checksums.txt answers 404", tag, errUnpublished, base, tag)
	}
	if status != http.StatusOK {
		return nil, fmt.Errorf("%s/%s/checksums.txt: status %d", base, tag, status)
	}
	prefix := "gopuml_" + strings.TrimPrefix(tag, "v")
	checksums := map[string]string{}
	for line := range strings.SplitSeq(string(sums), "\n") {
		if f := strings.Fields(line); len(f) == 2 {
			checksums[f[1]] = f[0]
		}
	}
	archive := prefix + "_playground.tar.gz"
	want, playground := checksums[archive]
	if !playground {
		archive = prefix + "_wasm.tar.gz"
		want = checksums[archive]
	}
	if want == "" {
		return nil, fmt.Errorf("checksums.txt of %s has no %s", tag, archive)
	}
	data, status, err := get(base + "/" + tag + "/" + archive)
	if err != nil {
		return nil, err
	}
	if status != http.StatusOK {
		return nil, fmt.Errorf("%s/%s/%s: status %d", base, tag, archive, status)
	}
	sum := sha256.Sum256(data)
	if got := hex.EncodeToString(sum[:]); got != want {
		return nil, fmt.Errorf("%s: SHA-256 %s, checksums.txt has %s", archive, got, want)
	}
	return unpack(archive, data, playground)
}

// get returns the body and the status of a GET request.
func get(url string) ([]byte, int, error) {
	resp, err := http.Get(url)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	return body, resp.StatusCode, err
}

// unpack returns the files of the module in a .tar.gz archive.
func unpack(name string, data []byte, playground bool) (map[string][]byte, error) {
	gz, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	module := map[string][]byte{}
	tr := tar.NewReader(gz)
	for {
		h, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		if h.Typeflag != tar.TypeReg {
			continue
		}
		key := path.Base(h.Name)
		if playground {
			key = h.Name
			if !fs.ValidPath(key) {
				return nil, fmt.Errorf("%s: invalid archive path %q", name, key)
			}
			if !slices.Contains(wasmFiles, key) && !slices.Contains(licenseFiles, key) && key != "runtime.mjs" && key != "stdlib.json" && !strings.HasPrefix(key, "stdlib/") {
				continue
			}
		} else if !slices.Contains(wasmFiles, key) {
			continue
		}
		if _, ok := module[key]; ok {
			return nil, fmt.Errorf("%s: duplicate %s", name, key)
		}
		if module[key], err = io.ReadAll(tr); err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
	}
	required := wasmFiles
	if playground {
		required, err = playgroundFiles(module["stdlib.json"])
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		required = append(required, licenseFiles...)
	}
	for _, f := range required {
		if module[f] == nil {
			return nil, fmt.Errorf("%s has no %s", name, f)
		}
	}
	if len(module) != len(required) {
		return nil, fmt.Errorf("%s: unlisted library data", name)
	}
	return module, nil
}

// playgroundFiles is the complete runtime inventory, relative to the module.
func playgroundFiles(inventory []byte) ([]string, error) {
	var channels []string
	if err := json.Unmarshal(inventory, &channels); err != nil {
		return nil, fmt.Errorf("stdlib.json: %w", err)
	}
	if len(channels) == 0 {
		return nil, errors.New("empty stdlib.json")
	}
	names := append(slices.Clone(wasmFiles), "runtime.mjs", "stdlib.json")
	seen := map[string]bool{}
	for _, channel := range channels {
		if !channelPath.MatchString(channel) || seen[channel] {
			return nil, fmt.Errorf("stdlib.json: invalid or duplicate channel %q", channel)
		}
		seen[channel] = true
		names = append(names, "stdlib/"+channel)
	}
	return names, nil
}

var channelPath = regexp.MustCompile(`^[a-z0-9][a-z0-9.-]*/(puml|sprite|svg|json|image)\.spm$`)

// write replaces out with the files of src and the module, with its license
// files, in out/wasm.
func write(src, out string, module map[string][]byte) error {
	if err := os.RemoveAll(out); err != nil {
		return err
	}
	err := filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, p)
		if err != nil {
			return err
		}
		if d.IsDir() {
			return os.MkdirAll(filepath.Join(out, rel), 0o755)
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		if rel == "index.html" && module["stdlib.json"] != nil {
			data = bytes.Replace(data, []byte("<!-- library-help -->"), []byte(" Standard-library files load the first time your diagram needs them."), 1)
		}
		return os.WriteFile(filepath.Join(out, rel), data, 0o644)
	})
	if err != nil {
		return err
	}
	dir := filepath.Join(out, "wasm")
	bundle := ""
	if _, ok := module["stdlib.json"]; ok {
		// Relative imports and channel URLs stay together when a new site is deployed.
		digest := sha256.New()
		for _, name := range slices.Sorted(maps.Keys(module)) {
			if slices.Contains(licenseFiles, name) {
				continue
			}
			fmt.Fprintf(digest, "%s\x00%x\n", name, sha256.Sum256(module[name]))
		}
		bundle = fmt.Sprintf("%x", digest.Sum(nil))
	}
	for name, data := range module {
		folder := dir
		if !slices.Contains(licenseFiles, name) {
			folder = filepath.Join(dir, bundle)
		}
		target := filepath.Join(folder, name)
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(target, data, 0o644); err != nil {
			return err
		}
	}
	if bundle != "" {
		loader := fmt.Sprintf("export { load } from './%s/plantuml.mjs';\n", bundle)
		if err := os.WriteFile(filepath.Join(dir, "plantuml.mjs"), []byte(loader), 0o644); err != nil {
			return err
		}
	}
	cmd := exec.Command("node", "--input-type=module", "-")
	cmd.Dir = out
	cmd.Stdin = strings.NewReader(previewScript)
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("generate playground previews: %w\n%s", err, output)
	}
	return nil
}

// setOutput appends the deploy output of the step to the file that
// GITHUB_OUTPUT names, when it is set.
func setOutput(deploy bool) error {
	name := os.Getenv("GITHUB_OUTPUT")
	if name == "" {
		return nil
	}
	f, err := os.OpenFile(name, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	if _, err := fmt.Fprintf(f, "deploy=%t\n", deploy); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}
