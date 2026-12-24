// Checks the committed client files (patched, lengths valid, gzip copies and index up to date) and the patching itself
// on small SWF files.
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
	for _, file := range clientFiles(make(map[string][]byte), repoFile(t, h5SkillFile)) {
		content := repoFile(t, file.name)
		if next, err := file.patch(content); err != nil || !bytes.Equal(next, content) {
			t.Fatalf("%s is not patched: %v", file.name, err)
		}
		if !file.gzip {
			continue
		}
		reader, err := gzip.NewReader(bytes.NewReader(repoFile(t, file.name+".gz")))
		if err != nil {
			t.Fatal(err)
		}
		if got, err := io.ReadAll(reader); err != nil || !bytes.Equal(got, content) {
			t.Fatalf("%s.gz differs from its source: %v", file.name, err)
		}
	}
}

func smallSWF(t *testing.T, code string, values ...string) []byte {
	t.Helper()
	abc := []byte{0, 0, 0, 0, 'f', 0, 16, 0, 46, 0, 2, 7, 0, 0, byte(len(values) + 1)}
	for _, value := range values {
		abc = append(binary.AppendUvarint(abc, uint64(len(value))), value...)
	}
	abc = append(abc, code...)
	body := binary.LittleEndian.AppendUint16([]byte{0, 0, 0, 0, 0}, tagDoABC<<6|longTagMarker)
	body = binary.LittleEndian.AppendUint32(body, uint32(len(abc)))
	file, err := packSWF(9, append(append(body, abc...), 0, 0))
	if err != nil {
		t.Fatal(err)
	}
	return file
}

func TestPatchTextSWFMatchesAFreshFile(t *testing.T) {
	pad := strings.Repeat("x", 105)
	burin := "Túi Quà Thú Cưỡi Burin"
	got, err := patchTextSWF(smallSWF(t, "code", "a", "Túi Pet Cánh Tím"+pad, "Túi Quà Pet Cánh Tím", burin))
	if err != nil || !bytes.Equal(got, smallSWF(t, "code", "a", "Túi Cánh Tím"+pad, "Túi Cánh Tím", burin)) {
		t.Fatalf("patched file differs from a fresh one: %v", err)
	}
	if _, err := patchTextSWF(smallSWF(t, "code", "a", burin)); err == nil {
		t.Fatal("a file with neither text must be refused")
	}
}

func TestPatchMainSWFRenamesOnlyTheMount(t *testing.T) {
	values := []string{"id", "6", "name", "Bông Gòn", "description", "type", "1", "gold", "Ma Tinh Chi Vương", "1991", ""}
	const flight = "\x2c\x01\x2c\x0a\x2c\x03\x2c\x04"
	mount := func(name string) string {
		return "\x2c\x01\x2c\x02\x2c\x03\x2c" + name + "\x2c\x05\x2c\x0b\x2c\x06\x2c\x07\x2c\x08"
	}
	stored := maskMainFile(smallSWF(t, flight+mount("\x04"), values...))
	got, err := patchMainSWF(stored, nil)
	if err != nil || !bytes.Equal(maskMainFile(got), smallSWF(t, flight+mount("\x09"), values...)) {
		t.Fatalf("wrong rename: %v", err)
	}
	if again, err := patchMainSWF(got, nil); err != nil || !bytes.Equal(again, got) {
		t.Fatalf("second run changed the file: %v", err)
	}
	if _, err := patchMainSWF(maskMainFile(smallSWF(t, flight, values...)), nil); err == nil {
		t.Fatal("a file without the mount must be refused")
	}
}

func TestMarksOfEnhancedSkills(t *testing.T) {
	for old, want := range map[string]string{
		"∮Trảm Linh∮": "◆Trảm Linh◆", " ㄨ Trảm Linh ㄨ": "★Trảm Linh★", "Bảo Thạch*Tấn Công∮": "Bảo Thạch*Tấn Công◆",
		"0xFF0000|ㄨ|ㄨ": "0xFF0000|ㄨ|ㄨ", "Trảm Linh": "Trảm Linh",
	} {
		if got := strings.TrimSpace(markText(old)); got != want || markText(got) != got {
			t.Errorf("markText(%q) = %q, want %q", old, got, want)
		}
	}
	for _, name := range []string{"frontend/h5/data/skill.xml", "frontend/h5/data/buff.xml"} {
		if xmlName.Match(repoFile(t, name)) {
			t.Errorf("%s still holds an old mark", name)
		}
	}
}
