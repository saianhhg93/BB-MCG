// Patches the H5 item table and its line in index.xml, whose "v" is the first 12 hex digits of the table's SHA-256.
package main

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"regexp"
)

var indexVersionPattern = regexp.MustCompile(`<gamedata version="[0-9a-f]{12}"`)

func patchItemXML(content []byte, edits []textEdit) ([]byte, error) {
	for _, edit := range edits {
		start := bytes.Index(content, []byte(fmt.Sprintf(`<r id="%d" `, edit.itemID)))
		if start < 0 {
			return nil, fmt.Errorf("item %d not found", edit.itemID)
		}
		size := bytes.IndexByte(content[start:], '\n')
		if size < 0 {
			return nil, fmt.Errorf("item %d has no line end", edit.itemID)
		}
		row, err := applyPhrases(string(content[start:start+size]), edit.phrases)
		if err != nil {
			return nil, fmt.Errorf("item %d: %w", edit.itemID, err)
		}
		content = bytes.Join([][]byte{content[:start], []byte(row), content[start+size:]}, nil)
	}
	return content, nil
}

func patchIndex(index []byte, table string, content []byte) ([]byte, error) {
	pattern := regexp.MustCompile(`(name="` + table + `" rows="\d+" )bytes="\d+" v="[0-9a-f]+"`)
	if !pattern.Match(index) || !indexVersionPattern.Match(index) {
		return nil, fmt.Errorf("unexpected layout for table %s", table)
	}
	next := pattern.ReplaceAll(index, []byte(fmt.Sprintf(`${1}bytes="%d" v="%s"`, len(content), shortHash(content))))
	if bytes.Equal(next, index) {
		return index, nil
	}
	return indexVersionPattern.ReplaceAll(next, []byte(`<gamedata version="`+shortHash(next)+`"`)), nil
}

func shortHash(content []byte) string {
	sum := sha256.Sum256(content)
	return hex.EncodeToString(sum[:])[:12]
}

func writeWithGzip(path string, content []byte) error {
	current, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if bytes.Equal(current, content) {
		return nil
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
	if err := os.WriteFile(path, content, 0o644); err != nil {
		return err
	}
	return os.WriteFile(path+".gz", packed.Bytes(), 0o644)
}
