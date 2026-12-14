// Package localai is the built-in Lemmary Engine provider: OCR through LiteParse's
// `lit` and embeddings through llama.cpp's `llama-server`, CPU only. Nothing of
// it ships in the image. The binaries, weights and language data are downloaded
// on demand into LOCAL_AI_DIR, checked against the sha256 pinned in
// manifest.go, once an admin has picked the provider and accepted the licences
// that apply.
package localai

import (
	"archive/tar"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	EnvDir     = "LOCAL_AI_DIR"
	EnvMirror  = "LOCAL_AI_MIRROR_URL"
	EnvThreads = "LOCAL_AI_THREADS"
	EnvIdle    = "LOCAL_AI_IDLE_MINUTES"

	// DefaultDir sits outside pb_data, so the vault, backups and imports never
	// see it. The Dockerfile creates it empty; outside the image, where it does
	// not exist, the default is local_ai in the working directory instead.
	DefaultDir = "/app/local_ai"

	StateAbsent      = "absent"
	StateDownloading = "downloading"
	StateReady       = "ready"
	StateError       = "error"

	markerFile = ".lemmary-asset"
)

// Manager owns LOCAL_AI_DIR: what is installed there and what is downloading.
type Manager struct {
	dir     string
	mirror  string
	threads int
	// idle stops llama-server once it has gone this long unasked; zero keeps
	// it running.
	idle   time.Duration
	client *http.Client

	mu       sync.Mutex
	progress map[string]*progress
	locks    map[string]*sync.Mutex
	// installing counts the Install calls under way per model.
	// Bumped by every Install of a job, so a finished one can tell whether a
	// later request for the same job came after it.
	requested map[Job]int

	llama *supervisor
}

type progress struct {
	running bool
	done    int64
	err     string
}

// AssetStatus is one asset as the setup wizard shows it.
type AssetStatus struct {
	ID      string  `json:"id"`
	Licence Licence `json:"licence,omitempty"`
	Size    int64   `json:"size"`
	State   string  `json:"state"`
	Done    int64   `json:"done"`
	Error   string  `json:"error,omitempty"`
}

func New(dir, mirror string, threads int) *Manager {
	// Absolute, because the processes started from it run in a directory of
	// their own.
	if abs, err := filepath.Abs(strings.TrimSpace(dir)); err == nil && dir != "" {
		dir = abs
	}
	if threads <= 0 {
		threads = min(4, runtime.NumCPU())
	}
	return &Manager{
		dir:    strings.TrimSpace(dir),
		mirror: strings.TrimRight(strings.TrimSpace(mirror), "/"),
		// ponytail: one deadline for the largest file (334 MB); a stalled
		// transfer holds its asset until then. Add a read-idle timeout if that
		// bites.
		client:    &http.Client{Timeout: time.Hour},
		threads:   threads,
		progress:  map[string]*progress{},
		locks:     map[string]*sync.Mutex{},
		requested: map[Job]int{},
	}
}

// FromEnv reads LOCAL_AI_DIR, LOCAL_AI_MIRROR_URL, LOCAL_AI_THREADS and
// LOCAL_AI_IDLE_MINUTES once.
func FromEnv() *Manager {
	dir := strings.TrimSpace(os.Getenv(EnvDir))
	if dir == "" {
		dir = "local_ai"
		if fi, err := os.Stat(DefaultDir); err == nil && fi.IsDir() {
			dir = DefaultDir
		}
	}
	threads, _ := strconv.Atoi(strings.TrimSpace(os.Getenv(EnvThreads)))
	m := New(dir, os.Getenv(EnvMirror), threads)
	if minutes, err := strconv.Atoi(strings.TrimSpace(os.Getenv(EnvIdle))); err == nil && minutes > 0 {
		m.idle = time.Duration(minutes) * time.Minute
	}
	return m
}

func (m *Manager) path(elem ...string) string {
	return filepath.Join(append([]string{m.dir}, elem...)...)
}

func (a Asset) size() int64 {
	var n int64
	for _, f := range a.Files {
		n += f.Size
	}
	return n
}

// fingerprint changes with any pinned file, so a version bump reinstalls.
func (a Asset) fingerprint() string {
	h := sha256.New()
	for _, f := range a.Files {
		fmt.Fprintln(h, f.SHA256, f.Path, f.Strip, f.Into, strings.Join(f.Keep, ","))
	}
	return hex.EncodeToString(h.Sum(nil))
}

func (m *Manager) assetReady(a Asset) bool {
	if m.dir == "" {
		return false
	}
	got, err := os.ReadFile(m.path(a.Dir, markerFile))
	return err == nil && strings.TrimSpace(string(got)) == a.fingerprint()
}

// Ready reports whether every asset a model runs on is installed.
func (m *Manager) Ready(job Job, model string) bool {
	mod, ok := FindModel(job, model)
	if !ok {
		return false
	}
	for _, id := range mod.Assets {
		a, ok := findAsset(id)
		if !ok || !m.assetReady(a) {
			return false
		}
	}
	return true
}

func (m *Manager) Status() []AssetStatus {
	out := make([]AssetStatus, 0, len(Assets))
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, a := range Assets {
		s := AssetStatus{ID: a.ID, Licence: a.Licence, Size: a.size(), State: StateAbsent}
		p := m.progress[a.ID]
		switch {
		case p != nil && p.running:
			s.State, s.Done = StateDownloading, p.done
		case m.assetReady(a):
			s.State, s.Done = StateReady, s.Size
		case p != nil && p.err != "":
			s.State, s.Error = StateError, p.err
		}
		out = append(out, s)
	}
	return out
}

// Install downloads every asset of the model that is not ready yet, in the
// background, and then calls done with the first failure or nil, and whether
// this is still the latest Install of the model's job. One failed asset does
// not stop the others, so a retry fetches only what failed. An asset already
// downloading is waited for rather than fetched twice.
func (m *Manager) Install(model Model, done func(err error, latest bool)) {
	m.mu.Lock()
	m.requested[model.Job]++
	gen := m.requested[model.Job]
	m.mu.Unlock()
	go func() {
		var first error
		for _, id := range model.Assets {
			if err := m.ensure(id); err != nil && first == nil {
				first = err
			}
		}
		m.mu.Lock()
		latest := m.requested[model.Job] == gen
		m.mu.Unlock()
		if done != nil {
			done(first, latest)
		}
	}()
}

func (m *Manager) lockFor(id string) *sync.Mutex {
	m.mu.Lock()
	defer m.mu.Unlock()
	l, ok := m.locks[id]
	if !ok {
		l = &sync.Mutex{}
		m.locks[id] = l
	}
	return l
}

func (m *Manager) ensure(id string) error {
	a, ok := findAsset(id)
	if !ok {
		return fmt.Errorf("unknown asset %q", id)
	}
	if m.dir == "" {
		return errors.New("LOCAL_AI_DIR is not set")
	}
	lock := m.lockFor(id)
	lock.Lock()
	defer lock.Unlock()
	if _, err := os.Stat(m.path(a.Dir)); errors.Is(err, fs.ErrNotExist) {
		_ = os.Rename(m.path(a.Dir)+".old", m.path(a.Dir))
	}
	if m.assetReady(a) {
		return nil
	}
	m.mu.Lock()
	m.progress[id] = &progress{running: true}
	m.mu.Unlock()

	err := m.install(a)

	m.mu.Lock()
	p := m.progress[id]
	p.running, p.done = false, 0
	if err != nil {
		p.err = err.Error()
	}
	m.mu.Unlock()
	return err
}

func (m *Manager) addDone(id string, n int64) {
	m.mu.Lock()
	if p := m.progress[id]; p != nil {
		p.done += n
	}
	m.mu.Unlock()
}

// install builds the asset in a sibling directory and renames it into place, so
// a failure halfway leaves the previous install, or nothing, but never a mix.
func (m *Manager) install(a Asset) (err error) {
	final := m.path(a.Dir)
	staging := final + ".partial"
	if err := os.RemoveAll(staging); err != nil {
		return err
	}
	if err := os.MkdirAll(staging, 0o755); err != nil {
		return err
	}
	defer os.RemoveAll(staging)
	// Verified downloads leave downloads/ only once the asset is in place: a
	// failure moves the plain files back, so a retry, or an air-gapped seed,
	// does not need them again.
	var moved [][2]string
	var archives []string
	defer func() {
		if err != nil {
			for _, mv := range moved {
				_ = os.Rename(mv[1], mv[0])
			}
		}
	}()
	for _, f := range a.Files {
		src, ferr := m.fetch(a.ID, f)
		if ferr != nil {
			return ferr
		}
		if perr := place(src, staging, f); perr != nil {
			return perr
		}
		if f.Path != "" {
			moved = append(moved, [2]string{src, filepath.Join(staging, f.Path)})
		} else {
			archives = append(archives, src)
		}
	}
	if err := os.WriteFile(filepath.Join(staging, markerFile), []byte(a.fingerprint()+"\n"), 0o644); err != nil {
		return err
	}
	// The previous install is set aside, not deleted, until the new one is in
	// place; after a crash between the two renames, ensure puts it back.
	old := final + ".old"
	if err := os.RemoveAll(old); err != nil {
		return err
	}
	if err := os.Rename(final, old); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	if err := os.Rename(staging, final); err != nil {
		_ = os.Rename(old, final)
		return err
	}
	_ = os.RemoveAll(old)
	for _, src := range archives {
		_ = os.Remove(src)
	}
	return nil
}

// fetch returns a verified copy of f in downloads/. A file already there with
// the right size and sha256 is taken as it is, which is how an air-gapped
// install is pre-seeded.
func (m *Manager) fetch(id string, f File) (string, error) {
	dir := m.path("downloads")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	dst := filepath.Join(dir, path.Base(f.URL))
	if verify(dst, f) == nil {
		m.addDone(id, f.Size)
		return dst, nil
	}
	part := dst + ".partial"
	if err := m.download(id, f, part); err != nil {
		_ = os.Remove(part)
		return "", err
	}
	return dst, os.Rename(part, dst)
}

func (m *Manager) download(id string, f File, dst string) error {
	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, m.sourceURL(f.URL), nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "Lemmary")
	resp, err := m.client.Do(req)
	if err != nil {
		return fmt.Errorf("download %s: %w", path.Base(f.URL), err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("download %s: HTTP %d", path.Base(f.URL), resp.StatusCode)
	}
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	h := sha256.New()
	n, err := io.Copy(io.MultiWriter(out, h, counter(func(k int) { m.addDone(id, int64(k)) })), io.LimitReader(resp.Body, f.Size+1))
	if cerr := out.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return fmt.Errorf("download %s: %w", path.Base(f.URL), err)
	}
	return check(path.Base(f.URL), f, n, hex.EncodeToString(h.Sum(nil)))
}

type counter func(int)

func (c counter) Write(p []byte) (int, error) {
	c(len(p))
	return len(p), nil
}

func check(name string, f File, n int64, sum string) error {
	if n != f.Size {
		return fmt.Errorf("%s: got %d bytes, want %d", name, n, f.Size)
	}
	if sum != f.SHA256 {
		return fmt.Errorf("%s: checksum mismatch", name)
	}
	return nil
}

func verify(p string, f File) error {
	file, err := os.Open(p)
	if err != nil {
		return err
	}
	defer file.Close()
	h := sha256.New()
	n, err := io.Copy(h, file)
	if err != nil {
		return err
	}
	return check(filepath.Base(p), f, n, hex.EncodeToString(h.Sum(nil)))
}

// sourceURL sends every download to the mirror when one is set, keeping the
// original host as the first path segment so two origins cannot collide.
func (m *Manager) sourceURL(raw string) string {
	if m.mirror == "" {
		return raw
	}
	u, err := url.Parse(raw)
	if err != nil {
		return raw
	}
	return m.mirror + "/" + u.Host + u.Path
}

func place(src, staging string, f File) error {
	if f.Path != "" {
		dst := filepath.Join(staging, f.Path)
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			return err
		}
		return os.Rename(src, dst)
	}
	if err := untar(src, filepath.Join(staging, f.Into), f.Strip, f.Keep); err != nil {
		return fmt.Errorf("unpack %s: %w", filepath.Base(src), err)
	}
	return nil
}

func untar(src, dst, strip string, keep []string) error {
	file, err := os.Open(src)
	if err != nil {
		return err
	}
	defer file.Close()
	gz, err := gzip.NewReader(file)
	if err != nil {
		return err
	}
	tr := tar.NewReader(gz)
	for {
		hdr, err := tr.Next()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
		rel, ok := strings.CutPrefix(strings.TrimPrefix(hdr.Name, "./"), strip)
		if !ok || rel == "" || !kept(rel, keep) {
			continue
		}
		if !filepath.IsLocal(rel) {
			return fmt.Errorf("member %q leaves the directory", hdr.Name)
		}
		if err := extract(tr, hdr, rel, dst); err != nil {
			return err
		}
	}
}

func kept(rel string, keep []string) bool {
	if len(keep) == 0 {
		return true
	}
	for _, k := range keep {
		if rest, ok := strings.CutPrefix(rel, k); ok && !strings.Contains(rest, "/") {
			return true
		}
	}
	return false
}

func extract(r io.Reader, hdr *tar.Header, rel, dst string) error {
	target := filepath.Join(dst, rel)
	switch hdr.Typeflag {
	case tar.TypeDir:
		return os.MkdirAll(target, 0o755)
	case tar.TypeSymlink:
		if filepath.IsAbs(hdr.Linkname) || !filepath.IsLocal(filepath.Join(filepath.Dir(rel), hdr.Linkname)) {
			return fmt.Errorf("link %q leaves the directory", hdr.Name)
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		return os.Symlink(hdr.Linkname, target)
	case tar.TypeReg:
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		out, err := os.OpenFile(target, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, os.FileMode(hdr.Mode&0o755)|0o644)
		if err != nil {
			return err
		}
		_, err = io.Copy(out, r)
		if cerr := out.Close(); err == nil {
			err = cerr
		}
		return err
	}
	return nil
}
