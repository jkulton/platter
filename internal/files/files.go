package files

import (
	"io/fs"
	"net/http"
	"strings"
)

// HideDotfiles wraps fsys so that any path with a component starting with "."
// (such as .git/config or .env) is reported as not found, and such entries are
// left out of directory listings.
func HideDotfiles(fsys http.FileSystem) http.FileSystem {
	return dotfileHidingFS{fsys}
}

type dotfileHidingFS struct {
	http.FileSystem
}

func (d dotfileHidingFS) Open(name string) (http.File, error) {
	if hasDotfile(name) {
		return nil, fs.ErrNotExist
	}

	f, err := d.FileSystem.Open(name)
	if err != nil {
		return nil, err
	}

	return dotfileHidingFile{f}, nil
}

func hasDotfile(name string) bool {
	for _, part := range strings.Split(name, "/") {
		if strings.HasPrefix(part, ".") {
			return true
		}
	}
	return false
}

// dotfileHidingFile embeds the http.File interface rather than a concrete type,
// so it does not expose ReadDir and http.FileServer lists directories through
// the filtered Readdir below.
type dotfileHidingFile struct {
	http.File
}

func (f dotfileHidingFile) Readdir(n int) ([]fs.FileInfo, error) {
	var visible []fs.FileInfo

	for {
		entries, err := f.File.Readdir(n)
		for _, entry := range entries {
			if !strings.HasPrefix(entry.Name(), ".") {
				visible = append(visible, entry)
			}
		}

		// With n > 0, an empty result means end of directory to the caller, so
		// keep reading if every entry in this batch was hidden.
		if n <= 0 || len(visible) > 0 || err != nil {
			return visible, err
		}
	}
}
