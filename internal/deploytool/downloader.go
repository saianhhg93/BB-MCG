// Asset downloader with Google Drive, MediaFire, GitHub Releases fallback and Zip Slip protection.
package deploytool

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

var zipMagicHeader = []byte{0x50, 0x4b, 0x03, 0x04}

var (
	reGDriveIDPath   = regexp.MustCompile(`/file/d/([a-zA-Z0-9_-]+)`)
	reGDriveIDQuery  = regexp.MustCompile(`[?&]id=([a-zA-Z0-9_-]+)`)
	reGDriveConfirm  = regexp.MustCompile(`name="confirm"\s+value="([^"]+)"`)
	reGDriveUUID     = regexp.MustCompile(`name="uuid"\s+value="([^"]+)"`)
	reGDriveAction   = regexp.MustCompile(`<form[^>]+id="download-form"[^>]+action="([^"]+)"`)
	reMediaFireLink  = regexp.MustCompile(`href="(https://download[0-9]*\.mediafire\.com/[^"]+)"`)
	reMediaFireBtn   = regexp.MustCompile(`id="downloadButton"[^>]+href="([^"]+)"`)
)

type DownloadOptions struct {
	GoogleDriveURL   string
	MediaFireURL     string
	GitHubReleaseURL string
	GitHubPAT        string
	DestZipPath      string
	HTTPClient       *http.Client
	Logf             func(format string, args ...any)
}

func logProgress(fn func(string, ...any), format string, args ...any) {
	if fn != nil {
		fn(format, args...)
	}
}

func newDownloadClient(base *http.Client) *http.Client {
	if base != nil {
		return base
	}
	jar, _ := cookiejar.New(nil)
	return &http.Client{
		Jar:     jar,
		Timeout: 30 * time.Minute,
	}
}

func DownloadAssetsWithFallback(ctx context.Context, opts DownloadOptions) (string, error) {
	if strings.TrimSpace(opts.DestZipPath) == "" {
		return "", errors.New("destination zip path is required")
	}
	if err := os.MkdirAll(filepath.Dir(opts.DestZipPath), 0o755); err != nil {
		return "", err
	}

	client := newDownloadClient(opts.HTTPClient)
	type source struct {
		name string
		url  string
		fn   func(context.Context, *http.Client, string, string, string) error
	}
	sources := []source{
		{name: "Google Drive", url: strings.TrimSpace(opts.GoogleDriveURL), fn: downloadGoogleDrive},
		{name: "MediaFire", url: strings.TrimSpace(opts.MediaFireURL), fn: downloadMediaFire},
		{name: "GitHub Releases", url: strings.TrimSpace(opts.GitHubReleaseURL), fn: downloadGitHubRelease},
	}

	var errs []string
	for _, src := range sources {
		if src.url == "" {
			continue
		}
		logProgress(opts.Logf, "Dang thu tai bb-mcg-assets.zip tu %s...", src.name)
		_ = os.Remove(opts.DestZipPath)
		err := src.fn(ctx, client, src.url, opts.GitHubPAT, opts.DestZipPath)
		if err == nil {
			if vErr := VerifyZipFile(opts.DestZipPath); vErr == nil {
				logProgress(opts.Logf, "Tai va kiem tra ZIP thanh cong tu %s.", src.name)
				return src.name, nil
			} else {
				err = vErr
			}
		}
		_ = os.Remove(opts.DestZipPath)
		errs = append(errs, fmt.Sprintf("%s: %v", src.name, err))
		logProgress(opts.Logf, "Nguon %s that bai: %v", src.name, err)
	}

	if len(errs) == 0 {
		return "", errors.New("chua cau hinh link tai assets (ASSETS_GDRIVE_URL / ASSETS_MEDIAFIRE_URL / ASSETS_GITHUB_RELEASE_URL)")
	}
	return "", fmt.Errorf("tat ca nguon tai assets deu that bai (%s)", strings.Join(errs, "; "))
}

func extractGDriveFileID(rawURL string) string {
	if m := reGDriveIDPath.FindStringSubmatch(rawURL); len(m) == 2 {
		return m[1]
	}
	if m := reGDriveIDQuery.FindStringSubmatch(rawURL); len(m) == 2 {
		return m[1]
	}
	return ""
}

func downloadGoogleDrive(ctx context.Context, client *http.Client, rawURL, _ string, dest string) error {
	targetURL := rawURL
	if fileID := extractGDriveFileID(rawURL); fileID != "" {
		if strings.Contains(rawURL, "drive.google.com") {
			targetURL = fmt.Sprintf("https://drive.usercontent.google.com/download?id=%s&export=download&confirm=t", url.QueryEscape(fileID))
		}
	}

	isZip, htmlBody, err := fetchToFileOrHTML(ctx, client, targetURL, nil, dest)
	if err != nil {
		return err
	}
	if isZip {
		return nil
	}

	actionURL := targetURL
	if m := reGDriveAction.FindStringSubmatch(htmlBody); len(m) == 2 {
		actionURL = strings.ReplaceAll(m[1], "&amp;", "&")
	}
	confirm := "t"
	if m := reGDriveConfirm.FindStringSubmatch(htmlBody); len(m) == 2 {
		confirm = m[1]
	}
	parsed, pErr := url.Parse(actionURL)
	if pErr != nil {
		return fmt.Errorf("khong phan tich duoc link xac nhan Google Drive: %w", pErr)
	}
	q := parsed.Query()
	q.Set("confirm", confirm)
	if m := reGDriveUUID.FindStringSubmatch(htmlBody); len(m) == 2 {
		q.Set("uuid", m[1])
	}
	parsed.RawQuery = q.Encode()

	okZip, _, err := fetchToFileOrHTML(ctx, client, parsed.String(), nil, dest)
	if err != nil {
		return err
	}
	if !okZip {
		return errors.New("Google Drive tra ve trang HTML thay vi tep ZIP (kiem tra quyen chia se)")
	}
	return nil
}

func downloadMediaFire(ctx context.Context, client *http.Client, rawURL, _ string, dest string) error {
	isZip, htmlBody, err := fetchToFileOrHTML(ctx, client, rawURL, nil, dest)
	if err != nil {
		return err
	}
	if isZip {
		return nil
	}

	directURL := ""
	if m := reMediaFireLink.FindStringSubmatch(htmlBody); len(m) == 2 {
		directURL = m[1]
	} else if m := reMediaFireBtn.FindStringSubmatch(htmlBody); len(m) == 2 {
		directURL = m[1]
	}
	if directURL == "" {
		return errors.New("khong tim thay link tai truc tiep tren trang MediaFire")
	}
	directURL = strings.ReplaceAll(directURL, "&amp;", "&")

	okZip, _, err := fetchToFileOrHTML(ctx, client, directURL, nil, dest)
	if err != nil {
		return err
	}
	if !okZip {
		return errors.New("MediaFire tra ve du lieu khong phai tep ZIP")
	}
	return nil
}

func downloadGitHubRelease(ctx context.Context, client *http.Client, rawURL, pat, dest string) error {
	headers := map[string]string{
		"Accept": "application/octet-stream",
	}
	if strings.TrimSpace(pat) != "" {
		headers["Authorization"] = "Bearer " + strings.TrimSpace(pat)
	}
	isZip, _, err := fetchToFileOrHTML(ctx, client, rawURL, headers, dest)
	if err != nil {
		return err
	}
	if !isZip {
		return errors.New("GitHub Release khong tra ve tep ZIP hop le")
	}
	return nil
}

func fetchToFileOrHTML(ctx context.Context, client *http.Client, targetURL string, headers map[string]string, dest string) (bool, string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, targetURL, nil)
	if err != nil {
		return false, "", err
	}
	req.Header.Set("User-Agent", "BB-MCG-Installer/1.0")
	for k, v := range headers {
		req.Header.Set(k, v)
	}

	resp, err := client.Do(req)
	if err != nil {
		return false, "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return false, "", fmt.Errorf("HTTP %d", resp.StatusCode)
	}

	prefix := make([]byte, 4)
	n, readErr := io.ReadFull(resp.Body, prefix)
	if readErr != nil && !errors.Is(readErr, io.ErrUnexpectedEOF) && !errors.Is(readErr, io.EOF) {
		return false, "", readErr
	}
	prefix = prefix[:n]

	if len(prefix) == 4 && bytes.Equal(prefix, zipMagicHeader) {
		out, fErr := os.Create(dest)
		if fErr != nil {
			return false, "", fErr
		}
		if _, wErr := out.Write(prefix); wErr != nil {
			out.Close()
			return false, "", wErr
		}
		if _, cErr := io.Copy(out, resp.Body); cErr != nil {
			out.Close()
			return false, "", cErr
		}
		if cErr := out.Close(); cErr != nil {
			return false, "", cErr
		}
		return true, "", nil
	}

	limited := io.LimitReader(resp.Body, 512*1024)
	rest, _ := io.ReadAll(limited)
	html := string(append(prefix, rest...))
	return false, html, nil
}

func VerifyZipFile(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()

	buf := make([]byte, 4)
	if _, err := io.ReadFull(f, buf); err != nil {
		return fmt.Errorf("tep qua ngan hoac loi doc: %w", err)
	}
	if !bytes.Equal(buf, zipMagicHeader) {
		return errors.New("khong dung dinh dang ZIP (thieu magic PK\\x03\\x04)")
	}
	r, err := zip.OpenReader(path)
	if err != nil {
		return fmt.Errorf("tep ZIP bi hong: %w", err)
	}
	_ = r.Close()
	return nil
}

func ExtractZipSafe(zipPath, destDir string) error {
	reader, err := zip.OpenReader(zipPath)
	if err != nil {
		return err
	}
	defer reader.Close()

	absDest, err := filepath.Abs(destDir)
	if err != nil {
		return err
	}
	prefix := absDest + string(os.PathSeparator)

	for _, file := range reader.File {
		name := filepath.FromSlash(file.Name)
		if filepath.IsAbs(name) || strings.HasPrefix(name, "..") {
			return fmt.Errorf("zip slip bi chan: %s", file.Name)
		}
		targetPath := filepath.Clean(filepath.Join(absDest, name))
		if targetPath != absDest && !strings.HasPrefix(targetPath, prefix) {
			return fmt.Errorf("zip slip vuot ra ngoai thu muc dich: %s", file.Name)
		}
		if file.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("khong cho phep symlink trong zip: %s", file.Name)
		}
		if file.FileInfo().IsDir() {
			if err := os.MkdirAll(targetPath, 0o755); err != nil {
				return err
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(targetPath), 0o755); err != nil {
			return err
		}
		if err := writeZipEntry(file, targetPath); err != nil {
			return err
		}
	}
	return nil
}

func writeZipEntry(file *zip.File, targetPath string) error {
	rc, err := file.Open()
	if err != nil {
		return err
	}
	defer rc.Close()

	out, err := os.OpenFile(targetPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		return err
	}
	defer out.Close()

	_, err = io.Copy(out, rc)
	return err
}
