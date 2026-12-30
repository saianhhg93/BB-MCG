// H5 picture list: frontend/h5/media/assets/resource-map.json, kept in git while the pictures are not.
//
// Each entry is [path, size, first 16 hex digits of the MD5]. The list is what the H5 client itself reads, so every
// server can tell which pictures it lacks and check them whichever server they come from.
package deploytool

import (
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

const (
	H5AssetsDir     = "frontend/h5/media/assets"
	H5MapName       = "resource-map.json"
	h5MarkerName    = ".synced"
	h5MaxFileBytes  = int64(200 * 1024 * 1024)
	h5HashHexLength = 16
)

var (
	h5PathPattern = regexp.MustCompile(`^[A-Za-z0-9_][A-Za-z0-9_.-]*(/[A-Za-z0-9_][A-Za-z0-9_.-]*)*$`)
	h5HashPattern = regexp.MustCompile(`^[0-9a-f]{16}$`)
)

type H5File struct {
	Path string
	Size int64
	Hash string
}

type H5Map struct {
	Version string
	Files   []H5File
	raw     []byte
}

func (f *H5File) UnmarshalJSON(data []byte) error {
	var parts []json.RawMessage
	if err := json.Unmarshal(data, &parts); err != nil {
		return err
	}
	if len(parts) != 3 {
		return fmt.Errorf("muc co %d phan, can 3", len(parts))
	}
	for i, dst := range []any{&f.Path, &f.Size, &f.Hash} {
		if err := json.Unmarshal(parts[i], dst); err != nil {
			return err
		}
	}
	return nil
}

func ParseH5Map(raw []byte) (*H5Map, error) {
	var doc struct {
		Version string   `json:"version"`
		Files   []H5File `json:"files"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		return nil, fmt.Errorf("danh sach hinh H5 khong hop le: %w", err)
	}
	if len(doc.Files) == 0 {
		return nil, errors.New("danh sach hinh H5 rong")
	}
	seen := make(map[string]bool, len(doc.Files))
	for _, f := range doc.Files {
		key := strings.ToLower(f.Path)
		switch {
		case !h5PathPattern.MatchString(f.Path) || !filepath.IsLocal(filepath.FromSlash(f.Path)):
			return nil, fmt.Errorf("duong dan khong an toan trong danh sach: %q", f.Path)
		case key == H5MapName:
			return nil, fmt.Errorf("danh sach khong duoc chua chinh no: %q", f.Path)
		case f.Size < 0 || f.Size > h5MaxFileBytes:
			return nil, fmt.Errorf("dung luong bat thuong: %s (%d)", f.Path, f.Size)
		case !h5HashPattern.MatchString(f.Hash):
			return nil, fmt.Errorf("ma bam khong hop le: %s", f.Path)
		case seen[key]:
			return nil, fmt.Errorf("duong dan bi trung: %s", f.Path)
		}
		seen[key] = true
	}
	return &H5Map{Version: doc.Version, Files: doc.Files, raw: raw}, nil
}

func LoadH5Map(root string) (*H5Map, error) {
	raw, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(H5AssetsDir), H5MapName))
	if err != nil {
		return nil, err
	}
	return ParseH5Map(raw)
}

func (m *H5Map) Save(root string) error {
	dir := filepath.Join(root, filepath.FromSlash(H5AssetsDir))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	tmp := filepath.Join(dir, H5MapName+".part")
	if err := os.WriteFile(tmp, m.raw, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, filepath.Join(dir, H5MapName))
}

func (m *H5Map) TotalBytes() int64 {
	return sumH5Bytes(m.Files)
}

func sumH5Bytes(files []H5File) int64 {
	var n int64
	for _, f := range files {
		n += f.Size
	}
	return n
}

func (m *H5Map) marker() string {
	normalized := strings.ReplaceAll(string(m.raw), "\r\n", "\n")
	sum := md5.Sum([]byte(normalized))
	return hex.EncodeToString(sum[:])
}

// MissingH5Files lists what the server still has to fetch. Content is hashed until a sync of this same list has
// finished once; after that sizes are enough, which keeps later updates fast.
func MissingH5Files(root string, m *H5Map) ([]H5File, error) {
	dir := filepath.Join(root, filepath.FromSlash(H5AssetsDir))
	done, _ := os.ReadFile(filepath.Join(dir, h5MarkerName))
	sizesOnly := strings.TrimSpace(string(done)) == m.marker()

	var missing []H5File
	for _, f := range m.Files {
		path := filepath.Join(dir, filepath.FromSlash(f.Path))
		info, err := os.Stat(path)
		if errors.Is(err, os.ErrNotExist) || (err == nil && info.Size() != f.Size) {
			missing = append(missing, f)
			continue
		}
		if err != nil {
			return nil, err
		}
		if sizesOnly {
			continue
		}
		hash, err := h5FileHash(path)
		if err != nil {
			return nil, err
		}
		if hash != f.Hash {
			missing = append(missing, f)
		}
	}
	return missing, nil
}

func markH5Synced(root string, m *H5Map) error {
	path := filepath.Join(root, filepath.FromSlash(H5AssetsDir), h5MarkerName)
	return os.WriteFile(path, []byte(m.marker()+"\n"), 0o644)
}

func h5FileHash(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := md5.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil))[:h5HashHexLength], nil
}
