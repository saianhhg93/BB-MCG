// Checks the committed client files (the new descriptions, matching lengths, gzip copies and index) and the patching
// itself on a small SWF whose text gets shorter.
package main

import (
	"bytes"
	"compress/gzip"
	"encoding/binary"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func repoFile(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", name))
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func TestCommittedClientFilesArePatched(t *testing.T) {
	swf, items, index := repoFile(t, flashTextFile), repoFile(t, h5ItemFile), repoFile(t, h5IndexFile)
	if next, err := patchSWF(swf, edits); err != nil || !bytes.Equal(next, swf) {
		t.Fatalf("flash text is not patched: %v", err)
	}
	if next, err := patchItemXML(items, edits); err != nil || !bytes.Equal(next, items) {
		t.Fatalf("h5 text is not patched: %v", err)
	}
	if next, err := patchIndex(index, "item_template", items); err != nil || !bytes.Equal(next, index) {
		t.Fatalf("h5 index is stale: %v", err)
	}
	for name, want := range map[string][]byte{h5ItemFile: items, h5IndexFile: index} {
		reader, err := gzip.NewReader(bytes.NewReader(repoFile(t, name+".gz")))
		if err != nil {
			t.Fatal(err)
		}
		if got, err := io.ReadAll(reader); err != nil || !bytes.Equal(got, want) {
			t.Fatalf("%s.gz differs from its source: %v", name, err)
		}
	}
	body, err := unpackSWF(swf)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Count(body, []byte("Túi Pet Cánh Tím")) != 9 {
		t.Fatal("other descriptions changed")
	}
}

func smallSWF(t *testing.T, text string) []byte {
	t.Helper()
	abc := append(append([]byte{1, 2, 3}, encodeU30(len(text))...), text+"tail"...)
	body := []byte{0, 0, 0, 0, 0}
	body = binary.LittleEndian.AppendUint16(body, tagDoABC<<6|longTagMarker)
	body = binary.LittleEndian.AppendUint32(body, uint32(len(abc)))
	body = append(append(body, abc...), 0, 0)
	file, err := packSWF(9, body)
	if err != nil {
		t.Fatal(err)
	}
	return file
}

func TestPatchSWFMatchesAFreshFile(t *testing.T) {
	pad := strings.Repeat("x", 150)
	edit := []textEdit{{itemID: 1, anchor: "Mo tui: ", phrases: []phrase{{"cu cu cu", "moi"}}}}
	got, err := patchSWF(smallSWF(t, "Mo tui: cu cu cu"+pad), edit)
	if err != nil || !bytes.Equal(got, smallSWF(t, "Mo tui: moi"+pad)) {
		t.Fatalf("patched file differs from a fresh one: %v", err)
	}
	if _, err := patchSWF(smallSWF(t, "Mo tui: khac"+pad), edit); err == nil {
		t.Fatal("an unknown text must be refused")
	}
}
