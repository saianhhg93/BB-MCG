// Tests of the H5 picture list and sync against local HTTP servers.
package deploytool

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

var h5Fixture = map[string]string{
	"creature/index.json":            `{"new":[]}`,
	"creature/NPC_1/new/atlas_0.png": "atlas-bytes",
	"res/icon/item/ITEM_1.png":       "icon-bytes",
}

func h5FixtureMap(t *testing.T) *H5Map {
	t.Helper()
	var files [][]any
	for path, body := range h5Fixture {
		sum := md5.Sum([]byte(body))
		files = append(files, []any{path, len(body), hex.EncodeToString(sum[:])[:16]})
	}
	raw, err := json.Marshal(map[string]any{"version": "v1", "base": "", "files": files})
	if err != nil {
		t.Fatal(err)
	}
	m, err := ParseH5Map(raw)
	if err != nil {
		t.Fatal(err)
	}
	return m
}

type h5Server struct {
	*httptest.Server
	mu   sync.Mutex
	hits map[string]int
}

func newH5Server(t *testing.T, handle func(path string, hit int, w http.ResponseWriter)) *h5Server {
	s := &h5Server{hits: map[string]int{}}
	s.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := strings.TrimPrefix(r.URL.Path, "/assets/")
		s.mu.Lock()
		s.hits[path]++
		hit := s.hits[path]
		s.mu.Unlock()
		handle(path, hit, w)
	}))
	t.Cleanup(s.Close)
	return s
}

func serveFixture(path string, _ int, w http.ResponseWriter) {
	body, ok := h5Fixture[path]
	if !ok {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	_, _ = w.Write([]byte(body))
}

func syncFixture(t *testing.T, root string, m *H5Map, sources ...string) (H5SyncResult, error) {
	t.Helper()
	return SyncH5Assets(context.Background(), H5SyncOptions{
		Root: root, Map: m, Sources: sources, RatePerSecond: 1000, RetryDelay: time.Millisecond,
	})
}

func h5Path(root, rel string) string {
	return filepath.Join(root, filepath.FromSlash(H5AssetsDir), filepath.FromSlash(rel))
}

func TestSyncH5DownloadsThenRepairsOnlyWhatChanged(t *testing.T) {
	root, m := t.TempDir(), h5FixtureMap(t)
	srv := newH5Server(t, serveFixture)
	res, err := syncFixture(t, root, m, srv.URL)
	if err != nil || res.Downloaded != 3 {
		t.Fatalf("first sync: %+v, %v", res, err)
	}
	for rel, want := range h5Fixture {
		if got, _ := os.ReadFile(h5Path(root, rel)); string(got) != want {
			t.Errorf("%s = %q, want %q", rel, got, want)
		}
	}
	if res, err = syncFixture(t, root, m, "http://127.0.0.1:1"); err != nil || res.Downloaded != 0 {
		t.Fatalf("complete server must not need a source: %+v, %v", res, err)
	}
	if err := os.WriteFile(h5Path(root, "creature/index.json"), []byte("short"), 0o644); err != nil {
		t.Fatal(err)
	}
	if res, err = syncFixture(t, root, m, srv.URL); err != nil || res.Downloaded != 1 {
		t.Fatalf("repair: %+v, %v", res, err)
	}
}

func TestMissingH5FilesHashesUntilFirstCompleteSync(t *testing.T) {
	root, m := t.TempDir(), h5FixtureMap(t)
	for rel, body := range h5Fixture {
		if err := os.MkdirAll(filepath.Dir(h5Path(root, rel)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(h5Path(root, rel), []byte(strings.Repeat("x", len(body))), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if missing, err := MissingH5Files(root, m); err != nil || len(missing) != 3 {
		t.Fatalf("same size, wrong content: missing %d, %v; want 3", len(missing), err)
	}
}

func TestSyncH5FallsBackAndRejectsWrongContent(t *testing.T) {
	root, m := t.TempDir(), h5FixtureMap(t)
	bad := newH5Server(t, func(path string, _ int, w http.ResponseWriter) {
		_, _ = w.Write([]byte("<html>login page</html>"))
	})
	good := newH5Server(t, serveFixture)
	if res, err := syncFixture(t, root, m, bad.URL, good.URL); err != nil || res.Downloaded != 3 {
		t.Fatalf("fallback: %+v, %v", res, err)
	}

	onlyBad := t.TempDir()
	if _, err := syncFixture(t, onlyBad, m, bad.URL); err == nil {
		t.Fatal("wrong content was accepted")
	}
	if _, err := os.Stat(h5Path(onlyBad, "creature/index.json")); !os.IsNotExist(err) {
		t.Fatal("a rejected file was left on disk")
	}
	if _, err := os.Stat(h5Path(onlyBad, h5MarkerName)); !os.IsNotExist(err) {
		t.Fatal("an incomplete sync was marked complete")
	}
}

func TestSyncH5RetriesBusyServerButNotNotFound(t *testing.T) {
	m := h5FixtureMap(t)
	busy := newH5Server(t, func(path string, hit int, w http.ResponseWriter) {
		if hit == 1 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		serveFixture(path, hit, w)
	})
	if res, err := syncFixture(t, t.TempDir(), m, busy.URL); err != nil || res.Downloaded != 3 {
		t.Fatalf("busy: %+v, %v", res, err)
	}
	empty := newH5Server(t, func(_ string, _ int, w http.ResponseWriter) { w.WriteHeader(http.StatusNotFound) })
	_, err := syncFixture(t, t.TempDir(), m, empty.URL)
	if err == nil || !strings.Contains(err.Error(), "HTTP 404") {
		t.Fatalf("error must name the cause, got %v", err)
	}
	for path, n := range empty.hits {
		if n != 1 {
			t.Errorf("%s asked %d times, want 1", path, n)
		}
	}
}

func TestSyncH5StopsAskingDeadSource(t *testing.T) {
	var files [][]any
	for i := range 500 {
		files = append(files, []any{"map/" + strings.Repeat("a", i+1) + ".jpg", 1, "0123456789abcdef"})
	}
	raw, _ := json.Marshal(map[string]any{"files": files})
	m, err := ParseH5Map(raw)
	if err != nil {
		t.Fatal(err)
	}
	srv := newH5Server(t, func(_ string, _ int, w http.ResponseWriter) { w.WriteHeader(http.StatusNotFound) })
	if _, err := syncFixture(t, t.TempDir(), m, srv.URL); err == nil {
		t.Fatal("want an error")
	}
	if n := len(srv.hits); n > h5SourceFailLimit+20 {
		t.Fatalf("dead source was asked for %d files", n)
	}
}

func TestParseH5MapRejectsUnsafeEntries(t *testing.T) {
	for name, entry := range map[string]string{
		"parent":   `["../../docker/.env",1,"0123456789abcdef"]`,
		"absolute": `["/etc/passwd",1,"0123456789abcdef"]`,
		"drive":    `["C:/x.png",1,"0123456789abcdef"]`,
		"hash":     `["a.png",1,"zz"]`,
		"size":     `["a.png",-1,"0123456789abcdef"]`,
		"itself":   `["resource-map.json",1,"0123456789abcdef"]`,
	} {
		if _, err := ParseH5Map([]byte(`{"files":[` + entry + `]}`)); err == nil {
			t.Errorf("%s was accepted", name)
		}
	}
}

func TestH5SourcesOrder(t *testing.T) {
	env := map[string]string{"H5_ASSETS_SOURCE": "http://a.example/, https://b.example"}
	if got, err := H5Sources("", env); err != nil || strings.Join(got, " ") != "http://a.example https://b.example" {
		t.Errorf("env: %v, %v", got, err)
	}
	if got, _ := H5Sources("https://flag.example", env); len(got) != 1 || got[0] != "https://flag.example" {
		t.Errorf("flag: %v", got)
	}
	if got, _ := H5Sources("", nil); len(got) != 1 || got[0] != DefaultH5AssetsSource {
		t.Errorf("default: %v", got)
	}
	if _, err := H5Sources("baobeo", nil); err == nil {
		t.Error("a source without a scheme was accepted")
	}
}
