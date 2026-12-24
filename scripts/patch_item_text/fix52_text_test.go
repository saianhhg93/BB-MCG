// Verifies FIX_52 translation table coverage, idempotency, and H5 XML validity.
package main

import (
	"bytes"
	"encoding/xml"
	"os"
	"path/filepath"
	"regexp"
	"testing"
)

var reCJKTest = regexp.MustCompile(`[\x{4e00}-\x{9fff}]`)

func TestFix52TranslationCount(t *testing.T) {
	if len(fix52Entries) != 163 {
		t.Fatalf("got %d entries, want 163", len(fix52Entries))
	}
	clientOnly := 0
	chCount := 0
	mainCount := 0
	for _, e := range fix52Entries {
		if e.ClientOnly {
			clientOnly++
		}
		switch e.FlashTarget {
		case "chfields":
			chCount++
		case "main":
			mainCount++
		default:
			t.Fatalf("unexpected flash_target %q for %s.%d.%s", e.FlashTarget, e.Table, e.ID, e.Field)
		}
		if reCJKTest.MatchString(e.NewDB) || reCJKTest.MatchString(e.NewFlash) || reCJKTest.MatchString(e.NewH5) {
			t.Errorf("translation for %s.%d.%s still contains CJK", e.Table, e.ID, e.Field)
		}
	}
	if clientOnly != 14 || chCount != 124 || mainCount != 39 {
		t.Fatalf("counts mismatch: clientOnly=%d ch=%d main=%d", clientOnly, chCount, mainCount)
	}
}

func TestFix52XMLValidAndPatched(t *testing.T) {
	for _, item := range []struct{ table, file string }{
		{"skill", h5SkillFile},
		{"buff", h5BuffFile},
		{"quest", h5QuestFile},
		{"npc", h5NPCFile},
	} {
		data, err := os.ReadFile(filepath.Join("..", "..", item.file))
		if err != nil {
			t.Skipf("%s missing: %v", item.file, err)
		}
		dec := xml.NewDecoder(bytes.NewReader(data))
		for {
			_, err := dec.Token()
			if err != nil {
				if err.Error() != "EOF" {
					t.Fatalf("invalid XML in %s: %v", item.file, err)
				}
				break
			}
		}
		again, err := patchFix52XML(item.table, data)
		if err != nil {
			t.Fatalf("patchFix52XML(%s): %v", item.table, err)
		}
		if !bytes.Equal(data, again) {
			t.Fatalf("%s is not yet patched with FIX_52 translations", item.file)
		}
	}
}
