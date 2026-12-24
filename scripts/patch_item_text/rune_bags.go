// Patches the four rune bag names in the main Flash SWF and their descriptions in ChFields.swf strictly by item ID.
package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"strconv"
)

type runeBagRename struct {
	id      int
	oldName string
	newName string
	oldDesc string
	newDesc string
}

var runeBagRenames = []runeBagRename{
	{
		id:      5187,
		oldName: "Túi Quà Phù Văn Tăng Sát Thương MP Tím",
		newName: "Túi Quà Phù Văn Giảm STVL Tím",
		oldDesc: "Mở nhận 1  Phù Văn Tăng Sát Thương MP Tím",
		newDesc: "Mở nhận 1  Phù Văn Giảm STVL Tím",
	},
	{
		id:      5188,
		oldName: "Túi Quà Phù Văn Giảm Sát Thương VL Tím",
		newName: "Túi Quà Phù Văn Tăng STMP Tím",
		oldDesc: "Mở nhận 1  Phù Văn Giảm Sát Thương VL Tím",
		newDesc: "Mở nhận 1  Phù Văn Tăng STMP Tím",
	},
	{
		id:      5193,
		oldName: "Túi Quà Phù Văn Tăng Sát Thương MP Tím (Pet)",
		newName: "Túi Quà Phù Văn Giảm STVL Tím (Pet)",
		oldDesc: "Mở nhận 1  Phù Văn Tăng Sát Thương MP Tím (Pet)",
		newDesc: "Mở nhận 1  Phù Văn Giảm STVL Tím (Pet)",
	},
	{
		id:      5194,
		oldName: "Túi Quà Phù Văn Giảm Sát Thương VL Tím (Pet)",
		newName: "Túi Quà Phù Văn Tăng STMP Tím (Pet)",
		oldDesc: "Mở nhận 1  Phù Văn Giảm Sát Thương VL Tím (Pet)",
		newDesc: "Mở nhận 1  Phù Văn Tăng STMP Tím (Pet)",
	},
}

func patchRuneBagNames(body []byte) ([]byte, error) {
	return editTables(body, func(pool *stringPool, code []byte) ([]splice, bool, error) {
		var edits []splice
		foundAny := false
		matched := 0
		for _, entry := range runeBagRenames {
			after := pool.pushes("id", strconv.Itoa(entry.id), "name", entry.newName)
			before := pool.pushes("id", strconv.Itoa(entry.id), "name", entry.oldName)
			if after != nil && bytes.Count(code, after) == 1 {
				foundAny = true
				matched++
				continue
			}
			if before == nil || bytes.Count(code, before) == 0 {
				marker := pool.pushes("id", strconv.Itoa(entry.id), "name")
				if marker != nil && bytes.Count(code, marker) > 0 {
					return nil, false, fmt.Errorf("rune bag %d has unexpected name", entry.id)
				}
				continue
			}
			if bytes.Count(code, before) != 1 {
				return nil, false, fmt.Errorf("rune bag %d matched %d rows, want 1", entry.id, bytes.Count(code, before))
			}
			foundAny = true
			matched++
			at := bytes.Index(code, before)
			replacement := pool.pushAll("id", strconv.Itoa(entry.id), "name", entry.newName)
			edits = append(edits, splice{at: at, remove: len(before), insert: replacement})
		}
		if !foundAny {
			return nil, false, nil
		}
		if matched != len(runeBagRenames) {
			return nil, false, fmt.Errorf("matched %d rune bag names, want %d", matched, len(runeBagRenames))
		}
		return edits, true, nil
	})
}

func (p *stringPool) pushIntOrShort(id int) []byte {
	return binary.AppendUvarint([]byte{opPushShort}, uint64(id))
}

func patchRuneBagDescriptions(body []byte) ([]byte, error) {
	return editTables(body, func(pool *stringPool, code []byte) ([]splice, bool, error) {
		if pool.pushes("description") == nil {
			return nil, true, nil
		}
		var edits []splice
		matched := 0
		for _, entry := range runeBagRenames {
			idPush := pool.pushIntOrShort(entry.id)
			afterName := pool.pushes("description", entry.newDesc)
			beforeName := pool.pushes("description", entry.oldDesc)
			var afterSeq, beforeSeq []byte
			if afterName != nil {
				afterSeq = append(bytes.Clone(idPush), afterName...)
			}
			if beforeName != nil {
				beforeSeq = append(bytes.Clone(idPush), beforeName...)
			}
			if len(afterSeq) > 0 && bytes.Count(code, afterSeq) == 1 {
				matched++
				continue
			}
			if len(beforeSeq) == 0 || bytes.Count(code, beforeSeq) == 0 {
				markerName := pool.pushes("description")
				if markerName != nil {
					marker := append(bytes.Clone(idPush), markerName...)
					if bytes.Count(code, marker) > 0 {
						return nil, false, fmt.Errorf("rune bag %d description has unexpected text", entry.id)
					}
				}
				return nil, false, fmt.Errorf("rune bag %d description not found", entry.id)
			}
			if bytes.Count(code, beforeSeq) != 1 {
				return nil, false, fmt.Errorf("rune bag %d description matched %d rows", entry.id, bytes.Count(code, beforeSeq))
			}
			matched++
			at := bytes.Index(code, beforeSeq)
			replacement := append(bytes.Clone(idPush), pool.pushAll("description", entry.newDesc)...)
			edits = append(edits, splice{at: at, remove: len(beforeSeq), insert: replacement})
		}
		if matched != len(runeBagRenames) {
			return nil, false, fmt.Errorf("matched %d rune bag descriptions, want %d", matched, len(runeBagRenames))
		}
		return edits, true, nil
	})
}
