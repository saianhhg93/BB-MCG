// Applies FIX_52 remaining Chinese text translations to Flash SWFs and H5 XML tables from fix52_translations.json.
package main

import (
	"bytes"
	_ "embed"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

//go:embed fix52_translations.json
var fix52JSON []byte

type fix52Entry struct {
	Table       string `json:"table"`
	ID          int    `json:"id"`
	Field       string `json:"field"`
	OldFlash    string `json:"old_flash"`
	OldH5       string `json:"old_h5"`
	NewDB       string `json:"new_db"`
	NewFlash    string `json:"new_flash"`
	NewH5       string `json:"new_h5"`
	FlashTarget string `json:"flash_target"`
	ClientOnly  bool   `json:"client_only"`
}

var (
	fix52Entries   = mustLoadFix52Entries()
	fix52TableNums = map[string]byte{"npc": 35, "quest": 45, "skill": 52, "buff": 66}
	fix52AttrNames = map[string]string{
		"name":            "name",
		"description":     "description",
		"info":            "info",
		"start_text":      "startText",
		"complete_text":   "completeText",
		"a_script_text":   "aScriptText",
		"on_service_text": "onServiceText",
	}
)

func mustLoadFix52Entries() []fix52Entry {
	var list []fix52Entry
	if err := json.Unmarshal(fix52JSON, &list); err != nil {
		panic(err)
	}
	return list
}

func xmlEscAttr(s string) string {
	r := strings.NewReplacer(
		"&", "&amp;",
		"<", "&lt;",
		">", "&gt;",
		`"`, "&quot;",
		"\r", "&#13;",
		"\n", "&#10;",
	)
	return r.Replace(s)
}

func patchFix52XML(table string, content []byte) ([]byte, error) {
	out := content
	for _, e := range fix52Entries {
		if e.Table != table {
			continue
		}
		attr := fix52AttrNames[e.Field]
		if attr == "" {
			return nil, fmt.Errorf("unknown xml attr for field %s", e.Field)
		}
		rowRe := regexp.MustCompile(fmt.Sprintf(`<r id="%d" [^>]*>`, e.ID))
		loc := rowRe.FindIndex(out)
		if loc == nil {
			return nil, fmt.Errorf("%s.%d not found in xml", table, e.ID)
		}
		line := out[loc[0]:loc[1]]
		before := []byte(fmt.Sprintf(` %s="%s"`, attr, xmlEscAttr(e.OldH5)))
		after := []byte(fmt.Sprintf(` %s="%s"`, attr, xmlEscAttr(e.NewH5)))
		if bytes.Contains(line, after) {
			continue
		}
		if bytes.Count(line, before) != 1 {
			return nil, fmt.Errorf("%s.%d.%s unexpected xml value", table, e.ID, attr)
		}
		nextLine := bytes.Replace(line, before, after, 1)
		out = bytes.Join([][]byte{out[:loc[0]], nextLine, out[loc[1]:]}, nil)
	}
	return out, nil
}

func findChFieldRowRange(code []byte, tbl byte, idPush []byte) (int, int, bool) {
	needle := []byte{opPushByte, tbl, opGetProperty}
	pos := 0
	for {
		idx := bytes.Index(code[pos:], needle)
		if idx < 0 {
			return 0, 0, false
		}
		at := pos + idx + len(needle)
		_, used := binary.Uvarint(code[at:min(at+5, len(code))])
		if used > 0 && bytes.HasPrefix(code[at+used:], idPush) {
			start := at + used + len(idPush)
			end := bytes.IndexByte(code[start:min(start+800, len(code))], opNewObject)
			if end > 0 {
				return start, start + end, true
			}
		}
		pos = pos + idx + 1
	}
}

func findMainRowRange(code []byte, pool *stringPool, tbl byte, id int, idPush []byte) (int, int, bool) {
	idPair := pool.pushes("id", strconv.Itoa(id))
	if idPair == nil {
		return 0, 0, false
	}
	prefix := append(bytes.Clone(idPush), idPair...)
	pos := 0
	for {
		idx := bytes.Index(code[pos:], prefix)
		if idx < 0 {
			return 0, 0, false
		}
		hit := pos + idx
		frame := code[max(0, hit-16):hit]
		if bytes.Contains(frame, []byte{opPushByte, tbl, opGetProperty}) {
			start := hit + len(idPush)
			end := bytes.IndexByte(code[start:min(start+1600, len(code))], opNewObject)
			if end > 0 {
				return start, start + end, true
			}
		}
		pos = hit + 1
	}
}

func spliceFieldInRange(code []byte, pool *stringPool, start, end int, key, oldVal, newVal string) (splice, bool, bool) {
	window := code[start:end]
	after := pool.pushes(key, newVal)
	if after != nil && bytes.Count(window, after) == 1 {
		return splice{}, true, true
	}
	before := pool.pushes(key, oldVal)
	if before != nil && bytes.Count(window, before) == 1 {
		off := bytes.Index(window, before)
		return splice{
			at:     start + off,
			remove: len(before),
			insert: pool.pushAll(key, newVal),
		}, true, false
	}
	return splice{}, false, false
}

func patchChFieldsText(body []byte) ([]byte, error) {
	return editTables(body, func(pool *stringPool, code []byte) ([]splice, bool, error) {
		if pool.pushes("description") == nil {
			return nil, true, nil
		}
		var edits []splice
		matched := 0
		total := 0
		for _, e := range fix52Entries {
			if e.FlashTarget != "chfields" {
				continue
			}
			total++
			tbl := fix52TableNums[e.Table]
			key := fix52AttrNames[e.Field]
			idPush := pool.pushID(e.ID)
			if idPush == nil {
				return nil, false, fmt.Errorf("chfields %s.%d id push not found", e.Table, e.ID)
			}
			start, end, ok := findChFieldRowRange(code, tbl, idPush)
			if !ok {
				return nil, false, fmt.Errorf("chfields row %s.%d not found", e.Table, e.ID)
			}
			sp, found, already := spliceFieldInRange(code, pool, start, end, key, e.OldFlash, e.NewFlash)
			if !found {
				return nil, false, fmt.Errorf("chfields %s.%d.%s value mismatch", e.Table, e.ID, key)
			}
			matched++
			if !already {
				edits = append(edits, sp)
			}
		}
		if matched != total {
			return nil, false, fmt.Errorf("chfields matched %d of %d", matched, total)
		}
		return edits, true, nil
	})
}

func patchMainText(body []byte) ([]byte, error) {
	return editTables(body, func(pool *stringPool, code []byte) ([]splice, bool, error) {
		var edits []splice
		foundAny := false
		matched := 0
		total := 0
		for _, e := range fix52Entries {
			if e.FlashTarget != "main" {
				continue
			}
			total++
			tbl := fix52TableNums[e.Table]
			key := fix52AttrNames[e.Field]
			idPush := pool.pushID(e.ID)
			if idPush == nil {
				continue
			}
			start, end, ok := findMainRowRange(code, pool, tbl, e.ID, idPush)
			if !ok {
				continue
			}
			foundAny = true
			sp, found, already := spliceFieldInRange(code, pool, start, end, key, e.OldFlash, e.NewFlash)
			if !found {
				return nil, false, fmt.Errorf("main %s.%d.%s value mismatch", e.Table, e.ID, key)
			}
			matched++
			if !already {
				edits = append(edits, sp)
			}
		}
		if !foundAny {
			return nil, false, nil
		}
		if matched != total {
			return nil, false, fmt.Errorf("main matched %d of %d", matched, total)
		}
		return edits, true, nil
	})
}
