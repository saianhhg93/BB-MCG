// The rows added to the main Flash file: a synthetic table shows where they go and that every length follows, and the
// shipped file holds each of them once.
package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"strconv"
	"testing"
)

func rowCode(pool *stringPool, id int, texts ...string) []byte {
	out := []byte{opGetLex, 3, opPushByte, 52, opGetProperty, 4}
	out = binary.AppendUvarint(append(out, opPushShort), uint64(id))
	out = append(append(out, pool.pushAll(append([]string{"id", strconv.Itoa(id)}, texts...)...)...), opNewObject, byte(len(texts)/2+1))
	return append(out, opSetProperty, 4)
}

func method(statements ...[]byte) []byte {
	code := append([]byte{0xd0, 0x30}, bytes.Join(statements, nil)...)
	code = append(code, opReturnVoid)
	return append(append(binary.AppendUvarint([]byte{1, 1, 1, 1, 1}, uint64(len(code))), code...), 0, 0)
}

func TestAddSkillRowsKeepsTheMethodWhole(t *testing.T) {
	xml := ""
	for _, id := range addedSkills {
		xml += fmt.Sprintf(`<r id="%d" codeName="S" name="◆A◆" iconCode="1" exStoneSid=""/>`+"\n", id)
	}
	build := func(added bool) []byte {
		pool := &stringPool{values: []string{""}}
		neighbour := rowCode(pool, addedAfter, "codeName", "S", "name", "old", "iconCode", "1", "exStoneSid", "-1")
		last := rowCode(pool, 40510, "codeName", "S")
		var rows []byte
		if added {
			for _, id := range addedSkills {
				rows = append(rows, rowCode(pool, id, "codeName", "S", "name", "◆A◆", "iconCode", flashOverrides["iconCode"], "exStoneSid", "-1")...)
			}
		}
		body, err := unpackSWF(smallSWF(t, string(method(neighbour, rows, last)), pool.values[1:]...))
		if err != nil {
			t.Fatal(err)
		}
		return body
	}
	got, err := addSkillRows(build(false), []byte(xml))
	if err != nil || !bytes.Equal(got, build(true)) {
		t.Fatalf("rows were not added as a fresh file has them: %v", err)
	}
	if again, err := addSkillRows(got, []byte(xml)); err != nil || !bytes.Equal(again, got) {
		t.Fatalf("second run changed the file: %v", err)
	}
	if _, err := addSkillRows(build(false), nil); err == nil {
		t.Fatal("a skill without an H5 row must be refused")
	}
}
