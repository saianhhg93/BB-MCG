// Repository clean-file scanner, _output/repo sync, and bb-mcg-assets.zip builder.
package deploytool

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

const MaxRepoFileBytes = int64(50 * 1024 * 1024)

var excludedRepoPrefixes = []string{
	".git/",
	".agents/",
	".claude/",
	".kilo/",
	".vscode/",
	".venv/",
	".gocache/",
	".next/",
	".codex/",
	".worktrees/",
	".antigravitycli/",
	".handoff/",
	"MCG-Copy/",
	"_output/",
	"_old/",
	"output/",
	"backups/",
	"logs/",
	"temp/",
	"tmp_vi_xml/",
	"dist/",
	"bin/",
	"docker/volumes/db/data/",
	"docker/volumes/storage/",
	"cmd/scripts/downloaded/",
	"frontend/s/res/",
	"frontend/s/sv/",
	"frontend/h5/assets/",
	"frontend/h5/data/",
	"frontend/h5/cocos-js/",
	"frontend/h5/media/",
}

var excludedRepoExact = map[string]bool{
	".env":                                        true,
	"docker/.env":                                 true,
	".DS_Store":                                   true,
	"dashboard/tsconfig.tsbuildinfo":              true,
	"api/proto/lineserver/v1/lineserver.proto":    true,
	"frontend/s/6a41a5ba5c0006ab4e0c1321a2b05027": true,
	"NUL":                                         true,
}

var heavyAssetFrontendRoots = []string{
	"s/res",
	"s/sv",
	"s/6a41a5ba5c0006ab4e0c1321a2b05027",
	"h5/assets",
	"h5/data",
	"h5/cocos-js",
}

func IsExcludedFromRepo(relPath string) bool {
	norm := strings.TrimPrefix(filepath.ToSlash(filepath.Clean(relPath)), "./")
	if norm == "" || norm == "." {
		return true
	}
	if norm == "frontend/s/sv/profile/config.xml.template" {
		return false
	}
	if norm == "frontend/s/sv/profile/config.xml" {
		return true
	}
	if excludedRepoExact[norm] {
		return true
	}
	base := filepath.Base(norm)
	if strings.HasSuffix(base, ".code-workspace") {
		return true
	}
	if base == ".DS_Store" || strings.HasSuffix(base, ".log") || strings.HasSuffix(base, "_bug.swf") || strings.HasSuffix(base, ".exe") {
		if norm != "docs/flashplayer/flashplayer_32_sa.exe" && norm != "docs/flashplayer/flashplayer_32_sa_debug.exe" {
			return true
		}
	}
	for _, seg := range strings.Split(norm, "/") {
		if seg == "node_modules" || seg == ".next" || seg == "__pycache__" || seg == ".git" {
			return true
		}
	}
	for _, p := range excludedRepoPrefixes {
		if norm == strings.TrimSuffix(p, "/") || strings.HasPrefix(norm, p) {
			return true
		}
	}
	if strings.HasPrefix(norm, "docker/data-") {
		return true
	}
	if strings.HasSuffix(norm, ".env") && !strings.HasSuffix(norm, ".env.example") && base != ".env.example" {
		return true
	}
	return false
}

func ScanRepoFiles(root string, maxBytes int64) ([]string, int64, error) {
	if maxBytes <= 0 {
		maxBytes = MaxRepoFileBytes
	}
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return nil, 0, err
	}

	var files []string
	var totalBytes int64
	walkErr := filepath.WalkDir(absRoot, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if path == absRoot {
			return nil
		}
		rel, rErr := filepath.Rel(absRoot, path)
		if rErr != nil {
			return rErr
		}
		norm := filepath.ToSlash(rel)
		if IsExcludedFromRepo(norm) {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if d.IsDir() {
			return nil
		}
		info, iErr := d.Info()
		if iErr != nil {
			return iErr
		}
		if info.Size() > maxBytes {
			return fmt.Errorf("file %s vuot gioi han %d MB (%d bytes)", norm, maxBytes/(1024*1024), info.Size())
		}
		files = append(files, norm)
		totalBytes += info.Size()
		return nil
	})
	if walkErr != nil {
		return nil, 0, walkErr
	}
	tmplRel := "frontend/s/sv/profile/config.xml.template"
	tmplAbs := filepath.Join(absRoot, filepath.FromSlash(tmplRel))
	if info, sErr := os.Stat(tmplAbs); sErr == nil && !info.IsDir() {
		found := false
		for _, f := range files {
			if f == tmplRel {
				found = true
				break
			}
		}
		if !found {
			files = append(files, tmplRel)
			totalBytes += info.Size()
		}
	}
	sort.Strings(files)
	return files, totalBytes, nil
}

func SyncRepoMirror(root, destDir string, files []string) error {
	_ = os.RemoveAll(destDir)
	if err := os.MkdirAll(destDir, 0o755); err != nil {
		return err
	}
	for _, rel := range files {
		if IsExcludedFromRepo(rel) {
			return fmt.Errorf("tu choi dong bo file cam: %s", rel)
		}
		src := filepath.Join(root, filepath.FromSlash(rel))
		dst := filepath.Join(destDir, filepath.FromSlash(rel))
		if err := CopyFile(src, dst, 0o644); err != nil {
			return err
		}
	}
	return nil
}

func CopyFile(src, dst string, mode fs.FileMode) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, mode)
	if err != nil {
		return err
	}
	defer out.Close()

	_, err = io.Copy(out, in)
	return err
}

func zipMethodForExt(name string) uint16 {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".png", ".jpg", ".jpeg", ".gif", ".mp3", ".ogg", ".swf", ".gz", ".zip", ".wasm":
		return zip.Store
	default:
		return zip.Deflate
	}
}

func BuildAssetsZip(root, zipPath, shaPath string) (int, int64, string, error) {
	if err := os.MkdirAll(filepath.Dir(zipPath), 0o755); err != nil {
		return 0, 0, "", err
	}
	tmpZip := zipPath + ".tmp"
	_ = os.Remove(tmpZip)

	out, err := os.Create(tmpZip)
	if err != nil {
		return 0, 0, "", err
	}
	zw := zip.NewWriter(out)

	frontendDir := filepath.Join(root, "frontend")
	entryCount := 0
	for _, sub := range heavyAssetFrontendRoots {
		target := filepath.Join(frontendDir, filepath.FromSlash(sub))
		if _, sErr := os.Stat(target); os.IsNotExist(sErr) {
			continue
		}
		err = filepath.WalkDir(target, func(path string, d fs.DirEntry, wErr error) error {
			if wErr != nil {
				return wErr
			}
			if d.IsDir() {
				return nil
			}
			rel, rErr := filepath.Rel(frontendDir, path)
			if rErr != nil {
				return rErr
			}
			if err := addFileToZip(zw, path, filepath.ToSlash(rel)); err != nil {
				return err
			}
			entryCount++
			return nil
		})
		if err != nil {
			zw.Close()
			out.Close()
			_ = os.Remove(tmpZip)
			return 0, 0, "", err
		}
	}

	if err := zw.Close(); err != nil {
		out.Close()
		_ = os.Remove(tmpZip)
		return 0, 0, "", err
	}
	if err := out.Close(); err != nil {
		_ = os.Remove(tmpZip)
		return 0, 0, "", err
	}
	if entryCount == 0 {
		_ = os.Remove(tmpZip)
		return 0, 0, "", fmt.Errorf("khong tim thay tai nguyen nang trong frontend/")
	}
	if err := os.Rename(tmpZip, zipPath); err != nil {
		return 0, 0, "", err
	}

	hashHex, size, err := fileSHA256AndSize(zipPath)
	if err != nil {
		return 0, 0, "", err
	}
	if shaPath != "" {
		line := fmt.Sprintf("%s  %s\n", hashHex, filepath.Base(zipPath))
		if err := os.WriteFile(shaPath, []byte(line), 0o644); err != nil {
			return 0, 0, "", err
		}
	}
	return entryCount, size, hashHex, nil
}

func addFileToZip(zw *zip.Writer, srcPath, zipName string) error {
	info, err := os.Stat(srcPath)
	if err != nil {
		return err
	}
	hdr, err := zip.FileInfoHeader(info)
	if err != nil {
		return err
	}
	hdr.Name = zipName
	hdr.Method = zipMethodForExt(zipName)

	w, err := zw.CreateHeader(hdr)
	if err != nil {
		return err
	}
	in, err := os.Open(srcPath)
	if err != nil {
		return err
	}
	defer in.Close()

	_, err = io.Copy(w, in)
	return err
}

func fileSHA256AndSize(path string) (string, int64, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", 0, err
	}
	defer f.Close()

	h := sha256.New()
	n, err := io.Copy(h, f)
	if err != nil {
		return "", 0, err
	}
	return hex.EncodeToString(h.Sum(nil)), n, nil
}
