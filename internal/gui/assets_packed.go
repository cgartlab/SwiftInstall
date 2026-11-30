//go:build packedassets

package gui

import (
	"archive/zip"
	"bytes"
	_ "embed"
	"io"
	"io/fs"
	"path"
	"sort"
	"strings"
	"sync"
	"time"
)

// A release build embeds the UI as one zip instead of the tree (build/assetpack
// writes it before the build): scripts and styles shrink to about a quarter,
// and a Windows or Linux download is the bare binary. A file is unpacked the
// first time it is asked for and then kept — the page asks for a short list of
// files, so the whole set is small.
//
//go:embed assets.zip
var assetsZip []byte

// assetsFS is what both the pages and their handlers read through. Paths are
// rooted at "assets/", as go:embed names them, so the zip's entries carry that
// prefix too.
var assetsFS fs.FS = &packedFS{}

type packedFS struct {
	once  sync.Once
	zr    *zip.Reader
	err   error
	mu    sync.Mutex
	files map[string][]byte
}

func (p *packedFS) reader() (*zip.Reader, error) {
	p.once.Do(func() {
		p.zr, p.err = zip.NewReader(bytes.NewReader(assetsZip), int64(len(assetsZip)))
	})
	return p.zr, p.err
}

// load unpacks one entry, once.
func (p *packedFS) load(name string) ([]byte, error) {
	p.mu.Lock()
	b, ok := p.files[name]
	p.mu.Unlock()
	if ok {
		return b, nil
	}
	zr, err := p.reader()
	if err != nil {
		return nil, err
	}
	f, err := zr.Open(name)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if st.IsDir() {
		return nil, &fs.PathError{Op: "read", Path: name, Err: fs.ErrInvalid}
	}
	if b, err = io.ReadAll(f); err != nil {
		return nil, err
	}
	p.mu.Lock()
	if p.files == nil {
		p.files = map[string][]byte{}
	}
	p.files[name] = b
	p.mu.Unlock()
	return b, nil
}

// listDir names the entries directly under dir, so a zip without explicit
// directory records still serves as a tree: http.FileServer opens "/" and wants
// to read it as a directory.
func (p *packedFS) listDir(dir string) ([]fs.DirEntry, bool) {
	zr, err := p.reader()
	if err != nil {
		return nil, false
	}
	prefix := dir + "/"
	seen := map[string]fs.DirEntry{}
	for _, f := range zr.File {
		if !strings.HasPrefix(f.Name, prefix) {
			continue
		}
		rest := strings.TrimPrefix(f.Name, prefix)
		if rest == "" {
			continue
		}
		if i := strings.IndexByte(rest, '/'); i >= 0 {
			name := rest[:i]
			if _, ok := seen[name]; !ok {
				seen[name] = fs.FileInfoToDirEntry(virtualInfo{name: name, dir: true})
			}
			continue
		}
		seen[rest] = fs.FileInfoToDirEntry(virtualInfo{name: rest, size: int64(f.UncompressedSize64)})
	}
	if len(seen) == 0 {
		return nil, false
	}
	out := make([]fs.DirEntry, 0, len(seen))
	for _, e := range seen {
		out = append(out, e)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name() < out[j].Name() })
	return out, true
}

// Open gives the file as a reader that seeks, so a range request works, and a
// directory as something ReadDir can walk.
func (p *packedFS) Open(name string) (fs.File, error) {
	name = strings.TrimSuffix(name, "/")
	if name == "." || name == "" {
		name = "."
	}
	b, err := p.load(name)
	if err == nil {
		// The name matters: http.FileServer picks the Content-Type from the
		// file's extension, and a browser refuses a stylesheet served as
		// text/plain. Name() is what it reads.
		return &packedFile{Reader: bytes.NewReader(b), size: int64(len(b)), name: path.Base(name)}, nil
	}
	if ents, ok := p.listDir(name); ok {
		return &packedDir{info: virtualInfo{name: path.Base(name), dir: true}, entries: ents}, nil
	}
	return nil, &fs.PathError{Op: "open", Path: name, Err: fs.ErrNotExist}
}

// ReadFile spares the caller a file handle for the common "read a page" path.
func (p *packedFS) ReadFile(name string) ([]byte, error) {
	b, err := p.load(strings.TrimSuffix(name, "/"))
	if err != nil {
		return nil, &fs.PathError{Op: "read", Path: name, Err: fs.ErrNotExist}
	}
	return bytes.Clone(b), nil
}

type packedFile struct {
	*bytes.Reader
	size int64
	name string
}

func (f *packedFile) Stat() (fs.FileInfo, error) {
	return virtualInfo{name: f.name, size: f.size}, nil
}
func (f *packedFile) Close() error { return nil }

type packedDir struct {
	info    fs.FileInfo
	entries []fs.DirEntry
	off     int
}

func (d *packedDir) Stat() (fs.FileInfo, error) { return d.info, nil }
func (d *packedDir) Close() error               { return nil }
func (d *packedDir) Read([]byte) (int, error) {
	return 0, &fs.PathError{Op: "read", Path: d.info.Name(), Err: fs.ErrInvalid}
}
func (d *packedDir) ReadDir(n int) ([]fs.DirEntry, error) {
	if n <= 0 {
		all := d.entries[d.off:]
		d.off = len(d.entries)
		return all, nil
	}
	if d.off >= len(d.entries) {
		return nil, io.EOF
	}
	end := d.off + n
	if end > len(d.entries) {
		end = len(d.entries)
	}
	out := d.entries[d.off:end]
	d.off = end
	return out, nil
}

// virtualInfo is what a packed entry can honestly report: a size, and no
// modification time (as an embedded file has none).
type virtualInfo struct {
	name string
	size int64
	dir  bool
}

func (i virtualInfo) Name() string { return i.name }
func (i virtualInfo) Size() int64  { return i.size }
func (i virtualInfo) Mode() fs.FileMode {
	if i.dir {
		return fs.ModeDir | 0o555
	}
	return 0o444
}
func (i virtualInfo) ModTime() time.Time { return time.Time{} }
func (i virtualInfo) IsDir() bool        { return i.dir }
func (i virtualInfo) Sys() any           { return nil }
