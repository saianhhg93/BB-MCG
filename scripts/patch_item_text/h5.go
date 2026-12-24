// Patches the H5 tables and their lines in index.xml, whose "v" is the first 12 hex digits of a table's SHA-256.
package main

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"regexp"
	"sort"
)

var indexVersionPattern = regexp.MustCompile(`<gamedata version="[0-9a-f]{12}"`)

func patchItemXML(content []byte) ([]byte, error) {
	text := string(content)
	if err := checkPhrases(text, phrases); err != nil {
		return nil, err
	}
	return []byte(applyPhrases(text, phrases)), nil
}

func patchMountXML(content []byte) ([]byte, error) {
	for _, name := range mountNames {
		before := []byte(fmt.Sprintf(`<r id="%d" name="%s" `, name.id, name.old))
		after := []byte(fmt.Sprintf(`<r id="%d" name="%s" `, name.id, name.new))
		if bytes.Contains(content, after) {
			continue
		}
		if bytes.Count(content, before) != 1 {
			return nil, fmt.Errorf("mount %d not found", name.id)
		}
		content = bytes.Replace(content, before, after, 1)
	}
	return content, nil
}

func patchHandbookXML(content []byte) ([]byte, error) {
	row := regexp.MustCompile(fmt.Sprintf(`<r id="%d" name="%s" [^>]*>`, handbookSkill.row, handbookSkill.name))
	line := row.Find(content)
	before, after := []byte(handbookSkill.key+`=""`), []byte(handbookSkill.key+`="`+handbookSkill.value+`"`)
	if bytes.Contains(line, after) {
		return content, nil
	}
	if !bytes.Contains(line, before) {
		return nil, fmt.Errorf("handbook row %d not found or already set", handbookSkill.row)
	}
	return bytes.Replace(content, line, bytes.Replace(line, before, after, 1), 1), nil
}

func patchIndex(index []byte, tables map[string][]byte) ([]byte, error) {
	names := make([]string, 0, len(tables))
	for name := range tables {
		names = append(names, name)
	}
	sort.Strings(names)
	next := index
	for _, name := range names {
		pattern := regexp.MustCompile(`(name="` + name + `" rows="\d+" )bytes="\d+" v="[0-9a-f]+"`)
		if !pattern.Match(next) || !indexVersionPattern.Match(next) {
			return nil, fmt.Errorf("unexpected layout for table %s", name)
		}
		content := tables[name]
		next = pattern.ReplaceAll(next, []byte(fmt.Sprintf(`${1}bytes="%d" v="%s"`, len(content), shortHash(content))))
	}
	if bytes.Equal(next, index) {
		return index, nil
	}
	return indexVersionPattern.ReplaceAll(next, []byte(`<gamedata version="`+shortHash(next)+`"`)), nil
}

func shortHash(content []byte) string {
	sum := sha256.Sum256(content)
	return hex.EncodeToString(sum[:])[:12]
}

func writeChanged(path string, content []byte, withGzip bool) error {
	current, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if bytes.Equal(current, content) {
		return nil
	}
	if err := os.WriteFile(path, content, 0o644); err != nil || !withGzip {
		return err
	}
	var packed bytes.Buffer
	writer, err := gzip.NewWriterLevel(&packed, gzip.BestCompression)
	if err != nil {
		return err
	}
	if _, err := writer.Write(content); err != nil {
		return err
	}
	if err := writer.Close(); err != nil {
		return err
	}
	return os.WriteFile(path+".gz", packed.Bytes(), 0o644)
}
