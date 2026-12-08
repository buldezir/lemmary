package localai

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"os"
	"path"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
)

func sum(b []byte) string {
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}

func tgz(t *testing.T, entries ...tar.Header) []byte {
	t.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	for _, h := range entries {
		body := []byte(h.Name)
		if h.Typeflag == tar.TypeReg {
			h.Size = int64(len(body))
		}
		if err := tw.WriteHeader(&h); err != nil {
			t.Fatal(err)
		}
		if h.Typeflag == tar.TypeReg {
			_, _ = tw.Write(body)
		}
	}
	_ = tw.Close()
	_ = gz.Close()
	return buf.Bytes()
}

// serveAssets swaps the manifest for one asset built from files, served by a
// test server the manager reaches through LOCAL_AI_MIRROR_URL.
func serveAssets(t *testing.T, files map[string][]byte, asset Asset) (*Manager, *atomic.Int32) {
	t.Helper()
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		body, ok := files[path.Base(r.URL.Path)]
		if !ok || !strings.HasPrefix(r.URL.Path, "/example.org/") {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write(body)
	}))
	t.Cleanup(srv.Close)
	prevAssets, prevModels := Assets, Models
	Assets, Models = []Asset{asset}, []Model{{Job: JobOCR, ID: "fake", Assets: []string{asset.ID}}}
	t.Cleanup(func() { Assets, Models = prevAssets, prevModels })
	return New(t.TempDir(), srv.URL, 1), &hits
}

func install(t *testing.T, m *Manager) error {
	t.Helper()
	done := make(chan error, 1)
	m.Install(Models[0], func(err error) { done <- err })
	return <-done
}

func TestInstallUnpacksAndVerifies(t *testing.T) {
	archive := tgz(t,
		tar.Header{Name: "pkg-1/", Typeflag: tar.TypeDir, Mode: 0o755},
		tar.Header{Name: "pkg-1/tool", Typeflag: tar.TypeReg, Mode: 0o755},
		tar.Header{Name: "pkg-1/libx.so.1", Typeflag: tar.TypeReg, Mode: 0o644},
		tar.Header{Name: "pkg-1/libx.so", Typeflag: tar.TypeSymlink, Linkname: "libx.so.1"},
		tar.Header{Name: "pkg-1/other-tool", Typeflag: tar.TypeReg, Mode: 0o755},
	)
	weights := []byte("weights")
	m, _ := serveAssets(t, map[string][]byte{"pkg.tar.gz": archive, "w.bin": weights}, Asset{
		ID: "a", Dir: "bin/a", Files: []File{
			{URL: "https://example.org/r/pkg.tar.gz", Size: int64(len(archive)), SHA256: sum(archive), Strip: "pkg-1/", Keep: []string{"tool", "libx"}},
			{URL: "https://example.org/r/w.bin", Size: int64(len(weights)), SHA256: sum(weights), Path: "models/w.bin"},
		},
	})

	if m.Ready(JobOCR, "fake") {
		t.Fatal("ready before install")
	}
	if err := install(t, m); err != nil {
		t.Fatal(err)
	}
	if !m.Ready(JobOCR, "fake") {
		t.Fatal("not ready after install")
	}
	for _, p := range []string{"bin/a/tool", "bin/a/libx.so.1", "bin/a/libx.so", "bin/a/models/w.bin"} {
		if _, err := os.Stat(m.path(p)); err != nil {
			t.Errorf("%s: %v", p, err)
		}
	}
	if _, err := os.Stat(m.path("bin/a/other-tool")); !os.IsNotExist(err) {
		t.Error("other-tool was unpacked although Keep leaves it out")
	}
	if fi, err := os.Stat(m.path("bin/a/tool")); err != nil || fi.Mode()&0o100 == 0 {
		t.Errorf("tool is not executable: %v", err)
	}
	left, _ := os.ReadDir(m.path("downloads"))
	if len(left) != 0 {
		t.Errorf("downloads/ keeps %d files after install", len(left))
	}
	if st := m.Status()[0]; st.State != StateReady || st.Done != st.Size {
		t.Errorf("status = %+v", st)
	}
}

func TestInstallRefusesAMismatchAndLeavesNothing(t *testing.T) {
	body := []byte("tampered")
	for name, f := range map[string]File{
		"checksum": {URL: "https://example.org/x.bin", Size: int64(len(body)), SHA256: sum([]byte("original")), Path: "x.bin"},
		"size":     {URL: "https://example.org/x.bin", Size: int64(len(body)) - 1, SHA256: sum(body), Path: "x.bin"},
	} {
		t.Run(name, func(t *testing.T) {
			m, _ := serveAssets(t, map[string][]byte{"x.bin": body}, Asset{ID: "x", Dir: "x", Files: []File{f}})
			if err := install(t, m); err == nil {
				t.Fatal("install accepted a bad download")
			}
			if m.Ready(JobOCR, "fake") {
				t.Fatal("ready after a failed install")
			}
			for _, p := range []string{"x", "x.partial", "downloads/x.bin", "downloads/x.bin.partial"} {
				if _, err := os.Stat(m.path(p)); !os.IsNotExist(err) {
					t.Errorf("%s left behind", p)
				}
			}
			if st := m.Status()[0]; st.State != StateError || st.Error == "" {
				t.Errorf("status = %+v, want an error", st)
			}
		})
	}
}

func TestInstallTakesAPreSeededFile(t *testing.T) {
	body := []byte("air-gapped")
	m, hits := serveAssets(t, nil, Asset{ID: "s", Dir: "s", Files: []File{
		{URL: "https://example.org/s.bin", Size: int64(len(body)), SHA256: sum(body), Path: "s.bin"},
	}})
	if err := os.MkdirAll(m.path("downloads"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(m.path("downloads", "s.bin"), body, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := install(t, m); err != nil {
		t.Fatal(err)
	}
	if hits.Load() != 0 {
		t.Fatalf("%d requests for a file already present", hits.Load())
	}
	if got, _ := os.ReadFile(m.path("s", "s.bin")); string(got) != string(body) {
		t.Fatalf("installed %q", got)
	}
}

func TestUntarRefusesEscapes(t *testing.T) {
	for _, h := range []tar.Header{
		{Name: "../evil", Typeflag: tar.TypeReg, Mode: 0o644},
		{Name: "link", Typeflag: tar.TypeSymlink, Linkname: "../../etc/passwd"},
		{Name: "dir/abs", Typeflag: tar.TypeSymlink, Linkname: "/etc"},
	} {
		dir := t.TempDir()
		src := filepath.Join(dir, "a.tgz")
		_ = os.WriteFile(src, tgz(t, h), 0o644)
		if err := untar(src, filepath.Join(dir, "out"), "", nil); err == nil {
			t.Errorf("%s was unpacked", h.Name)
		}
	}
}

func TestSourceURLKeepsTheHost(t *testing.T) {
	m := New("", "http://mirror:8080/", 1)
	got := m.sourceURL("https://huggingface.co/a/b/resolve/x/file.gguf")
	if got != "http://mirror:8080/huggingface.co/a/b/resolve/x/file.gguf" {
		t.Fatal(got)
	}
	if New("", "", 1).sourceURL("https://x/y") != "https://x/y" {
		t.Fatal("no mirror should leave the URL alone")
	}
}

// The manifest is hand-edited on every bump; these are the mistakes it can
// hold that nothing else would catch before an admin's install fails.
func TestManifestIsConsistent(t *testing.T) {
	if sum([]byte(OCRiaLicenceText())) != Licences[1].SHA256 {
		t.Fatal("the embedded OCRia licence text does not match its pinned sha256")
	}
	terms, _ := FindTerms(LicenceOCRia)
	if !strings.Contains(terms.URL, "/v"+ocriaVersion+"/") || !strings.HasPrefix(ocriaBase, "https://huggingface.co/llamaindex/OCRia-nano/resolve/v"+ocriaVersion+"/") {
		t.Fatal("the licence shown is not the one of the ocria-nano version lit installs")
	}
	for _, arch := range []string{"amd64", "arm64"} {
		seen := map[string]bool{}
		var licensed int
		for _, a := range assetsFor(arch) {
			for _, f := range a.Files {
				base := path.Base(f.URL)
				if seen[base] {
					t.Errorf("%s: two downloads named %s would share downloads/%s", arch, base, base)
				}
				seen[base] = true
				if len(f.SHA256) != 64 && (f.SHA256 != "" || base != "lit-"+litVersion+"-linux-arm64.tar.gz") {
					t.Errorf("%s: %s has no sha256", arch, base)
				}
				if f.URL == "" || (f.Path == "" && !strings.HasSuffix(base, "gz")) {
					t.Errorf("%s: %s is neither a plain file nor a tarball", arch, base)
				}
				if base == "LICENSE" && f.SHA256 != terms.SHA256 {
					t.Errorf("%s: the downloaded OCRia LICENSE is pinned to another text", arch)
				}
			}
			if a.Licence != "" {
				licensed++
			}
		}
		if licensed != 2 {
			t.Errorf("%s: %d licensed assets, want Gemma and OCRia", arch, licensed)
		}
	}
	for _, m := range Models {
		for _, id := range m.Assets {
			if _, ok := findAsset(id); !ok {
				t.Errorf("model %s needs unknown asset %s", m.ID, id)
			}
		}
	}
}

// Outside the image /app/local_ai does not exist, and creating it fails for
// anyone but root: the default is then local_ai beside a `go run` checkout's
// pb_data. A relative directory is made absolute, since llama-server and lit
// run in directories of their own.
func TestFromEnvDefaultsOutsideTheImage(t *testing.T) {
	if _, err := os.Stat(DefaultDir); err == nil {
		t.Skip("running inside the image")
	}
	t.Chdir(t.TempDir())
	cwd, _ := os.Getwd()
	t.Setenv(EnvDir, "")
	if got := FromEnv().dir; got != filepath.Join(cwd, "local_ai") {
		t.Fatalf("dir = %q, want local_ai in %s", got, cwd)
	}
	t.Setenv(EnvDir, "data/ai")
	if got := FromEnv().dir; got != filepath.Join(cwd, "data", "ai") {
		t.Fatalf("dir = %q, want it made absolute", got)
	}
}

// A model whose first asset fails still downloads the rest, so a retry has
// only the failed one left to fetch.
func TestInstallCarriesOnPastAFailedAsset(t *testing.T) {
	body := []byte("weights")
	m, _ := serveAssets(t, map[string][]byte{"ok.bin": body}, Asset{ID: "missing", Dir: "missing", Files: []File{
		{URL: "https://example.org/gone.tar.gz", Size: 10, SHA256: sum([]byte("x")), Strip: "x/"},
	}})
	Assets = append(Assets, Asset{ID: "ok", Dir: "ok", Files: []File{
		{URL: "https://example.org/ok.bin", Size: int64(len(body)), SHA256: sum(body), Path: "ok.bin"},
	}})
	Models[0].Assets = []string{"missing", "ok"}

	err := install(t, m)
	if err == nil || !strings.Contains(err.Error(), "gone.tar.gz") {
		t.Fatalf("err = %v, want the failed asset's", err)
	}
	states := map[string]string{}
	for _, s := range m.Status() {
		states[s.ID] = s.State
	}
	if states["missing"] != StateError || states["ok"] != StateReady {
		t.Fatalf("states = %v, want missing failed and ok installed", states)
	}
}

// Until its lit tarball is published, arm64 refuses the OCR models up front
// rather than failing a download that can never verify.
func TestUnpublishedAssetMakesItsModelsUnavailable(t *testing.T) {
	prev := Assets
	Assets = assetsFor("arm64")
	t.Cleanup(func() { Assets = prev })
	for _, mod := range Models {
		if err := mod.Unavailable(); (err != nil) != (mod.Job == JobOCR) {
			t.Errorf("%s: Unavailable() = %v", mod.ID, err)
		}
	}
	tess, _ := FindModel(JobOCR, ModelTesseract)
	done := make(chan error, 1)
	New(t.TempDir(), "", 1).Install(tess, func(err error) { done <- err })
	if err := <-done; err == nil || !strings.Contains(err.Error(), "not available") {
		t.Fatalf("install = %v, want it refused", err)
	}
}

// A failed asset keeps the files it had already verified in downloads/, so a
// retry or an air-gapped seed does not have to fetch them again.
func TestFailedInstallKeepsVerifiedDownloads(t *testing.T) {
	body := []byte("seeded")
	m, _ := serveAssets(t, nil, Asset{ID: "s", Dir: "s", Files: []File{
		{URL: "https://example.org/s.bin", Size: int64(len(body)), SHA256: sum(body), Path: "s.bin"},
		{URL: "https://example.org/gone.bin", Size: 1, SHA256: sum([]byte("x")), Path: "gone.bin"},
	}})
	if err := os.MkdirAll(m.path("downloads"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(m.path("downloads", "s.bin"), body, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := install(t, m); err == nil {
		t.Fatal("install succeeded without gone.bin")
	}
	if got, _ := os.ReadFile(m.path("downloads", "s.bin")); string(got) != string(body) {
		t.Fatal("the seeded file was lost with the failed install")
	}
}
