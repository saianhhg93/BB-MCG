// Copies the items, titles, skills and creatures that were edited in the dashboard into the files of the Flash and H5 clients.
//
// The dashboard writes down every row it changes in zz_admin_panel_overrides.sql; the values come from the database. Rows published earlier
// are remembered, so an edit that was taken back returns to its old text too. Files are saved before they change and can be put back.
// The Flash file is compared without our own code tag (clientext.go), so installing a newer tag does not block putting files back.
// The web server may hold a file open for a moment on Windows, so replacing one is tried a few times before it is written in place.
package deploytool

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"mcgame-server/internal/clientdata"
)

const (
	overridesFile   = "supabase/seeds/zz_admin_panel_overrides.sql"
	flashMainFile   = "frontend/s/sv/6a41a5ba5c0006ab4e0c1321a2b05027"
	flashTextFile   = "frontend/s/res/73d7c51b6d3b9dd6252ba98408212f90"
	h5DataDir       = "frontend/h5/data"
	clientBackupDir = "docker/backups/client"
	publishedList   = clientBackupDir + "/published.json"
	backupManifest  = "manifest.json"
	replaceTries    = 10
	replaceWait     = 200 * time.Millisecond
)

var ErrNoClientBackup = errors.New("chua co ban luu nao cua client")

var overrideKey = regexp.MustCompile(`(?m)^-- @override-start key=data\.(\w+):(\d+) `)

type ClientDataResult struct {
	Edited, Flash, H5 int
	Files             []string
}

func PublishClientData(ctx context.Context, opts DBBootstrapOptions, now time.Time) (ClientDataResult, error) {
	opts = normalizeDBBootstrapOptions(opts)
	var result ClientDataResult
	wanted, err := editedRows(opts.RepoRoot)
	if err != nil {
		return result, err
	}
	var edits []clientdata.Edited
	for _, table := range clientdata.Tables {
		rows, err := readRows(ctx, opts, table, wanted[table.Source])
		if err != nil {
			return result, err
		}
		edits = append(edits, rows...)
	}
	result.Edited = len(edits)
	if len(edits) == 0 {
		return result, nil
	}
	files, err := buildClientFiles(opts.RepoRoot, edits, &result)
	if err != nil {
		return result, err
	}
	if err := writeClientFiles(opts.RepoRoot, files, now); err != nil {
		return result, err
	}
	for path := range files {
		result.Files = append(result.Files, path)
	}
	slices.Sort(result.Files)
	return result, writeJSON(filepath.Join(opts.RepoRoot, publishedList), wanted)
}

func editedRows(root string) (map[string][]int, error) {
	wanted := map[string][]int{}
	if raw, err := os.ReadFile(filepath.Join(root, publishedList)); err == nil {
		if err := json.Unmarshal(raw, &wanted); err != nil {
			return nil, fmt.Errorf("%s: %w", publishedList, err)
		}
	}
	raw, err := os.ReadFile(filepath.Join(root, overridesFile))
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	for _, m := range overrideKey.FindAllStringSubmatch(string(raw), -1) {
		id, err := strconv.Atoi(m[2])
		if err == nil && !slices.Contains(wanted[m[1]], id) {
			wanted[m[1]] = append(wanted[m[1]], id)
		}
	}
	return wanted, nil
}

func readRows(ctx context.Context, opts DBBootstrapOptions, table clientdata.Table, ids []int) ([]clientdata.Edited, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	list := make([]string, len(ids))
	for i, id := range ids {
		list[i] = strconv.Itoa(id)
	}
	out, err := runPSQLQuery(ctx, opts, fmt.Sprintf(
		`select coalesce(jsonb_agg(to_jsonb(r) order by r.id), '[]') from data.%s r where r.id in (%s)`, table.Source, strings.Join(list, ",")))
	if err != nil {
		return nil, err
	}
	decoder := json.NewDecoder(strings.NewReader(out))
	decoder.UseNumber()
	var rows []map[string]any
	if err := decoder.Decode(&rows); err != nil {
		return nil, fmt.Errorf("%s: %w", table.Source, err)
	}
	edits := make([]clientdata.Edited, 0, len(rows))
	for _, row := range rows {
		id, err := strconv.Atoi(fmt.Sprint(row["id"]))
		if err != nil {
			return nil, err
		}
		edits = append(edits, clientdata.Edited{Table: table, ID: id, Values: row})
	}
	return edits, nil
}

func buildClientFiles(root string, edits []clientdata.Edited, result *ClientDataResult) (map[string][]byte, error) {
	files := map[string][]byte{}
	index, err := os.ReadFile(filepath.Join(root, h5DataDir, "index.xml"))
	if err != nil {
		return nil, err
	}
	next := index
	for _, table := range clientdata.Tables {
		var list []clientdata.Edited
		for _, e := range edits {
			if e.Table.Source == table.Source {
				list = append(list, e)
			}
		}
		if len(list) == 0 {
			continue
		}
		path := h5DataDir + "/" + table.XML + ".xml"
		raw, err := os.ReadFile(filepath.Join(root, path))
		if err != nil {
			return nil, err
		}
		xml, err := clientdata.OpenXML(raw)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
		changed := clientdata.PublishXML(xml, list)
		if changed == 0 {
			continue
		}
		result.H5 += changed
		files[path] = xml.Bytes()
		if next, err = clientdata.UpdateIndex(next, table.XML, xml.Count(), files[path]); err != nil {
			return nil, err
		}
	}
	if !bytes.Equal(next, index) {
		files[h5DataDir+"/index.xml"] = next
	}
	return files, buildFlashFiles(root, edits, files, result)
}

func buildFlashFiles(root string, edits []clientdata.Edited, files map[string][]byte, result *ClientDataResult) error {
	var opened [2]*clientdata.Flash
	for i, path := range []string{flashMainFile, flashTextFile} {
		raw, err := os.ReadFile(filepath.Join(root, path))
		if err != nil {
			return err
		}
		if opened[i], err = clientdata.OpenFlash(raw); err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
	}
	changed, err := clientdata.PublishFlash(opened[0], opened[1], edits)
	if err != nil || changed == 0 {
		return err
	}
	result.Flash = changed
	for i, path := range []string{flashMainFile, flashTextFile} {
		if !opened[i].Changed() {
			continue
		}
		if files[path], err = opened[i].Bytes(); err != nil {
			return err
		}
	}
	return nil
}

func writeClientFiles(root string, files map[string][]byte, now time.Time) error {
	if len(files) == 0 {
		return nil
	}
	all := map[string][]byte{}
	for path, content := range files {
		all[path] = content
		if _, err := os.Stat(filepath.Join(root, path+".gz")); err == nil {
			packed, err := gzipBytes(content)
			if err != nil {
				return err
			}
			all[path+".gz"] = packed
		}
	}
	backup := filepath.Join(root, clientBackupDir, now.Format("20060102-150405"))
	manifest := map[string]string{}
	var err error
	for path, content := range all {
		if err := CopyFile(filepath.Join(root, path), filepath.Join(backup, path), 0o644); err != nil {
			return err
		}
		if manifest[path], err = publishedHash(path, content); err != nil {
			return err
		}
	}
	if err := writeJSON(filepath.Join(backup, backupManifest), manifest); err != nil {
		return err
	}
	for path, content := range all {
		if err := ReplaceFile(filepath.Join(root, path), content); err != nil {
			return fmt.Errorf("%w; the old files are in %s", err, backup)
		}
	}
	return nil
}

func RestoreClientData(root string) (string, error) {
	found, err := filepath.Glob(filepath.Join(root, clientBackupDir, "*", backupManifest))
	if err != nil || len(found) == 0 {
		return "", errors.Join(err, ErrNoClientBackup)
	}
	slices.Sort(found)
	backup := filepath.Dir(found[len(found)-1])
	raw, err := os.ReadFile(found[len(found)-1])
	if err != nil {
		return "", err
	}
	manifest, old := map[string]string{}, map[string][]byte{}
	if err := json.Unmarshal(raw, &manifest); err != nil {
		return "", err
	}
	for path, hash := range manifest {
		current, err := os.ReadFile(filepath.Join(root, path))
		if err != nil {
			return "", err
		}
		if old[path], err = os.ReadFile(filepath.Join(backup, path)); err != nil {
			return "", err
		}
		now, err := publishedHash(path, current)
		if err != nil {
			return "", err
		}
		if now != hash && contentHash(current) != hash && !bytes.Equal(current, old[path]) {
			return "", fmt.Errorf("%s da bi thay doi sau lan cap nhat nay, khong ghi de", path)
		}
	}
	for path, content := range old {
		if err := ReplaceFile(filepath.Join(root, path), content); err != nil {
			return "", err
		}
	}
	return backup, os.Rename(filepath.Join(backup, backupManifest), filepath.Join(backup, "restored.json"))
}

func ReplaceFile(path string, content []byte) error {
	temp := path + ".tmp"
	if err := os.WriteFile(temp, content, 0o644); err != nil {
		return err
	}
	var err error
	for range replaceTries {
		if err = os.Rename(temp, path); err == nil {
			return nil
		}
		time.Sleep(replaceWait)
	}
	if direct := os.WriteFile(path, content, 0o644); direct != nil {
		return errors.Join(err, direct, os.Remove(temp))
	}
	return os.Remove(temp)
}

func gzipBytes(content []byte) ([]byte, error) {
	var packed bytes.Buffer
	writer, err := gzip.NewWriterLevel(&packed, gzip.BestCompression)
	if err != nil {
		return nil, err
	}
	if _, err := writer.Write(content); err != nil {
		return nil, err
	}
	err = writer.Close()
	return packed.Bytes(), err
}

func writeJSON(path string, value any) error {
	content, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, content, 0o644)
}

func publishedHash(path string, content []byte) (string, error) {
	if path != flashMainFile {
		return contentHash(content), nil
	}
	plain, err := withFlashExtension(content, nil)
	return contentHash(plain), err
}

func contentHash(content []byte) string {
	sum := sha256.Sum256(content)
	return hex.EncodeToString(sum[:])
}
