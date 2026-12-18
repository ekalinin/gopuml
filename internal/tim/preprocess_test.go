// SPDX-License-Identifier: MIT
// Provenance: original

package tim

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"maps"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/fstest"
	"testing/synctest"
	"time"

	"github.com/ekalinin/gopuml/internal/core"
	"github.com/ekalinin/gopuml/internal/security"
)

// preprocessBlock preprocesses the first block of src, read from dir.
func preprocessBlock(t *testing.T, src string, access *security.Access, dir string) (*Result, error) {
	t.Helper()
	ctx := core.NewRenderContext()
	if dir != "" {
		ctx.CurrentDir = dir
	}
	blocks := core.BuildBlocks(src, "string", nil)
	if len(blocks) == 0 {
		t.Fatal("no block")
	}
	return Preprocess(ctx, access, blocks[0].Lines, nil)
}

func memAccess(profile security.Profile, files map[string]string) *security.Access {
	fsys := fstest.MapFS{}
	for name, content := range files {
		fsys[name] = &fstest.MapFile{Data: []byte(content)}
	}
	return &security.Access{Config: security.Config{Profile: profile}, FS: fsys}
}

func wantLines(t *testing.T, res *Result, err error, want ...string) {
	t.Helper()
	if err != nil {
		t.Fatalf("unexpected error %v", err)
	}
	got := res.PreprocLines()
	if !slices.Equal(got, want) {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func wantError(t *testing.T, err error, message string, position int) {
	t.Helper()
	e, ok := errors.AsType[*EaterException](err)
	if !ok {
		t.Fatalf("got %v, want the error %q", err, message)
	}
	if e.Message != message {
		t.Errorf("message %q, want %q", e.Message, message)
	}
	if e.Location.Location == nil || e.Location.Location.Position != position {
		t.Errorf("error at %+v, want position %d", e.Location.Location, position)
	}
}

func TestSpecScenarios(t *testing.T) {
	access := memAccess(security.Legacy, nil)
	tests := []struct {
		name string
		src  string
		want []string
	}{
		{"variable in a message", "@startuml\n!$user = \"Alice\"\n$user -> Bob : hi\n@enduml\n",
			[]string{"@startuml", "Alice -> Bob : hi", "@enduml"}},
		{"conditional assignment keeps the existing value", "@startuml\n!$color = \"red\"\n!$color ?= \"blue\"\nA : $color\n@enduml\n",
			[]string{"@startuml", "A : red", "@enduml"}},
		{"legacy macro with arguments", "@startuml\n!define SEND(a,b) a -> b\nSEND(Alice,Bob)\n@enduml\n",
			[]string{"@startuml", "Alice -> Bob", "@enduml"}},
		{"if-else branch", "@startuml\n!$n = 2\n!if $n > 1\nA -> B : many\n!else\nA -> B : one\n!endif\n@enduml\n",
			[]string{"@startuml", "A -> B : many", "@enduml"}},
		{"while loop", "@startuml\n!$i = 0\n!while $i < 3\nA -> B : $i\n!$i = $i + 1\n!endwhile\n@enduml\n",
			[]string{"@startuml", "A -> B : 0", "A -> B : 1", "A -> B : 2", "@enduml"}},
		{"procedure call with default argument", "@startuml\n!procedure $msg($to, $text=\"ping\")\nA -> $to : $text\n!endprocedure\n$msg(\"B\")\n@enduml\n",
			[]string{"@startuml", "A -> B : ping", "@enduml"}},
		{"function return value", "@startuml\n!function $double($x)\n!return $x * 2\n!endfunction\nA -> B : $double(21)\n@enduml\n",
			[]string{"@startuml", "A -> B : 42", "@enduml"}},
		{"string builtins", "@startuml\nA : %strlen(\"abc\") %upper(\"abc\")\n@enduml\n",
			[]string{"@startuml", "A : 3 ABC", "@enduml"}},
		{"JSON member access", "@startuml\n!$data = { \"name\": \"api\", \"ports\": [80, 443] }\nA -> B : $data.ports[1]\n@enduml\n",
			[]string{"@startuml", "A -> B : 443", "@enduml"}},
		{"layout pragma is passed on", "@startuml\n!pragma layout elk\nclass A\n@enduml\n",
			[]string{"@startuml", "!pragma layout elk", "class A", "@enduml"}},
		{"undefined function in diagram text", "@startuml\nA -> B : $missing(1)\n@enduml\n",
			[]string{"@startuml", "A -> B : $missing(1)", "@enduml"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res, err := preprocessBlock(t, tt.src, access, "")
			wantLines(t, res, err, tt.want...)
		})
	}
}

func TestSpecErrors(t *testing.T) {
	access := memAccess(security.Legacy, nil)
	tests := []struct {
		name     string
		src      string
		message  string
		position int
	}{
		{"undefined function", "@startuml\nAlice -> Bob : hi\n!$x = $missing(1)\n@enduml\n", "Unknown built-in function $missing", 2},
		{"failing assertion", "@startuml\nAlice -> Bob : hi\n!assert 1 == 2 : \"numbers differ\"\n@enduml\n", "Assertion error : numbers differ", 2},
		{"missing include", "@startuml\nAlice -> Bob : hi\n!include missing.iuml\n@enduml\n", "cannot include missing.iuml", 2},
		{"unbalanced endif", "@startuml\n!endif\n@enduml\n", "No if related to this endif", 1},
		{"wrong argument count", "@startuml\n!function $f($a)\n!return $a\n!endfunction\n!$x = $f(1, 2)\n@enduml\n", "Unknown built-in function $f", 4},
		{"invalid expression", "@startuml\n!$x = \"abc\n@enduml\n", "a001", 1},
		{"runtime exception at top level", "@startuml\n!$x = 1 / 0\n@enduml\n", "Fatal parsing error", 1},
		{"infinite recursion", "@startuml\n!function $r($n)\n!return $r($n + 1)\n!endfunction\nA : $r(1)\n@enduml\n", "Too many nested calls (infinite recursion?)", 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res, err := preprocessBlock(t, tt.src, access, "")
			wantError(t, err, tt.message, tt.position)
			last := res.Lines[len(res.Lines)-1]
			if last.PreprocessorError != tt.message {
				t.Errorf("last line %+v, want the error %q", last, tt.message)
			}
		})
	}
}

// TestStdlibIncludeNotBundledError checks the spec scenario "Library not
// bundled": upstream bundles adaml, this build excludes it for its license.
func TestStdlibIncludeNotBundledError(t *testing.T) {
	src := "@startuml\nAlice -> Bob : hi\n!include <adaml/AdaML>\n@enduml\n"
	res, err := preprocessBlock(t, src, memAccess(security.Legacy, nil), "")
	wantError(t, err, "cannot include <adaml/AdaML> (library adaml is not bundled)", 2)
	if got := res.PreprocLines(); !slices.Equal(got, []string{"@startuml", "Alice -> Bob : hi", "!include <adaml/AdaML>"}) {
		t.Errorf("lines %q", got)
	}

	// A library is included, relative to its own folder. Upstream reads
	// nothing from a library without metadata.
	stdlib := NewStdlib(map[string]map[string][]byte{
		"mylib": {"info.spm": []byte("name=mylib\n"), "sub/part.puml": []byte("A -> B : from mylib\n")},
	})
	ctx := core.NewRenderContext()
	blocks := core.BuildBlocks("@startuml\n!include <MyLib/sub/part>\n@enduml\n", "string", nil)
	res, err = PreprocessWith(ctx, memAccess(security.Legacy, nil), blocks[0].Lines, Options{Stdlib: stdlib})
	wantLines(t, res, err, "@startuml", "A -> B : from mylib", "@enduml")
	if loc := res.Lines[1].Location; loc.Desc != "<MyLib/sub/part>" {
		t.Errorf("location %+v", loc)
	}
}

func TestIncludeFromFiles(t *testing.T) {
	dir := t.TempDir()
	write := func(name, content string) {
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("diagrams/common/style.iuml", "Bob -> Carol : style\n")
	write("common/style.iuml", "wrong file\n")
	write("a.iuml", "Alice -> Bob : from a.iuml\n")
	src := "@startuml\n!include common/style.iuml\n@enduml\n"

	t.Run("relative to the including file", func(t *testing.T) {
		access := &security.Access{Config: security.Config{Profile: security.Legacy}}
		res, err := preprocessBlock(t, src, access, filepath.Join(dir, "diagrams"))
		wantLines(t, res, err, "@startuml", "Bob -> Carol : style", "@enduml")
		if len(res.Included) != 1 || !strings.HasSuffix(res.Included[0], filepath.Join("diagrams", "common", "style.iuml")) {
			t.Errorf("included %q", res.Included)
		}
	})
	t.Run("include once twice", func(t *testing.T) {
		access := &security.Access{Config: security.Config{Profile: security.Legacy}}
		_, err := preprocessBlock(t, "@startuml\n!include_once a.iuml\n!include_once a.iuml\n@enduml\n", access, dir)
		wantError(t, err, "This file has already been included", 2)
	})
	t.Run("sandbox blocks local files", func(t *testing.T) {
		access := &security.Access{Config: security.Config{Profile: security.Sandbox}}
		_, err := preprocessBlock(t, "@startuml\nAlice -> Bob : hi\n!include a.iuml\n@enduml\n", access, dir)
		wantError(t, err, "cannot include a.iuml", 2)
		if !errors.Is(err, security.ErrDenied) {
			t.Errorf("expected denial, got %v", err)
		}
		_, err = preprocessBlock(t, "@startuml\n!includesub a.iuml!part\n@enduml\n", access, dir)
		wantError(t, err, "cannot include a.iuml!part", 1)
		if !errors.Is(err, security.ErrDenied) {
			t.Errorf("expected denial for includesub, got %v", err)
		}
	})
	t.Run("permitted include path after a denied directory", func(t *testing.T) {
		// Files on the include path are opened by their canonical name.
		allowed, err := filepath.EvalSymlinks(filepath.Join(dir, "diagrams"))
		if err != nil {
			t.Fatal(err)
		}
		access := &security.Access{Config: security.Config{Profile: security.Internet, IncludePaths: []string{allowed}}}
		res, err := preprocessBlock(t, src, access, dir)
		wantLines(t, res, err, "@startuml", "Bob -> Carol : style", "@enduml")
		_, err = preprocessBlock(t, "@startuml\n!include a.iuml\n@enduml\n", access, dir)
		wantError(t, err, "cannot include a.iuml", 1)
		if errors.Is(err, security.ErrDenied) {
			t.Errorf("a miss in the permitted directory was reported as a denial")
		}
	})
	t.Run("system paths are denied by default", func(t *testing.T) {
		access := &security.Access{Config: security.Config{Profile: security.Legacy}}
		_, err := preprocessBlock(t, "@startuml\nAlice -> Bob : hi\n!include /etc/passwd\n@enduml\n", access, dir)
		wantError(t, err, "cannot include /etc/passwd", 2)
	})
	t.Run("default access from the render context", func(t *testing.T) {
		ctx := core.NewRenderContext()
		ctx.CurrentDir = dir
		blocks := core.BuildBlocks("@startuml\n!include a.iuml\n@enduml\n", "string", nil)
		res, err := Preprocess(ctx, nil, blocks[0].Lines, nil)
		wantLines(t, res, err, "@startuml", "Alice -> Bob : from a.iuml", "@enduml")
		ctx.SecurityProfile = "SANDBOX"
		_, err = Preprocess(ctx, nil, blocks[0].Lines, nil)
		wantError(t, err, "cannot include a.iuml", 1)
	})
}

// TestIncludeRegistry checks that a local file included with a selector
// is recorded: !include skips it, !include_once refuses it, !include_many
// includes it again.
func TestIncludeRegistry(t *testing.T) {
	dir := t.TempDir()
	write := func(name, content string) {
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("a.iuml", "A -> B : a\n")
	write("common.puml", "C -> D : common\n")
	write("x/one.puml", "!include ../common.puml\nX -> Y : one\n")
	write("y/two.puml", "!include ../common.puml\nX -> Y : two\n")
	write("self.iuml", "S -> T : self\n!include self.iuml\n")
	write("multi.puml", "@startuml\nfirst\n@enduml\n@startuml\nsecond\n@enduml\n")
	access := &security.Access{Config: security.Config{Profile: security.Legacy}}
	run := func(body string) (*Result, error) {
		return preprocessBlock(t, "@startuml\n"+body+"@enduml\n", access, dir)
	}

	res, err := run("!include a.iuml\n!include a.iuml\n")
	wantLines(t, res, err, "@startuml", "A -> B : a", "@enduml")
	_, err = run("!include_once a.iuml\n!include_once a.iuml\n")
	wantError(t, err, "This file has already been included", 2)
	_, err = run("!include a.iuml\n!include_once a.iuml\n")
	wantError(t, err, "This file has already been included", 2)
	res, err = run("!include_many a.iuml\n!include_many a.iuml\n")
	wantLines(t, res, err, "@startuml", "A -> B : a", "A -> B : a", "@enduml")
	res, err = run("!include x/one.puml\n!include y/two.puml\n")
	wantLines(t, res, err, "@startuml", "C -> D : common", "X -> Y : one", "X -> Y : two", "@enduml")
	res, err = run("!include self.iuml\n")
	wantLines(t, res, err, "@startuml", "S -> T : self", "@enduml")
	res, err = run("!include multi.puml!0\n!include multi.puml!1\n!include multi.puml!0\n")
	wantLines(t, res, err, "@startuml", "first", "second", "@enduml")
}

// TestIncludeSelector checks the selector of a local include: the index or
// the id of a diagram of the file.
func TestIncludeSelector(t *testing.T) {
	dir := t.TempDir()
	write := func(name, content string) {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("multi.puml", "@startuml(id=one)\nfirst\n@enduml\n@startuml(id=two)\nsecond\n@enduml\n")
	write("plain.iuml", "plain line\n")
	access := &security.Access{Config: security.Config{Profile: security.Legacy}}
	run := func(include string) (*Result, error) {
		return preprocessBlock(t, "@startuml\n!include "+include+"\n@enduml\n", access, dir)
	}

	res, err := run("multi.puml!1")
	wantLines(t, res, err, "@startuml", "second", "@enduml")
	res, err = run("multi.puml!two")
	wantLines(t, res, err, "@startuml", "second", "@enduml")
	res, err = run("multi.puml")
	wantLines(t, res, err, "@startuml", "first", "@enduml")
	res, err = run("plain.iuml!1")
	wantLines(t, res, err, "@startuml", "plain line", "@enduml")
	for _, selector := range []string{"5", "99999999999", "a(b", ""} {
		_, err = run("multi.puml!" + selector)
		wantError(t, err, "cannot include multi.puml!"+selector, 1)
	}
}

// zipArchive returns a zip archive of files.
func zipArchive(t *testing.T, files map[string]string) []byte {
	t.Helper()
	var buf bytes.Buffer
	w := zip.NewWriter(&buf)
	for _, name := range slices.Sorted(maps.Keys(files)) {
		f, err := w.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := f.Write([]byte(files[name])); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// TestZipImport checks that the entries of an archive given to !import can
// be included, from the root of the archive.
func TestZipImport(t *testing.T) {
	dir := t.TempDir()
	archive := zipArchive(t, map[string]string{
		"lib/part.iuml":   "A -> B : part\n",
		"lib/nested.iuml": "!include part.iuml\n!include top.iuml\n",
		"top.iuml":        "C -> D : top\n",
		"lib/subs.iuml":   "!startsub X\nE -> F : sub\n!endsub\n",
	})
	if err := os.WriteFile(filepath.Join(dir, "archive.zip"), archive, 0o644); err != nil {
		t.Fatal(err)
	}
	legacy := &security.Access{Config: security.Config{Profile: security.Legacy}}
	run := func(access *security.Access, body string) (*Result, error) {
		return preprocessBlock(t, "@startuml\n"+body+"@enduml\n", access, dir)
	}

	res, err := run(legacy, "!import archive.zip\n!include lib/part.iuml\n")
	wantLines(t, res, err, "@startuml", "A -> B : part", "@enduml")
	// relative to the entry, then from the root of the archive
	res, err = run(legacy, "!import archive.zip\n!include lib/nested.iuml\n")
	wantLines(t, res, err, "@startuml", "A -> B : part", "C -> D : top", "@enduml")
	res, err = run(legacy, "!import archive.zip\n!includesub lib/subs.iuml!X\n")
	wantLines(t, res, err, "@startuml", "E -> F : sub", "@enduml")
	_, err = run(legacy, "!import archive.zip\n!include lib/missing.iuml\n")
	wantError(t, err, "cannot include lib/missing.iuml", 2)
	_, err = run(legacy, "!include lib/part.iuml\n!import archive.zip\n")
	wantError(t, err, "cannot include lib/part.iuml", 1)
	_, err = run(&security.Access{Config: security.Config{Profile: security.Sandbox}}, "!import archive.zip\n")
	wantError(t, err, "Cannot import", 1)

	// The files of the caller, as the WebAssembly build gives them
	fsys := memAccess(security.Sandbox, map[string]string{"archive.zip": string(archive)})
	fsys.Config.HostFiles = true
	res, err = preprocessBlock(t, "@startuml\n!import archive.zip\n!include lib/part.iuml\n@enduml\n", fsys, "/")
	wantLines(t, res, err, "@startuml", "A -> B : part", "@enduml")
}

// fakeResolver makes every host resolve to a public address, so that the
// URL checks of the security profile accept the test server.
func fakeResolver(string) ([]net.IP, error) { return []net.IP{net.ParseIP("93.184.216.34")}, nil }

// clientTo returns an HTTP client that sends every request to server.
func clientTo(server *httptest.Server) *http.Client {
	addr := server.Listener.Addr().String()
	return &http.Client{Transport: &http.Transport{
		DialContext: func(ctx context.Context, network, _ string) (net.Conn, error) {
			return (&net.Dialer{}).DialContext(ctx, network, addr)
		},
	}}
}

func TestWhileDeadline(t *testing.T) {
	const src = "@startuml\n!$i = 0\n!while $i < 900\n!$i = $i + 1\nA : %now()\n!endwhile\n@enduml\n"
	lines := core.BuildBlocks(src, "string", nil)[0].Lines
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithTimeout(t.Context(), time.Second)
		defer cancel()
		calls := 0
		opts := Options{Now: func() time.Time {
			calls++
			// Advance the test clock past the deadline in the loop body.
			time.Sleep(2 * time.Second)
			return time.Now()
		}}
		res, err := PreprocessContext(ctx, core.NewRenderContext(), nil, lines, opts)
		if !errors.Is(err, context.DeadlineExceeded) || res != nil || calls != 1 {
			t.Fatalf("error %v, result %v, iterations %d", err, res != nil, calls)
		}
	})
}

type waitForTimeout struct{}

func (waitForTimeout) RoundTrip(r *http.Request) (*http.Response, error) {
	<-r.Context().Done()
	return nil, r.Context().Err()
}

func TestIncludeProfileTimeout(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		access := &security.Access{
			Config: security.Config{Profile: security.Internet, LookupIP: fakeResolver},
			HTTP:   &http.Client{Transport: waitForTimeout{}},
		}
		src := "@startuml\n!include http://example.com/style.iuml\n@enduml\n"
		lines := core.BuildBlocks(src, "string", nil)[0].Lines
		res, err := PreprocessContext(t.Context(), core.NewRenderContext(), access, lines, Options{})
		wantError(t, err, "Cannot open URL", 1)
		if res == nil || errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("profile timeout escaped as a caller deadline: %v", err)
		}
	})
}

func TestURLInclude(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/style.iuml":
			w.Write([]byte("Bob -> Carol : from url\n"))
		case "/multi.puml":
			w.Write([]byte("@startuml(id=one)\nfirst\n@enduml\n@startuml(id=two)\nsecond\n@enduml\n"))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	access := func(p security.Profile) *security.Access {
		return &security.Access{Config: security.Config{Profile: p, LookupIP: fakeResolver}, HTTP: clientTo(server)}
	}

	res, err := preprocessBlock(t, "@startuml\n!include http://example.com/style.iuml\n@enduml\n", access(security.Internet), "")
	wantLines(t, res, err, "@startuml", "Bob -> Carol : from url", "@enduml")
	if loc := res.Lines[1].Location; loc.Desc != "http://example.com/style.iuml" || loc.Parent == nil {
		t.Errorf("location %+v", loc)
	}

	res, err = preprocessBlock(t, "@startuml\n!include http://example.com/multi.puml!two\n!include http://example.com/multi.puml!0\n@enduml\n", access(security.Internet), "")
	wantLines(t, res, err, "@startuml", "second", "first", "@enduml")

	_, err = preprocessBlock(t, "@startuml\n!include http://example.com/missing.iuml\n@enduml\n", access(security.Internet), "")
	wantError(t, err, "Cannot open URL", 1)
	if errors.Is(err, security.ErrDenied) {
		t.Error("a 404 was reported as a denial")
	}

	_, err = preprocessBlock(t, "@startuml\n!include http://example.com/style.iuml\n@enduml\n", access(security.Sandbox), "")
	wantError(t, err, "Cannot open URL", 1)
	if !errors.Is(err, security.ErrDenied) {
		t.Errorf("expected denial, got %v", err)
	}
}

type mapThemes map[string]string

func (m mapThemes) Theme(name string) ([]byte, bool) {
	s, ok := m[name]
	return []byte(s), ok
}

func TestThemeHook(t *testing.T) {
	src := "@startuml\n!theme demo\nA : $themevar\n@enduml\n"
	blocks := core.BuildBlocks(src, "string", nil)
	ctx := core.NewRenderContext()

	_, err := PreprocessWith(ctx, memAccess(security.Legacy, nil), blocks[0].Lines, Options{})
	wantError(t, err, "Cannot load theme demo", 1)

	themes := mapThemes{"demo": "---\nauthor: me\n---\nskinparam backgroundColor red\n!$themevar = \"themed\"\n"}
	res, err := PreprocessWith(ctx, memAccess(security.Legacy, nil), blocks[0].Lines, Options{Themes: themes})
	wantLines(t, res, err, "@startuml", "skinparam backgroundColor red", "A : themed", "@enduml")
	if got := res.ThemeMetadata.String(); got != `{"author":"me"}` {
		t.Errorf("metadata %s", got)
	}
}

func TestLogDumpMemoryOptionAndIncludeDef(t *testing.T) {
	src := "@startdef(id=d)\nA -> B : def\n@enddef\n@startuml\n!$b = 2\n!log value $b\n!dump_memory\n!option handwritten\n!includedef d\n@enduml\n"
	ctx := core.NewRenderContext()
	defs := &BlockDefinitions{}
	var last *Result
	for _, b := range core.BuildBlocks(src, "string", nil) {
		res, err := Preprocess(ctx, memAccess(security.Legacy, nil), b.Lines, defs)
		if err != nil {
			t.Fatal(err)
		}
		defs.Add(res.Lines)
		last = res
	}
	wantLines(t, last, nil, "@startuml", "A -> B : def", "@enduml")
	if !slices.Equal(last.Log, []string{"[Log] value 2"}) {
		t.Errorf("log %q", last.Log)
	}
	if !slices.Equal(last.Info, []string{"[MemGlobal] Start of memory_dump ", "[MemGlobal] Number of variable(s) : 1", "[MemGlobal] $b = 2", "[MemGlobal] End of memory_dump"}) {
		t.Errorf("info %q", last.Info)
	}
	if v, ok := last.Artifact.OptionValue("HANDWRITTEN"); !ok || v != "true" || !last.Artifact.OptionIsTrue("HANDWRITTEN") {
		t.Errorf("options %v", last.Artifact.Options())
	}
}

func TestDefinesFromContext(t *testing.T) {
	ctx := core.NewRenderContext()
	ctx.Defines = map[string]string{"FOO": "bar", "$n": "1"}
	blocks := core.BuildBlocks("@startuml\nA : FOO $n\n@enduml\n", "string", nil)
	res, err := Preprocess(ctx, memAccess(security.Legacy, nil), blocks[0].Lines, nil)
	wantLines(t, res, err, "@startuml", "A : bar 1", "@enduml")
}

// TestConcurrentPreprocess runs renders in parallel: there is no shared
// mutable state (run with -race).
func TestConcurrentPreprocess(t *testing.T) {
	access := memAccess(security.Legacy, map[string]string{"a.iuml": "!$v = \"A\"\n"})
	src := "@startuml\n!include a.iuml\n!function $f($x)\n!return $x + $v\n!endfunction\n!$i = 0\n!while $i < 20\nA : $f($i)\n!$i = $i + 1\n!endwhile\n@enduml\n"
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			res, err := preprocessBlock(t, src, access, "/")
			if err != nil || len(res.Lines) != 22 || res.Lines[20].S != "A : 19A" {
				t.Errorf("got %v %v", res, err)
			}
		})
	}
	wg.Wait()
}
