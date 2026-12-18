// SPDX-License-Identifier: MIT
// Provenance: plantuml-mit 1.2026.9 net/sourceforge/plantuml/nio/PathSystem.java
// Provenance: plantuml-mit 1.2026.9 net/sourceforge/plantuml/nio/NFolder.java
// Provenance: plantuml-mit 1.2026.9 net/sourceforge/plantuml/nio/NFolderRegular.java
// Provenance: plantuml-mit 1.2026.9 net/sourceforge/plantuml/nio/InputFile.java
// Provenance: plantuml-mit 1.2026.9 net/sourceforge/plantuml/nio/InputFileUrl.java
// Provenance: plantuml-mit 1.2026.9 net/sourceforge/plantuml/nio/NFolderStdlib.java
// Provenance: plantuml-mit 1.2026.9 net/sourceforge/plantuml/nio/InputFileStdlib.java
// Provenance: plantuml-mit 1.2026.9 net/sourceforge/plantuml/FileSystem.java
// Derived from PlantUML, (C) Copyright 2009-2024, Arnaud Roques, MIT License.

package tim

import (
	"context"
	"errors"
	"io/fs"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/ekalinin/gopuml/internal/security"
)

// fileAccess reads files and URLs through the security layer (design D9).
// Files are absolute paths: in the operating system when the Access has no
// FS, else slash paths inside the FS.
type fileAccess struct {
	ctx    context.Context
	access *security.Access
}

func (fa *fileAccess) stat(abs string) (fs.FileInfo, error) {
	if fa.access.FS == nil {
		return os.Stat(abs)
	}
	name := strings.TrimPrefix(path.Clean("/"+filepath.ToSlash(abs)), "/")
	if name == "" {
		// the root of the FS
		name = "."
	}
	return fs.Stat(fa.access.FS, name)
}

// canRead is SFile.canRead: the profile allows the file and it exists
// (directories included, as in Java).
func (fa *fileAccess) canRead(abs string) bool {
	return fa.checkRead(abs) == nil
}

func (fa *fileAccess) checkRead(abs string) error {
	if !fa.access.Config.FileOK(abs) {
		return security.ErrDenied
	}
	_, err := fa.stat(abs)
	return err
}

// isFile reports whether abs exists and is not a directory.
func (fa *fileAccess) isFile(abs string) bool {
	if !fa.access.Config.FileOK(abs) {
		return false
	}
	st, err := fa.stat(abs)
	return err == nil && !st.IsDir()
}

// openFile is SFile.openFile: the content, or nil when the file is not
// allowed or cannot be read.
func (fa *fileAccess) openFile(abs string) []byte {
	data, err := fa.access.ReadFile(abs)
	if err != nil {
		return nil
	}
	return data
}

// canonical is SFile.getCanonicalFile: the cleaned path without symbolic
// links.
func (fa *fileAccess) canonical(abs string) string {
	abs = filepath.Clean(abs)
	if fa.access.FS == nil {
		if real, err := filepath.EvalSymlinks(abs); err == nil {
			return real
		}
	}
	return abs
}

// launchDir is the directory that "::" paths are resolved from.
func (fa *fileAccess) launchDir() string {
	if fa.access.FS == nil {
		if wd, err := os.Getwd(); err == nil {
			return wd
		}
	}
	return "/"
}

// openURL is SURL.openStream: the content, or nil when the profile denies
// the URL or the fetch fails.
func (fa *fileAccess) openURL(u string) []byte {
	data, err := fa.access.ReadURL(fa.ctx, u)
	if err != nil {
		return nil
	}
	return data
}

// createURL is SURL.create: nil unless s is an http or https URL.
func createURL(s string) (string, bool) {
	if !strings.HasPrefix(s, "http://") && !strings.HasPrefix(s, "https://") {
		return "", false
	}
	if _, err := url.Parse(s); err != nil || strings.ContainsAny(s, " \"<>\\^`{|}") {
		return "", false
	}
	return s, true
}

// errNotAllowed is the IOException of a file that cannot be opened.
var errNotAllowed = errors.New("cannot open file")

// inputFile is a file that can be included.
type inputFile interface {
	// newInputStream returns the content; nil without error is Java's null
	// stream (an SFile that cannot be opened).
	newInputStream() ([]byte, error)
	getParentFolder() (nFolder, error)
	String() string
}

// nFolder is a directory that includes are resolved against.
type nFolder interface {
	getInputFile(nameOrPath string) (inputFile, error)
	getSubfolder(nameOrPath string) (nFolder, error)
}

// sFile is a file of the file system (upstream's SFile as an InputFile).
type sFile struct {
	fa   *fileAccess
	path string
}

func (f *sFile) newInputStream() ([]byte, error) {
	data, err := f.fa.access.ReadFile(f.path)
	if errors.Is(err, security.ErrDenied) {
		return nil, security.ErrDenied
	}
	if err != nil {
		return nil, nil
	}
	return data, nil
}

func (f *sFile) getParentFolder() (nFolder, error) {
	return &nFolderRegular{fa: f.fa, dir: filepath.Dir(f.fa.canonical(f.path))}, nil
}

func (f *sFile) String() string { return f.path }

// nFolderRegular is a directory of the file system.
type nFolderRegular struct {
	fa  *fileAccess
	dir string
}

func (d *nFolderRegular) getInputFile(nameOrPath string) (inputFile, error) {
	abs := filepath.IsAbs(nameOrPath)
	p := nameOrPath
	if !abs {
		p = filepath.Join(d.dir, nameOrPath)
	}
	err := d.fa.checkRead(p)
	if err == nil {
		return &sFile{fa: d.fa, path: filepath.Clean(p)}, nil
	}
	// A miss in any permitted directory is not a definitive denial.
	denied := errors.Is(err, security.ErrDenied)
	if !abs {
		for _, dir := range d.fa.access.Config.IncludePaths {
			p := filepath.Join(dir, nameOrPath)
			if err := d.fa.checkRead(p); err == nil {
				return &sFile{fa: d.fa, path: d.fa.canonical(p)}, nil
			} else if !errors.Is(err, security.ErrDenied) {
				denied = false
			}
		}
	}
	if denied {
		return nil, security.ErrDenied
	}
	return nil, nil
}

func (d *nFolderRegular) getSubfolder(nameOrPath string) (nFolder, error) {
	return &nFolderRegular{fa: d.fa, dir: filepath.Join(d.dir, nameOrPath)}, nil
}

func (d *nFolderRegular) String() string { return "NFolderRegular[" + d.dir + "]" }

// inputFileURL is a URL that can be included.
type inputFileURL struct {
	fa  *fileAccess
	url string
}

func (f *inputFileURL) newInputStream() ([]byte, error) {
	data := f.fa.openURL(f.url)
	if data == nil {
		return nil, errors.New("Cannot open URL " + f.url)
	}
	return data, nil
}

func (f *inputFileURL) getParentFolder() (nFolder, error) {
	throwRuntime("UnsupportedOperationException", "")
	return nil, nil
}

func (f *inputFileURL) String() string { return f.url }

// nFolderStdlib is a directory inside a standard library.
type nFolderStdlib struct {
	stdlib           *stdlibLibrary
	pathInsideStdlib string
}

func (d *nFolderStdlib) getInputFile(nameOrPath string) (inputFile, error) {
	return &inputFileStdlib{stdlib: d.stdlib, stdlibPath: path.Join(d.pathInsideStdlib, nameOrPath)}, nil
}

func (d *nFolderStdlib) getSubfolder(nameOrPath string) (nFolder, error) {
	return &nFolderStdlib{stdlib: d.stdlib, pathInsideStdlib: path.Join(d.pathInsideStdlib, nameOrPath)}, nil
}

// inputFileStdlib is a file of a standard library.
type inputFileStdlib struct {
	stdlib     *stdlibLibrary
	stdlibPath string
}

func (f *inputFileStdlib) newInputStream() ([]byte, error) {
	name := strings.ReplaceAll(strings.ToLower(f.stdlibPath), ".puml", "")
	data := f.stdlib.loadPumlResource(name)
	if data == nil {
		throwRuntime("NullPointerException", "")
	}
	return data, nil
}

// getParentFolder returns the folder named like the file itself, as
// upstream does.
func (f *inputFileStdlib) getParentFolder() (nFolder, error) {
	return &nFolderStdlib{stdlib: f.stdlib, pathInsideStdlib: path.Clean(f.stdlibPath)}, nil
}

func (f *inputFileStdlib) String() string { return f.stdlib.name + "!" + f.stdlibPath }

// PathSystem resolves the files named by includes against the current
// directory, which changes while an included file is executed.
type PathSystem struct {
	fa            *fileAccess
	stdlib        *Stdlib
	currentFolder nFolder
	// importedFolders are the archives given to !import, shared by the path
	// systems derived from the same root, so that an import stays effective
	// for the rest of the diagram, whatever the include depth.
	importedFolders *[]*nFolderZip
}

func (p *PathSystem) withCurrentDir(parentFile nFolder) *PathSystem {
	return &PathSystem{fa: p.fa, stdlib: p.stdlib, currentFolder: parentFile, importedFolders: p.importedFolders}
}

// addImportFile adds an archive given to !import, unless one with the same
// name was already added.
func (p *PathSystem) addImportFile(file string) {
	zip := newNFolderZip(p.fa, file)
	for _, already := range *p.importedFolders {
		if already.String() == zip.String() {
			return
		}
	}
	*p.importedFolders = append(*p.importedFolders, zip)
}

// Themes and imports treat a denied candidate like a missing file.
func (p *PathSystem) getInputFile(pth string) (inputFile, error) {
	f, err := p.getIncludeFile(pth)
	if errors.Is(err, security.ErrDenied) {
		return nil, nil
	}
	return f, err
}

// getIncludeFile reports a denial only after trying the imported archives.
func (p *PathSystem) getIncludeFile(pth string) (inputFile, error) {
	if strings.HasPrefix(pth, "http://") || strings.HasPrefix(pth, "https://") {
		u, ok := createURL(pth)
		if !ok {
			return nil, errors.New("Cannot open URL " + pth)
		}
		return &inputFileURL{fa: p.fa, url: u}, nil
	}
	if strings.HasPrefix(pth, "<") && strings.HasSuffix(pth, ">") && len(pth) >= 2 {
		full := strings.ToLower(pth[1 : len(pth)-1])
		slash := strings.IndexByte(full, '/')
		if slash < 0 {
			throwRuntime("StringIndexOutOfBoundsException", "")
		}
		lib := p.stdlib.retrieve(full[:slash])
		return &inputFileStdlib{stdlib: lib, stdlibPath: path.Clean(full[slash+1:])}, nil
	}
	if rel, ok := strings.CutPrefix(pth, "::"); ok {
		// non-standard syntax: resolve from process launch directory
		rel = strings.TrimPrefix(rel, "/")
		target := filepath.Join(p.fa.launchDir(), rel)
		if p.fa.access.Config.FileOK(target) {
			return &sFile{fa: p.fa, path: target}, nil
		}
		return nil, security.ErrDenied
	}
	if rel, ok := strings.CutPrefix(pth, "~/"); ok {
		// Expand to the user's home directory
		if p.fa.access.FS != nil {
			return nil, nil
		}
		home, err := os.UserHomeDir()
		if err != nil {
			return nil, nil
		}
		target := filepath.Join(home, rel)
		if p.fa.access.Config.FileOK(target) {
			return &sFile{fa: p.fa, path: target}, nil
		}
		return nil, security.ErrDenied
	}
	result, err := p.currentFolder.getInputFile(pth)
	if err != nil && !errors.Is(err, security.ErrDenied) {
		return nil, err
	}
	// An nFolderZip never returns nil: check that the entry exists
	z, inArchive := p.currentFolder.(*nFolderZip)
	missingInCurrentArchive := inArchive && !z.contains(pth)
	if result != nil && !missingInCurrentArchive {
		return result, nil
	}
	// Not found from the current directory: look inside the archives given
	// to !import, with the path relative to the root of each archive.
	for _, imported := range *p.importedFolders {
		if imported.contains(pth) {
			return imported.getInputFile(pth)
		}
	}
	if missingInCurrentArchive {
		// Upstream returns the entry, whose reading fails with a message
		// that holds the absolute path of the archive: a missing entry is
		// a missing file here.
		return nil, nil
	}
	return result, err
}

// fileSystemGetFile is FileSystem.getFile, used by !import: the file
// relative to the directory of the source, then to the include path.
func (fa *fileAccess) fileSystemGetFile(currentDir, nameOrPath string) string {
	if filepath.IsAbs(nameOrPath) {
		return fa.canonical(nameOrPath)
	}
	filecurrent := filepath.Join(currentDir, nameOrPath)
	if fa.canRead(filecurrent) {
		return fa.canonical(filecurrent)
	}
	for _, dir := range fa.access.Config.IncludePaths {
		if file := filepath.Join(dir, nameOrPath); fa.canRead(file) {
			return fa.canonical(file)
		}
	}
	return filecurrent
}
