// SPDX-License-Identifier: MIT
// Provenance: original

package conformance

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"image/png"
	"io"
	"io/fs"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v3"
)

// Meta is the recorded result of rendering one diagram case (meta.json).
type Meta struct {
	ID     string      `json:"id"`
	Blocks []BlockMeta `json:"blocks"`
	Crash  string      `json:"crash"`
}

// BlockMeta describes one @start/@end block of a diagram case.
type BlockMeta struct {
	Index       int          `json:"index"`
	Name        *string      `json:"name"`
	Type        string       `json:"type"`
	Description string       `json:"description"`
	Pages       int          `json:"pages"`
	Error       *ErrorMeta   `json:"error"`
	Renders     []RenderMeta `json:"renders"`
	// Rejected maps an expected output name to the typed refusal recorded
	// by the Go renderer. A missing file alone never implies a refusal.
	Rejected map[string]string `json:"rejected,omitempty"`
}

// ErrorMeta is the error of a failed block.
type ErrorMeta struct {
	Line     int      `json:"line"`
	Messages []string `json:"messages"`
}

// RenderMeta is one rendered page in one format.
type RenderMeta struct {
	File        *string `json:"file"`
	Width       int     `json:"width"`
	Height      int     `json:"height"`
	Status      int     `json:"status"`
	CrashReport bool    `json:"crashReport"`
}

// CLIRecord is the recorded result of one CLI case (cli.json).
type CLIRecord struct {
	Args   []string     `json:"args"`
	Exit   int          `json:"exit"`
	Stdout string       `json:"stdout"`
	Stderr string       `json:"stderr"`
	Files  []FileRecord `json:"files"`
}

// FileRecord describes a file created by a CLI case or an HTTP body.
type FileRecord struct {
	Path   string `json:"path"`
	Size   int64  `json:"size"`
	SHA256 string `json:"sha256"`
	Stored bool   `json:"stored"`
}

// HTTPRecord is the recorded result of one HTTP case (http.json).
type HTTPRecord struct {
	Server  string            `json:"server"`
	Method  string            `json:"method"`
	Path    string            `json:"path"`
	Encoded string            `json:"encoded,omitempty"`
	Status  int               `json:"status"`
	Headers map[string]string `json:"headers"`
	Body    FileRecord        `json:"body"`
}

// Output refusals the Go generator can identify from typed errors.
const (
	UnsupportedFormat = "unsupported-format"
	Handwritten       = "handwritten"
)

// KnownDifference permits one comparison kind in one format of one case.
type KnownDifference struct {
	ID     string     `yaml:"id"`
	Format string     `yaml:"format"`
	Kind   string     `yaml:"kind"`
	Error  *ErrorMeta `yaml:"error,omitempty"`
	Reason string     `yaml:"reason"`
	// ResolvedBy names the follow-up change expected to fix the case.
	ResolvedBy string `yaml:"resolvedBy"`
}

func (k KnownDifference) valid() bool {
	if k.Kind == "error" {
		return k.Format == "svg" && k.Error != nil && k.Error.Line > 0 &&
			len(k.Error.Messages) == 1 && strings.TrimSpace(k.Error.Messages[0]) != ""
	}
	if k.Error != nil {
		return false
	}
	switch k.Format {
	case "svg":
		return k.Kind == "size" || k.Kind == "ssim" || k.Kind == "text" || k.Kind == Handwritten
	case "png":
		return k.Kind == "size" || k.Kind == "ssim"
	case "txt", "utxt":
		return k.Kind == "text" || k.Kind == UnsupportedFormat
	case "preproc":
		return k.Kind == "text"
	}
	return false
}

// LoadKnownDifferences reads a known-differences YAML list. A missing file
// means no known differences.
func LoadKnownDifferences(file string) (map[string]KnownDifference, error) {
	data, err := os.ReadFile(file)
	if errors.Is(err, fs.ErrNotExist) {
		return map[string]KnownDifference{}, nil
	}
	if err != nil {
		return nil, err
	}
	var list []KnownDifference
	decoder := yaml.NewDecoder(bytes.NewReader(data))
	decoder.KnownFields(true)
	if err := decoder.Decode(&list); err != nil && !errors.Is(err, io.EOF) {
		return nil, fmt.Errorf("%s: %w", file, err)
	}
	out := make(map[string]KnownDifference, len(list))
	for _, k := range list {
		switch {
		case strings.TrimSpace(k.ID) == "" || strings.TrimSpace(k.Reason) == "":
			return nil, fmt.Errorf("%s: every entry needs an id and a reason", file)
		case !k.valid():
			return nil, fmt.Errorf("%s: %s: invalid comparison %q/%q or error details", file, k.ID, k.Format, k.Kind)
		case out[k.ID].ID != "":
			return nil, fmt.Errorf("%s: duplicate entry %q", file, k.ID)
		}
		out[k.ID] = k
	}
	return out, nil
}

// Result statuses.
const (
	StatusPass      = "pass"
	StatusFail      = "fail"
	StatusKnown     = "known"      // every failure matches the exception
	StatusKnownPass = "known-pass" // the excepted comparison ran and passed
	// StatusUnsupported is a case of a diagram type this implementation
	// does not provide yet, reported with an explicit "not supported yet"
	// error instead of a wrong output.
	StatusUnsupported = "unsupported"
)

// CaseResult is the outcome of comparing one case with its reference.
type CaseResult struct {
	ID string
	// Group is the diagram type for diagram cases, or "cli" / "http".
	Group    string
	failures []finding
	// checked distinguishes a resolved exception from a skipped comparison.
	checked bool
	// Formats lists the formats the case covers.
	Formats []string
	Known   *KnownDifference
	// Unsupported lists the types of the blocks that the implementation
	// reported as not supported yet.
	Unsupported []string
}

type finding struct {
	format, kind, message string
}

// Passed reports whether the case matches its reference.
func (r *CaseResult) Passed() bool {
	return len(r.failures) == 0
}

// Status returns pass, fail, known, known-pass or unsupported.
func (r *CaseResult) Status() string { return r.status("") }

// An empty format selects the whole case. A failure with no format
// (for example a crash) affects every format.
func (r *CaseResult) status(format string) string {
	known := false
	for _, f := range r.failures {
		if format != "" && f.format != "" && f.format != format {
			continue
		}
		if f.kind == "" || r.Known == nil || f.format != r.Known.Format || f.kind != r.Known.Kind {
			return StatusFail
		}
		known = true
	}
	switch {
	case known:
		return StatusKnown
	case len(r.Unsupported) > 0:
		return StatusUnsupported
	case r.checked && (format == "" || format == r.Known.Format):
		return StatusKnownPass
	}
	return StatusPass
}

// FormatPassed reports whether one format of the case matches.
func (r *CaseResult) FormatPassed(format string) bool {
	status := r.status(format)
	return status != StatusFail && status != StatusKnown
}

// fail records a failure that no entry can excuse, including I/O errors.
func (r *CaseResult) fail(format, msg string) {
	r.failures = append(r.failures, finding{format: format, message: msg})
}

func (r *CaseResult) check(format, kind, prefix string, err error) {
	if r.Known != nil && r.Known.Format == format && r.Known.Kind == kind {
		r.checked = true
	}
	if err != nil {
		r.failures = append(r.failures, finding{format, kind, prefix + err.Error()})
	}
}

// Runner compares the output of an implementation with the references.
type Runner struct {
	// Reference returns the reference directory of a case id.
	Reference func(id string) string
	// Actual is the root of the implementation's output tree (<Actual>/<id>).
	Actual string
	// PNGReference and PNGActual hold PNG outputs, when PNG is compared.
	PNGReference, PNGActual string
	// Rasterizer is used for SSIM on SVG outputs; nil skips that check.
	Rasterizer Rasterizer
	Known      map[string]KnownDifference
}

func readJSON(file string, v any) error {
	data, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, v)
}

// CompareDiagram compares one diagram case.
func (r *Runner) CompareDiagram(c *Case) (res CaseResult) {
	res = CaseResult{ID: c.ID, Formats: c.Formats, Group: "none"}
	if k, ok := r.Known[c.ID]; ok {
		res.Known = &k
	}
	if r.PNGReference == "" {
		// PNG references are generated only with refgen -png: without them
		// PNG is not compared, and must not count as passing.
		res.Formats = slices.DeleteFunc(slices.Clone(c.Formats), func(f string) bool { return f == "png" })
	}
	refDir, actDir := r.Reference(c.ID), filepath.Join(r.Actual, filepath.FromSlash(c.ID))

	var ref, act Meta
	if err := readJSON(filepath.Join(refDir, "meta.json"), &ref); err != nil {
		res.fail("", "reading reference: "+err.Error())
		return res
	}
	res.Group = groupOf(c, &ref)
	if err := readJSON(filepath.Join(actDir, "meta.json"), &act); err != nil {
		res.fail("", "reading output: "+err.Error())
		return res
	}
	if act.Crash != "" && ref.Crash == "" {
		res.fail("", "implementation crashed: "+act.Crash)
		return res
	}
	if len(ref.Blocks) != len(act.Blocks) {
		res.fail("", fmt.Sprintf("%d block(s), reference has %d", len(act.Blocks), len(ref.Blocks)))
		return res
	}
	for i := range ref.Blocks {
		r.compareBlock(&res, c, refDir, actDir, &ref.Blocks[i], &act.Blocks[i])
	}
	return res
}

func outcome(b *BlockMeta) Outcome {
	if b.Error != nil {
		return Outcome{Failed: true, ErrorLine: b.Error.Line}
	}
	return Outcome{}
}

// reportsUnsupported tells whether the implementation reported the block as
// a diagram type it does not provide yet. Sequence and class (object)
// diagrams are always in scope; an activity diagram may only be the legacy
// syntax. A reference error counts when the case is of another type
// (caseType, from the case header), whose parser upstream ran.
func reportsUnsupported(ref, act *BlockMeta, caseType string) bool {
	message := ""
	if act.Error != nil && len(act.Error.Messages) > 0 {
		message = act.Error.Messages[0]
	}
	if ref.Error != nil {
		switch caseType {
		case "", "uml", "sequence", "class", "object", "activity":
			return false
		}
		return strings.HasSuffix(message, " not supported yet")
	}
	switch ref.Type {
	case "SEQUENCE", "CLASS", "OBJECT":
		return false
	case "ACTIVITY":
		return message == "legacy activity diagrams are not supported yet"
	}
	// OTHER is the implementation's "Diagram not supported by this release".
	return strings.HasSuffix(message, " not supported yet") || (act.Error == nil && act.Type == "OTHER" && ref.Type != "OTHER")
}

func (r *Runner) compareBlock(res *CaseResult, c *Case, refDir, actDir string, ref, act *BlockMeta) {
	prefix := fmt.Sprintf("block %d: ", ref.Index)
	crashed := func(a RenderMeta) bool { return a.CrashReport || a.Status >= 500 }
	if slices.ContainsFunc(act.Renders, crashed) && !slices.ContainsFunc(ref.Renders, crashed) {
		res.fail("", prefix+"unexpected render failure")
		return
	}
	caseType := c.Type
	if caseType == "" && c.Family != "uml" {
		// A Vega case only records its family, such as "packetdiag".
		caseType = c.Family
	}
	if reportsUnsupported(ref, act, caseType) {
		// An exception covers a supported case. Losing support for the
		// entire diagram is a regression.
		if res.Known != nil {
			res.fail("", prefix+"diagram with a known difference is now unsupported")
			return
		}
		res.Unsupported = append(res.Unsupported, res.Group)
		return
	}
	outcomeErr := CompareOutcome(outcome(ref), outcome(act))
	if outcomeErr != nil {
		// A documented diagnostic replaces exactly one expected output.
		// Compare the structured line and messages, never the formatted error.
		k := res.Known
		if ref.Error != nil || act.Error == nil || k == nil || k.Error == nil ||
			act.Error.Line != k.Error.Line || !slices.Equal(act.Error.Messages, k.Error.Messages) ||
			len(c.Formats) != 1 || c.Formats[0] != k.Format || len(ref.Renders) != 1 {
			res.fail("", prefix+outcomeErr.Error())
			return
		}
	}
	if ref.Pages != act.Pages {
		res.fail("", fmt.Sprintf("%s%d page(s), reference has %d", prefix, act.Pages, ref.Pages))
		return
	}
	actual := map[string]RenderMeta{}
	for _, a := range act.Renders {
		if a.File != nil {
			actual[*a.File] = a
		}
	}
	for _, rr := range ref.Renders {
		if rr.CrashReport {
			// Upstream crashed; only a failure of the implementation matches.
			if act.Error == nil && !slices.ContainsFunc(act.Renders, crashed) {
				res.fail("", prefix+"reference is a crash report but the diagram rendered")
			}
			continue
		}
		if rr.File == nil {
			res.fail("", prefix+"missing reference filename")
			continue
		}
		name := *rr.File
		format := formatOf(name)
		if format == "png" {
			// PNG renders live in their own trees; comparePNG checks them.
			continue
		}
		refData, err := os.ReadFile(filepath.Join(refDir, name))
		if err != nil {
			res.fail(format, prefix+name+": reading reference: "+err.Error())
			continue
		}
		ar, ok := actual[name]
		if !ok {
			kind := act.Rejected[name]
			if kind != UnsupportedFormat && kind != Handwritten {
				res.fail(format, prefix+"missing output "+name)
			} else {
				res.check(format, kind, prefix, fmt.Errorf("%s rejected (%s)", name, kind))
			}
			continue
		}
		actData, err := os.ReadFile(filepath.Join(actDir, name))
		if err != nil {
			res.fail(format, prefix+name+": reading output: "+err.Error())
			continue
		}
		if outcomeErr != nil {
			res.check(format, "error", prefix, outcomeErr)
			continue
		}
		r.compareRender(res, format, prefix+name+": ", refData, actData, rr, ar)
	}
	if slices.Contains(c.Formats, "preproc") {
		name := fmt.Sprintf("block%d.preproc", ref.Index)
		refText, err1 := os.ReadFile(filepath.Join(refDir, name))
		actText, err2 := os.ReadFile(filepath.Join(actDir, name))
		switch {
		case err1 != nil:
			res.fail("preproc", prefix+"reading reference: "+err1.Error())
		case err2 != nil:
			res.fail("preproc", prefix+"missing output "+name)
		default:
			res.check("preproc", "text", prefix, CompareText(string(refText), string(actText)))
		}
	}
	if slices.Contains(c.Formats, "png") && r.PNGReference != "" {
		r.comparePNG(res, c.ID, prefix, ref)
	}
}

func (r *Runner) compareRender(res *CaseResult, format, prefix string, refData, actData []byte, ref, act RenderMeta) {
	// A produced output rules out the documented rejection or parse error.
	if k := res.Known; k != nil && k.Format == format {
		switch k.Kind {
		case UnsupportedFormat, Handwritten, "error":
			res.checked = true
		}
	}
	switch format {
	case "txt", "utxt":
		res.check(format, "text", prefix, CompareText(string(refData), string(actData)))
	case "svg":
		refTexts, err1 := SVGTexts(refData)
		actTexts, err2 := SVGTexts(actData)
		if err := errors.Join(err1, err2); err != nil {
			res.fail(format, prefix+err.Error())
			return
		}
		res.check(format, "text", prefix, CompareTexts(refTexts, actTexts))
		if HasSVGSourceMetadata(refData) != HasSVGSourceMetadata(actData) {
			res.fail(format, prefix+"plantuml-src metadata presence differs from the reference")
		}
		refW, refH := svgSizeOr(refData, ref)
		actW, actH := svgSizeOr(actData, act)
		err := CompareSize(refW, refH, actW, actH, SizeTolerance)
		res.check(format, "size", prefix, err)
		if err != nil {
			return
		}
		if r.Rasterizer == nil || refW == 0 || refH == 0 {
			return
		}
		refImg, err1 := r.Rasterizer.Rasterize(refData, refW, refH)
		actImg, err2 := r.Rasterizer.Rasterize(actData, refW, refH)
		if err := errors.Join(err1, err2); err != nil {
			res.fail(format, prefix+err.Error())
			return
		}
		_, err = CompareImages(refImg, actImg, MinSSIM)
		res.check(format, "ssim", prefix, err)
	}
}

func (r *Runner) comparePNG(res *CaseResult, id, prefix string, ref *BlockMeta) {
	for page := range ref.Pages {
		name := fmt.Sprintf("block%d-page%d.png", ref.Index, page)
		refData, err1 := os.ReadFile(filepath.Join(r.PNGReference, filepath.FromSlash(id), name))
		actData, err2 := os.ReadFile(filepath.Join(r.PNGActual, filepath.FromSlash(id), name))
		if err := errors.Join(err1, err2); err != nil {
			res.fail("png", prefix+err.Error())
			continue
		}
		if HasPNGSourceMetadata(refData) != HasPNGSourceMetadata(actData) {
			res.fail("png", prefix+name+": plantuml metadata presence differs from the reference")
		}
		refImg, err1 := png.Decode(bytes.NewReader(refData))
		actImg, err2 := png.Decode(bytes.NewReader(actData))
		if err := errors.Join(err1, err2); err != nil {
			res.fail("png", prefix+name+": "+err.Error())
			continue
		}
		rb, ab := refImg.Bounds(), actImg.Bounds()
		err := CompareSize(rb.Dx(), rb.Dy(), ab.Dx(), ab.Dy(), SizeTolerance)
		res.check("png", "size", prefix+name+": ", err)
		if err != nil {
			continue
		}
		_, err = CompareImages(refImg, actImg, MinSSIM)
		res.check("png", "ssim", prefix+name+": ", err)
	}
}

// svgSizeOr returns the size declared by the SVG document, or the recorded
// size when the document declares none.
func svgSizeOr(svg []byte, meta RenderMeta) (int, int) {
	if w, h, ok := SVGSize(svg); ok {
		return w, h
	}
	return meta.Width, meta.Height
}

// CompareCLI compares one CLI case.
func (r *Runner) CompareCLI(c *CLICase) (res CaseResult) {
	res = CaseResult{ID: c.ID, Group: "cli", Formats: []string{"cli"}}
	refDir, actDir := r.Reference(c.ID), filepath.Join(r.Actual, filepath.FromSlash(c.ID))
	var ref, act CLIRecord
	if err := readJSON(filepath.Join(refDir, "cli.json"), &ref); err != nil {
		res.fail("", "reading reference: "+err.Error())
		return res
	}
	if err := readJSON(filepath.Join(actDir, "cli.json"), &act); err != nil {
		res.fail("", "reading output: "+err.Error())
		return res
	}
	for _, what := range c.Compare {
		switch what {
		case "exit":
			if ref.Exit != act.Exit {
				res.fail("cli", fmt.Sprintf("exit status %d, reference %d", act.Exit, ref.Exit))
			}
		case "stdout":
			if err := CompareText(ref.Stdout, act.Stdout); err != nil {
				res.fail("cli", "stdout: "+err.Error())
			}
		case "stderr":
			if err := CompareText(ref.Stderr, act.Stderr); err != nil {
				res.fail("cli", "stderr: "+err.Error())
			}
		case "files":
			r.compareCLIFiles(&res, refDir, actDir, ref.Files, act.Files)
		}
	}
	return res
}

func (r *Runner) compareCLIFiles(res *CaseResult, refDir, actDir string, ref, act []FileRecord) {
	paths := func(files []FileRecord) []string {
		var out []string
		for _, f := range files {
			out = append(out, f.Path)
		}
		slices.Sort(out)
		return out
	}
	if rp, ap := paths(ref), paths(act); !slices.Equal(rp, ap) {
		res.fail("cli", fmt.Sprintf("created files %q, reference %q", ap, rp))
		return
	}
	for _, f := range ref {
		if !f.Stored {
			continue
		}
		refData, err1 := os.ReadFile(filepath.Join(refDir, "files", filepath.FromSlash(f.Path)))
		actData, err2 := os.ReadFile(filepath.Join(actDir, "files", filepath.FromSlash(f.Path)))
		if err := errors.Join(err1, err2); err != nil {
			res.fail("cli", f.Path+": "+err.Error())
			continue
		}
		if err := compareBody(path.Ext(f.Path), refData, actData); err != nil {
			res.fail("cli", f.Path+": "+err.Error())
		}
	}
}

// compareBody compares stored outputs by kind: SVG by texts, others as text.
func compareBody(ext string, ref, act []byte) error {
	if ext == ".svg" {
		rt, err1 := SVGTexts(ref)
		at, err2 := SVGTexts(act)
		if err := errors.Join(err1, err2); err != nil {
			return err
		}
		return CompareTexts(rt, at)
	}
	return CompareText(string(ref), string(act))
}

// CompareHTTP compares one HTTP case.
func (r *Runner) CompareHTTP(c *HTTPCase) (res CaseResult) {
	res = CaseResult{ID: c.ID, Group: "http", Formats: []string{"http"}}
	refDir, actDir := r.Reference(c.ID), filepath.Join(r.Actual, filepath.FromSlash(c.ID))
	var ref, act HTTPRecord
	if err := readJSON(filepath.Join(refDir, "http.json"), &ref); err != nil {
		res.fail("", "reading reference: "+err.Error())
		return res
	}
	if err := readJSON(filepath.Join(actDir, "http.json"), &act); err != nil {
		res.fail("", "reading output: "+err.Error())
		return res
	}
	for _, what := range c.Compare {
		switch what {
		case "status":
			if ref.Status != act.Status {
				res.fail("http", fmt.Sprintf("status %d, reference %d", act.Status, ref.Status))
			}
		case "headers":
			compareHeaders(&res, ref.Headers, act.Headers)
		case "body":
			if ref.Body.Stored != act.Body.Stored {
				res.fail("http", "body kind differs from the reference")
				continue
			}
			if !ref.Body.Stored {
				continue // binary bodies are compared as images by format cases
			}
			refData, err1 := os.ReadFile(filepath.Join(refDir, ref.Body.Path))
			actData, err2 := os.ReadFile(filepath.Join(actDir, act.Body.Path))
			if err := errors.Join(err1, err2); err != nil {
				res.fail("http", "body: "+err.Error())
				continue
			}
			if err := compareBody(path.Ext(ref.Body.Path), refData, actData); err != nil {
				res.fail("http", "body: "+err.Error())
			}
		}
	}
	return res
}

// sizeHeaders are compared within the size tolerance instead of exactly.
var sizeHeaders = []string{"X-Plantuml-Diagram-Width", "X-Plantuml-Diagram-Height"}

func compareHeaders(res *CaseResult, ref, act map[string]string) {
	for _, k := range slices.Sorted(maps.Keys(ref)) {
		rv, av := ref[k], act[k]
		if slices.Contains(sizeHeaders, k) {
			rn, err1 := strconv.Atoi(rv)
			an, err2 := strconv.Atoi(av)
			if err1 == nil && err2 == nil && float64(abs(rn-an)) <= SizeTolerance*float64(rn) {
				continue
			}
		}
		if rv != av {
			res.fail("http", fmt.Sprintf("header %s %q, reference %q", k, av, rv))
		}
	}
}

func abs(v int) int { return max(v, -v) }

// groupOf is the diagram type used to group a case in the report.
func groupOf(c *Case, ref *Meta) string {
	switch {
	case ref.Crash != "":
		return "crash"
	case len(ref.Blocks) == 0:
		return "none"
	}
	// Errors, and diagrams that are not typed upstream (OTHER, such as dot
	// diagrams), are grouped by the type of the case.
	t := strings.ToLower(ref.Blocks[0].Type)
	if (t == "error" || t == "other") && c.Type != "" {
		return c.Type
	}
	return t
}

func formatOf(file string) string {
	switch path.Ext(file) {
	case ".atxt":
		return "txt"
	default:
		return strings.TrimPrefix(path.Ext(file), ".")
	}
}

// Summary counts results of one group or format.
type Summary struct {
	Name                                      string
	Cases, Passed, Known, Failed, Unsupported int
}

func (s Summary) rate(count int) string {
	supported := s.Cases - s.Unsupported
	if supported == 0 {
		return "N/A"
	}
	return fmt.Sprintf("%.1f%%", 100*float64(count)/float64(supported))
}

// Summarize counts results per group and per format, sorted by name.
func Summarize(results []CaseResult) (groups, formats []Summary) {
	g, f := map[string]*Summary{}, map[string]*Summary{}
	add := func(m map[string]*Summary, name, status string) {
		s := m[name]
		if s == nil {
			s = &Summary{Name: name}
			m[name] = s
		}
		s.Cases++
		switch status {
		case StatusUnsupported:
			s.Unsupported++
		case StatusPass, StatusKnownPass:
			s.Passed++
		case StatusKnown:
			s.Known++
		default:
			s.Failed++
		}
	}
	for i := range results {
		r := &results[i]
		add(g, r.Group, r.Status())
		for _, format := range r.Formats {
			add(f, format, r.status(format))
		}
	}
	sorted := func(m map[string]*Summary) []Summary {
		var out []Summary
		for _, s := range m {
			out = append(out, *s)
		}
		slices.SortFunc(out, func(a, b Summary) int { return strings.Compare(a.Name, b.Name) })
		return out
	}
	return sorted(g), sorted(f)
}

// obsoleteDifferences is only meaningful on the full Go corpus. A skipped
// comparison is not evidence that its exception can be removed.
func obsoleteDifferences(results []CaseResult, known map[string]KnownDifference) []string {
	seen := make(map[string]bool, len(results))
	var obsolete []string
	for i := range results {
		r := &results[i]
		seen[r.ID] = true
		if r.Status() == StatusKnownPass {
			obsolete = append(obsolete, fmt.Sprintf("`%s`: %s/%s now passes", r.ID, r.Known.Format, r.Known.Kind))
		}
	}
	for id := range known {
		if !seen[id] {
			obsolete = append(obsolete, fmt.Sprintf("`%s`: case no longer exists", id))
		}
	}
	slices.Sort(obsolete)
	return obsolete
}

// WriteReport writes the Markdown conformance report.
func WriteReport(w io.Writer, implementation string, results []CaseResult, obsolete []string) error {
	groups, formats := Summarize(results)
	var b strings.Builder
	fmt.Fprintf(&b, "# Conformance report\n\n")
	fmt.Fprintf(&b, "- Implementation under test: %s\n- Reference: PlantUML 1.2026.9 (MIT variant)\n- Cases: %d\n\n", implementation, len(results))
	table := func(title string, rows []Summary) {
		fmt.Fprintf(&b, "## %s\n\n| Name | Cases | Passed | Known differences | Failed | Not supported yet | Parity | Acceptance |\n|---|---|---|---|---|---|---|---|\n", title)
		for _, s := range rows {
			fmt.Fprintf(&b, "| %s | %d | %d | %d | %d | %d | %s | %s |\n", s.Name, s.Cases, s.Passed, s.Known, s.Failed, s.Unsupported,
				s.rate(s.Passed), s.rate(s.Passed+s.Known))
		}
		b.WriteString("\n")
	}
	table("By diagram type", groups)
	table("By format", formats)

	var failed, known, unsupported []*CaseResult
	for i := range results {
		switch results[i].Status() {
		case StatusUnsupported:
			unsupported = append(unsupported, &results[i])
		case StatusFail:
			failed = append(failed, &results[i])
		case StatusKnown:
			known = append(known, &results[i])
		}
	}
	fmt.Fprintf(&b, "## Failures (%d)\n\n", len(failed))
	for _, r := range failed {
		fmt.Fprintf(&b, "- `%s`: %s\n", r.ID, strings.Join(allFailures(r), "; "))
	}
	fmt.Fprintf(&b, "\n## Not supported yet (%d)\n\nCases of diagram types this implementation reports as not supported yet, instead of drawing them:\n\n", len(unsupported))
	for _, r := range unsupported {
		fmt.Fprintf(&b, "- `%s`: %s\n", r.ID, strings.Join(slices.Compact(slices.Sorted(slices.Values(r.Unsupported))), ", "))
	}
	fmt.Fprintf(&b, "\n## Known differences (%d)\n\n", len(known))
	for _, r := range known {
		fmt.Fprintf(&b, "- `%s` (%s/%s): %s", r.ID, r.Known.Format, r.Known.Kind, r.Known.Reason)
		if r.Known.ResolvedBy != "" {
			fmt.Fprintf(&b, " (resolved by %s)", r.Known.ResolvedBy)
		}
		b.WriteString("\n")
	}
	if len(obsolete) > 0 {
		fmt.Fprintf(&b, "\n## Obsolete known differences (%d)\n\nRemove these entries from known-differences.yaml:\n\n", len(obsolete))
		for _, msg := range obsolete {
			fmt.Fprintf(&b, "- %s\n", msg)
		}
	}
	_, err := io.WriteString(w, b.String())
	return err
}

func allFailures(r *CaseResult) []string {
	var out []string
	for _, f := range r.failures {
		msg := f.message
		if f.format != "" {
			msg = f.format + ": " + msg
		}
		out = append(out, msg)
	}
	return out
}
