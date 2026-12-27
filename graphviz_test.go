// SPDX-License-Identifier: MIT
// Provenance: original

package gopuml

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"image/png"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"
	"time"
	"weak"

	"github.com/ekalinin/gogv"
)

const classSource = "@startuml\nclass A\nclass B\nA --> B\n@enduml\n"

// gogvDotEnv makes the test binary act as a dot executable that lays the
// DOT of its stdin out with gogv, for fake dot scripts that need a real
// layout without Graphviz.
const gogvDotEnv = "GOPUML_TEST_GOGV_DOT"

func TestMain(m *testing.M) {
	// The nested layout test observes the start and termination of its
	// dot process through the lifetime of this connection.
	if url := os.Getenv("GOPUML_TEST_WAIT_DOT"); url != "" {
		if resp, err := http.Get(url); err == nil {
			resp.Body.Close()
		}
		os.Exit(1)
	}
	if os.Getenv(gogvDotEnv) != "" {
		src, err := io.ReadAll(os.Stdin)
		if err == nil {
			var out []byte
			if out, _, err = gogv.Render(context.Background(), string(src), "svg"); err == nil {
				_, err = os.Stdout.Write(out)
			}
		}
		if err != nil {
			fmt.Fprintln(os.Stderr, "Error:", err)
			os.Exit(1)
		}
		os.Exit(0)
	}
	os.Exit(m.Run())
}

func TestRenderMissingGraphviz(t *testing.T) {
	// Spec library-api "Missing Graphviz": the error matches
	// ErrGraphvizNotFound, and the error image comes with it.
	res, err := Render(context.Background(), classSource, &Options{DotPath: "/nonexistent/graphviz/dot"})
	if !errors.Is(err, ErrGraphvizNotFound) {
		t.Fatalf("error %v, want ErrGraphvizNotFound", err)
	}
	if res == nil || !strings.Contains(string(res.Data), "Cannot find Graphviz") || res.Width == 0 {
		t.Errorf("no error image: %+v", res)
	}
	res, err = Render(t.Context(), classSource, &Options{Format: TXT, DotPath: "/nonexistent/graphviz/dot"})
	if res != nil || !errors.Is(err, ErrGraphvizNotFound) {
		t.Errorf("TXT with missing dot: got (%+v, %v), want nil, ErrGraphvizNotFound", res, err)
	}

	t.Setenv("GRAPHVIZ_DOT", "")
	for _, tc := range []struct {
		edge string
		path string
		want error
	}{
		{"a -> b", "/nonexistent/graphviz/dot", ErrGraphvizNotFound},
		{"a -> b", "", nil},
		{"a ->", "", ErrGraphvizFailed},
	} {
		src := "@startdot\ndigraph G {\n" + tc.edge + "\n}\n@enddot\n"
		res, err := Render(t.Context(), src, &Options{Format: PNG, DotPath: tc.path})
		if !errors.Is(err, tc.want) {
			t.Errorf("%s, dot %q: error %v, want %v", tc.edge, tc.path, err, tc.want)
		}
		if res == nil || res.Width == 0 || res.Height == 0 {
			t.Fatalf("%s, dot %q: missing image or dimensions", tc.edge, tc.path)
		}
		img, err := png.Decode(bytes.NewReader(res.Data))
		if err != nil || img.Bounds().Dx() != res.Width || img.Bounds().Dy() != res.Height {
			t.Errorf("dot %q: want a %dx%d PNG, decode error %v", tc.path, res.Width, res.Height, err)
		}
	}
}

func TestSequenceDiagramRendersWithoutDot(t *testing.T) {
	// Spec graph-layout "Sequence diagram without Graphviz".
	res, err := Render(context.Background(), seqSource, &Options{DotPath: "/nonexistent/graphviz/dot"})
	if err != nil || res == nil || !strings.Contains(string(res.Data), "<svg") {
		t.Fatalf("error %v, result %v", err, res)
	}
}

// fakeDot writes an executable shell script named dot, which answers -V like
// Graphviz 14.0.1 and runs body for a layout.
func fakeDot(t *testing.T, body string) string {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("the fake dot is a shell script")
	}
	path := filepath.Join(t.TempDir(), "dot")
	script := "#!/bin/sh\nif [ \"$1\" = \"-V\" ]; then echo 'dot - graphviz version 14.0.1 (20251006.0113)' >&2; exit 0; fi\n" +
		body + "\n"
	if err := os.WriteFile(path, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestNamedDotLaysOutGraph(t *testing.T) {
	// Spec graph-layout "Layout with the named dot": the dot that
	// GRAPHVIZ_DOT names lays the graph out, so its failure is reported.
	marker := filepath.Join(t.TempDir(), "ran")
	t.Setenv("GRAPHVIZ_DOT", fakeDot(t, "cat > /dev/null\ntouch "+marker+"\nexit 1"))
	_, err := Render(context.Background(), classSource, &Options{})
	if !errors.Is(err, ErrGraphvizFailed) {
		t.Errorf("error %v, want ErrGraphvizFailed from the named dot", err)
	}
	if _, err := os.Stat(marker); err != nil {
		t.Errorf("the named dot did not run: %v", err)
	}
}

func TestRenderCancelledContext(t *testing.T) {
	// A plain include is fetched once to look for a diagram and again
	// to read the file. Both requests must honor the render context.
	for _, stopAt := range []int32{1, 2} {
		t.Run(fmt.Sprintf("URL include request %d", stopAt), func(t *testing.T) {
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			var calls atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if n := calls.Add(1); n < stopAt {
					fmt.Fprintln(w, "Bob -> Carol")
					return
				} else if n > stopAt {
					t.Error("retried the include after cancellation")
					return
				}
				cancel()
				select {
				case <-r.Context().Done():
				case <-time.After(3 * time.Second):
					t.Error("the include request outlived the render context")
				}
			}))
			defer server.Close()
			src := "@startuml\n!include " + server.URL + "/style.iuml\nAlice -> Bob\n@enduml\n"
			res, err := Render(ctx, src, &Options{SecurityProfile: "INSECURE"})
			if !errors.Is(err, context.Canceled) || res != nil || calls.Load() != stopAt {
				t.Fatalf("include: error %v, result %v, requests %d", err, res != nil, calls.Load())
			}
		})
	}

	// Spec library-api "Cancelled context": dot is stopped and the render
	// returns the context error.
	marker := filepath.Join(t.TempDir(), "started")
	dotPath := fakeDot(t, "cat > /dev/null\ntouch "+marker+"\nexec sleep 30")
	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		for range 1000 {
			if _, err := os.Stat(marker); err == nil {
				break
			}
			time.Sleep(10 * time.Millisecond)
		}
		cancel()
	}()
	start := time.Now()
	res, err := Render(ctx, classSource, &Options{DotPath: dotPath})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("error %v, want context.Canceled", err)
	}
	if res != nil {
		t.Errorf("a result came with the cancellation: %+v", res)
	}
	if elapsed := time.Since(start); elapsed > 20*time.Second {
		t.Errorf("dot was not stopped: the render took %s", elapsed)
	}

	// Without a named dot, the layout of the built-in engine is stopped
	// too. Laying these 150 classes out takes seconds.
	t.Setenv("GRAPHVIZ_DOT", "")
	const n = 150
	var src strings.Builder
	src.WriteString("@startuml\n")
	for i := range n {
		fmt.Fprintf(&src, "class C%d\n", i)
	}
	for i := range n - 1 {
		fmt.Fprintf(&src, "C%d --> C%d\n", i, i+1)
	}
	for i := range n {
		fmt.Fprintf(&src, "C%d --> C%d\n", i, (i*7+3)%n)
	}
	src.WriteString("@enduml\n")
	ctx, cancel = context.WithCancel(context.Background())
	time.AfterFunc(500*time.Millisecond, cancel)
	start = time.Now()
	res, err = Render(ctx, src.String(), &Options{})
	if !errors.Is(err, context.Canceled) || res != nil {
		t.Fatalf("built-in engine: error %v, result %v; want context.Canceled", err, res)
	}
	if elapsed := time.Since(start); elapsed > 1500*time.Millisecond {
		t.Errorf("the built-in layout was not stopped: the render took %s", elapsed)
	}
}

func TestEmbeddedRenderContext(t *testing.T) {
	const src = "@startuml\nAlice -> Bob\nnote right\n{{\nclass Nested\nNested --> Other\n}}\nend note\n@enduml\n"
	inspect := func(t *testing.T, source string) *Block {
		t.Helper()
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		blocks, err := Inspect(ctx, source, nil)
		if err != nil || len(blocks) != 1 {
			t.Fatalf("inspect: %d blocks, error %v", len(blocks), err)
		}
		return blocks[0]
	}
	t.Setenv("GRAPHVIZ_DOT", "")
	var buf bytes.Buffer
	if _, err := inspect(t, src).Render(t.Context(), &buf, 0, nil); err != nil {
		t.Fatal(err)
	}
	_, data, _ := strings.Cut(buf.String(), "data:image/svg+xml;base64,")
	encoded, _, _ := strings.Cut(data, `"`)
	svg, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil || !bytes.Contains(svg, []byte(">Nested</text>")) {
		t.Fatalf("missing nested class after Inspect ended: %v, %.200s", err, svg)
	}

	cancelLayout := func(t *testing.T, block *Block, format Format) {
		t.Helper()
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			cancel()
			select {
			case <-r.Context().Done():
			case <-time.After(3 * time.Second):
				t.Error("nested dot process still running after cancellation")
			}
		}))
		defer server.Close()
		path := fakeDot(t, "cat >/dev/null\nGOPUML_TEST_WAIT_DOT="+server.URL+" exec '"+os.Args[0]+"'")
		t.Setenv("GRAPHVIZ_DOT", path)
		var out bytes.Buffer
		res, err := block.Render(ctx, &out, 0, &Options{Format: format})
		if !errors.Is(err, context.Canceled) || res != nil || out.Len() != 0 {
			t.Fatalf("cancelled nested layout: error %v, result %v, wrote %d bytes", err, res, out.Len())
		}
	}
	for _, format := range []Format{SVG, PNG, TXT, UTXT} {
		t.Run(format.String(), func(t *testing.T) {
			cancelLayout(t, inspect(t, src), format)
		})
	}

	t.Run("swimlanes", func(t *testing.T) {
		const activity = "@startuml\n|A|\nstart\n:{{\nclass Nested\nNested --> Other\n}};\n|B|\n:Done;\nstop\n@enduml\n"
		block := inspect(t, activity)
		cancelLayout(t, block, SVG)
		// Use the same built-in layout for the retry and the fresh render.
		t.Setenv("GRAPHVIZ_DOT", "")
		var retry bytes.Buffer
		got, err := block.Render(t.Context(), &retry, 0, nil)
		if err != nil {
			t.Fatal(err)
		}
		want, err := Render(t.Context(), activity, nil)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(retry.Bytes(), want.Data) {
			t.Errorf("swimlanes after cancellation: %dx%d, fresh render %dx%d", got.Width, got.Height, want.Width, want.Height)
		}
	})
}

func TestCompositeStateReleasesRenderContext(t *testing.T) {
	t.Setenv("GRAPHVIZ_DOT", "")
	const src = "@startuml\nstate Active {\n[*] --> Running\nRunning --> [*]\n}\n[*] --> Active\nActive --> [*]\n@enduml\n"
	type key struct{}
	for _, format := range []Format{SVG, PNG} {
		t.Run(format.String(), func(t *testing.T) {
			blocks, err := Inspect(t.Context(), src, nil)
			if err != nil || len(blocks) != 1 {
				t.Fatalf("inspect: %d blocks, error %v", len(blocks), err)
			}
			value := new([4096]byte)
			ref := weak.Make(value)
			ctx := context.WithValue(t.Context(), key{}, value)
			if _, err := blocks[0].Render(ctx, io.Discard, 0, &Options{Format: format}); err != nil {
				t.Fatal(err)
			}
			runtime.GC()
			runtime.GC()
			if ref.Value() != nil {
				t.Error("cached state layout retained the render context")
			}
			runtime.KeepAlive(blocks)
		})
	}
}

func TestDotFailureOnFirstClassDiagramKeepsSecond(t *testing.T) {
	// Spec graph-layout "dot crashes on one diagram": the first diagram
	// reports dot's error, the second still renders.
	// The first diagram has three classes, so its graph has the node sh0008.
	// The second is laid out by the test binary acting as a dot with gogv.
	dotPath := fakeDot(t, "input=$(cat)\ncase \"$input\" in *sh0008*) echo 'Error: fake dot crash' >&2; exit 1;; esac\n"+
		"printf '%s' \"$input\" | "+gogvDotEnv+"=1 exec '"+os.Args[0]+"' \"$@\"")
	src := "@startuml\nclass A\nclass B\nclass C\nA --> B\n@enduml\n\n" + classSource
	res, err := Render(context.Background(), src, &Options{DotPath: dotPath})
	if !errors.Is(err, ErrGraphvizFailed) || !strings.Contains(err.Error(), "fake dot crash") {
		t.Fatalf("first diagram: error %v, want ErrGraphvizFailed with dot's message", err)
	}
	if res == nil || !strings.Contains(string(res.Data), "fake dot crash") {
		t.Errorf("first diagram: the image does not show dot's message")
	}
	res, err = Render(context.Background(), src, &Options{DotPath: dotPath, Diagram: 1})
	if err != nil || res == nil || !strings.Contains(string(res.Data), ">A</text>") {
		t.Fatalf("second diagram: error %v", err)
	}
}

func TestRenderGraphvizTimeout(t *testing.T) {
	// Spec graph-layout "Timeout exceeded", through the library option.
	dotPath := fakeDot(t, "cat > /dev/null\nexec sleep 30")
	start := time.Now()
	res, err := Render(context.Background(), classSource, &Options{DotPath: dotPath, DotTimeout: 500 * time.Millisecond})
	if !errors.Is(err, ErrGraphvizTimeout) {
		t.Fatalf("error %v, want ErrGraphvizTimeout", err)
	}
	if res == nil || len(res.Data) == 0 {
		t.Error("no error image")
	}
	if elapsed := time.Since(start); elapsed > 20*time.Second {
		t.Errorf("dot was not stopped: the render took %s", elapsed)
	}

	const graph = "@startdot\ndigraph G {\na -> b\n}\n@enddot\n"
	res, err = Render(t.Context(), graph, &Options{Format: PNG, DotPath: dotPath, DotTimeout: 500 * time.Millisecond})
	if !errors.Is(err, ErrGraphvizTimeout) || res == nil || res.Width != 181 || res.Height != 26 || len(res.Data) == 0 {
		t.Errorf("expected a direct DOT timeout with its crash image, got %v, error %v", res != nil, err)
	}
}
