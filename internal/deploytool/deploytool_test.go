// Unit tests for asset fallback downloader, Zip Slip protection, and repo/release filters.
package deploytool

import (
	"archive/zip"
	"bytes"
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func makeValidTestZipBytes(t *testing.T, entryName, content string) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	w, err := zw.Create(entryName)
	if err != nil {
		t.Fatalf("create zip entry: %v", err)
	}
	if _, err := w.Write([]byte(content)); err != nil {
		t.Fatalf("write zip entry: %v", err)
	}
	if err := zw.Close(); err != nil {
		t.Fatalf("close zip writer: %v", err)
	}
	return buf.Bytes()
}

func TestDownloadAssetsFallbackOrder(t *testing.T) {
	zipData := makeValidTestZipBytes(t, "s/res/test.txt", "bb-mcg-assets-ok")
	var hits []string

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits = append(hits, r.URL.Path)
		switch r.URL.Path {
		case "/gdrive":
			w.Header().Set("Content-Type", "text/html")
			_, _ = w.Write([]byte("<html>quota exceeded</html>"))
		case "/mediafire":
			w.Header().Set("Content-Type", "text/html")
			_, _ = fmt.Fprintf(w, `<a id="downloadButton" href="https://download123.mediafire.com/invalid.zip">Download</a>`)
		case "/github":
			if r.Header.Get("Authorization") != "Bearer test-pat" {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			w.Header().Set("Content-Type", "application/octet-stream")
			_, _ = w.Write(zipData)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	destZip := filepath.Join(t.TempDir(), "assets.zip")
	srcName, err := DownloadAssetsWithFallback(context.Background(), DownloadOptions{
		GoogleDriveURL:   srv.URL + "/gdrive",
		MediaFireURL:     srv.URL + "/mediafire",
		GitHubReleaseURL: srv.URL + "/github",
		GitHubPAT:        "test-pat",
		DestZipPath:      destZip,
		HTTPClient:       srv.Client(),
	})
	if err != nil {
		t.Fatalf("DownloadAssetsWithFallback failed: %v", err)
	}
	if srcName != "GitHub Releases" {
		t.Fatalf("expected fallback to GitHub Releases, got %q", srcName)
	}
	if len(hits) != 4 || hits[0] != "/gdrive" || hits[1] != "/gdrive" || hits[2] != "/mediafire" || hits[3] != "/github" {
		t.Fatalf("unexpected fallback call sequence: %v", hits)
	}

	extractDir := t.TempDir()
	if err := ExtractZipSafe(destZip, extractDir); err != nil {
		t.Fatalf("ExtractZipSafe failed: %v", err)
	}
	got, err := os.ReadFile(filepath.Join(extractDir, "s", "res", "test.txt"))
	if err != nil || string(got) != "bb-mcg-assets-ok" {
		t.Fatalf("extracted content mismatch: %q (err=%v)", string(got), err)
	}
}

func TestDownloadAssetsMediaFireSuccessSkipsGitHub(t *testing.T) {
	zipData := makeValidTestZipBytes(t, "h5/assets/ok.txt", "mf-ok")
	githubCalled := false

	var baseURL string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/gdrive":
			w.WriteHeader(http.StatusForbidden)
		case "/mf-page":
			w.Header().Set("Content-Type", "text/html")
			_, _ = fmt.Fprintf(w, `<a id="downloadButton" href="%s/mf-direct">Download</a>`, baseURL)
		case "/mf-direct":
			_, _ = w.Write(zipData)
		case "/github":
			githubCalled = true
			w.WriteHeader(http.StatusOK)
		}
	}))
	defer srv.Close()
	baseURL = srv.URL

	destZip := filepath.Join(t.TempDir(), "assets.zip")
	srcName, err := DownloadAssetsWithFallback(context.Background(), DownloadOptions{
		GoogleDriveURL:   srv.URL + "/gdrive",
		MediaFireURL:     srv.URL + "/mf-page",
		GitHubReleaseURL: srv.URL + "/github",
		DestZipPath:      destZip,
		HTTPClient:       srv.Client(),
	})
	if err != nil {
		t.Fatalf("expected MediaFire success, got %v", err)
	}
	if srcName != "MediaFire" || githubCalled {
		t.Fatalf("expected MediaFire without calling GitHub, got src=%q githubCalled=%v", srcName, githubCalled)
	}
}

func TestExtractZipSafeRejectsZipSlip(t *testing.T) {
	badZip := filepath.Join(t.TempDir(), "bad.zip")
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	w, err := zw.Create("../../evil.txt")
	if err != nil {
		t.Fatalf("create evil entry: %v", err)
	}
	_, _ = w.Write([]byte("pwn"))
	_ = zw.Close()

	if err := os.WriteFile(badZip, buf.Bytes(), 0o644); err != nil {
		t.Fatalf("write bad zip: %v", err)
	}
	err = ExtractZipSafe(badZip, t.TempDir())
	if err == nil || !strings.Contains(err.Error(), "zip slip") {
		t.Fatalf("expected zip slip rejection error, got: %v", err)
	}
}

func TestScanRepoFilesSafetyFilters(t *testing.T) {
	root := t.TempDir()
	_ = os.MkdirAll(filepath.Join(root, "docker"), 0o755)
	_ = os.MkdirAll(filepath.Join(root, "frontend", "s", "res"), 0o755)
	_ = os.MkdirAll(filepath.Join(root, "cmd", "gameserver"), 0o755)
	_ = os.MkdirAll(filepath.Join(root, ".agents", "skills"), 0o755)
	_ = os.MkdirAll(filepath.Join(root, ".claude"), 0o755)
	_ = os.MkdirAll(filepath.Join(root, ".kilo"), 0o755)
	_ = os.MkdirAll(filepath.Join(root, ".vscode"), 0o755)

	_ = os.WriteFile(filepath.Join(root, "docker", ".env"), []byte("SECRET=1"), 0o644)
	_ = os.WriteFile(filepath.Join(root, "docker", ".env.example"), []byte("SERVER_NAME=BB MCG"), 0o644)
	_ = os.WriteFile(filepath.Join(root, "frontend", "s", "res", "big.png"), []byte("img"), 0o644)
	_ = os.WriteFile(filepath.Join(root, "cmd", "gameserver", "main.go"), []byte("package main"), 0o644)
	_ = os.WriteFile(filepath.Join(root, ".agents", "skills", "x.md"), []byte("agent"), 0o644)
	_ = os.WriteFile(filepath.Join(root, ".claude", "settings.json"), []byte("{}"), 0o644)
	_ = os.WriteFile(filepath.Join(root, ".kilo", "kilo.jsonc"), []byte("{}"), 0o644)
	_ = os.WriteFile(filepath.Join(root, ".vscode", "mcp.json"), []byte("{}"), 0o644)
	_ = os.WriteFile(filepath.Join(root, "MCG.code-workspace"), []byte("{}"), 0o644)

	files, _, err := ScanRepoFiles(root, 1024*1024)
	if err != nil {
		t.Fatalf("ScanRepoFiles failed: %v", err)
	}
	joined := strings.Join(files, ",")
	if strings.Contains(joined, "docker/.env,") || strings.HasSuffix(joined, "docker/.env") {
		t.Fatalf("docker/.env must be excluded from repo files: %v", files)
	}
	if strings.Contains(joined, "frontend/s/res") {
		t.Fatalf("frontend/s/res must be excluded from repo files: %v", files)
	}
	for _, forbidden := range []string{".agents", ".claude", ".kilo", ".vscode", "MCG.code-workspace"} {
		if strings.Contains(joined, forbidden) {
			t.Fatalf("%s must be excluded from repo files: %v", forbidden, files)
		}
	}
	if !strings.Contains(joined, "docker/.env.example") || !strings.Contains(joined, "cmd/gameserver/main.go") {
		t.Fatalf("expected example env and source file in scan output: %v", files)
	}

	_ = os.WriteFile(filepath.Join(root, "oversize.bin"), make([]byte, 2048), 0o644)
	if _, _, err := ScanRepoFiles(root, 1024); err == nil {
		t.Fatalf("expected error when non-excluded file exceeds maxBytes limit")
	}
}

func TestRenderConfigXMLAndFilter(t *testing.T) {
	if IsExcludedFromRepo("frontend/s/sv/profile/config.xml.template") {
		t.Fatalf("config.xml.template must not be excluded from repo")
	}
	if !IsExcludedFromRepo("frontend/s/sv/profile/config.xml") {
		t.Fatalf("runtime config.xml must be excluded from repo")
	}

	root := t.TempDir()
	profDir := filepath.Join(root, "frontend", "s", "sv", "profile")
	if err := os.MkdirAll(profDir, 0o755); err != nil {
		t.Fatalf("mkdir profile: %v", err)
	}
	tmpl := "<config><name>${SERVER_NAME}</name><resource>http://${SERVER_PUBLIC_HOST}:${WEB_HTTP_PORT}/s/</resource><logic>${SERVER_PUBLIC_HOST}:${RTMP_PORT}/master/test/</logic></config>\n"
	if err := os.WriteFile(filepath.Join(profDir, "config.xml.template"), []byte(tmpl), 0o644); err != nil {
		t.Fatalf("write template: %v", err)
	}

	ok, err := RenderConfigXML(root, map[string]string{
		"SERVER_NAME":        "BB MCG Test",
		"SERVER_PUBLIC_HOST": "baobeo.loginto.me",
		"WEB_HTTP_PORT":      "8080",
		"RTMP_PORT":          "1935",
	})
	if err != nil || !ok {
		t.Fatalf("RenderConfigXML failed: ok=%v err=%v", ok, err)
	}
	got, err := os.ReadFile(filepath.Join(profDir, "config.xml"))
	if err != nil {
		t.Fatalf("read rendered config.xml: %v", err)
	}
	s := string(got)
	if !strings.Contains(s, "BB MCG Test") || !strings.Contains(s, "http://baobeo.loginto.me:8080/s/") || !strings.Contains(s, "baobeo.loginto.me:1935/master/test/") {
		t.Fatalf("unexpected rendered config.xml: %s", s)
	}

	ok, err = RenderConfigXML(root, nil)
	if err != nil || !ok {
		t.Fatalf("RenderConfigXML fallback failed: ok=%v err=%v", ok, err)
	}
	gotDefault, _ := os.ReadFile(filepath.Join(profDir, "config.xml"))
	sd := string(gotDefault)
	if !strings.Contains(sd, "http://localhost:8888/s/") || !strings.Contains(sd, "localhost:1935/master/test/") {
		t.Fatalf("unexpected fallback config.xml: %s", sd)
	}
}
