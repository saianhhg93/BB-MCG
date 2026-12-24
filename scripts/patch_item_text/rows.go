// Adds table rows to the main Flash file and changes single values in them.
//
// All tables are filled by one method of straight code without jumps or exception ranges: per row, push the table, push
// the row id, push every key and value, newobject, setproperty. A new row is therefore a copy of a neighbour's frame with
// other operands, placed right after it; only the method's code length and the code tag's length have to follow.
// Values come from the H5 table, so both clients show the same skill. Strings missing from the pool go to its end, which
// moves no index.
package main

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"html"
	"regexp"
	"sort"
	"strconv"
)

const (
	opPushShort   = 0x25
	opNewObject   = 0x55
	opSetProperty = 0x61
	opGetLex      = 0x60
	opGetProperty = 0x66
	opPushByte    = 0x24
	opReturnVoid  = 0x47
)

var (
	addedSkills    = []int{7059, 7060, 7061, 7068, 7069, 7070, 7071, 7072, 7073}
	addedAfter     = 7056
	xmlAttribute   = regexp.MustCompile(` (\w+)="([^"]*)"`)
	flashOverrides = map[string]string{"iconCode": "4140200100547"}
	methodStart    = []byte{0xd0, 0x30}
)

type splice struct {
	at, remove int
	insert     []byte
}

func flashSkillRow(skillXML []byte, id int) ([]string, error) {
	line := regexp.MustCompile(fmt.Sprintf(`<r id="%d" [^>]*>`, id)).Find(skillXML)
	if line == nil {
		return nil, fmt.Errorf("skill %d is not in the H5 table", id)
	}
	var texts []string
	for _, attribute := range xmlAttribute.FindAllSubmatch(line, -1) {
		key, value := string(attribute[1]), html.UnescapeString(string(attribute[2]))
		if own, ok := flashOverrides[key]; ok {
			value = own
		}
		if value == "" && (key == "exStoneSid" || key == "restoreStoneSid") {
			value = "-1"
		}
		texts = append(texts, key, value)
	}
	return texts, nil
}

func addSkillRows(body, skillXML []byte) ([]byte, error) {
	return editTables(body, func(pool *stringPool, code []byte) ([]splice, bool, error) {
		neighbour := pool.pushes("id", strconv.Itoa(addedAfter), "codeName")
		if neighbour == nil || bytes.Count(code, neighbour) != 1 {
			return nil, false, nil
		}
		start := bytes.Index(code, neighbour)
		key := binary.AppendUvarint([]byte{opPushShort}, uint64(addedAfter))
		frame := tableFrame(code[:start-len(key)])
		if frame == nil || !bytes.HasSuffix(code[:start], key) {
			return nil, false, errors.New("unexpected frame before the skill row")
		}
		end, pairs := start, 0
		for end < len(code) && code[end] == opPushString {
			_, size := binary.Uvarint(code[end+1:])
			end += 1 + size
			pairs++
		}
		tail := binary.AppendUvarint([]byte{opNewObject}, uint64(pairs/2))
		if !bytes.HasPrefix(code[end:], append(bytes.Clone(tail), opSetProperty)) {
			return nil, false, errors.New("unexpected frame after the skill row")
		}
		_, size := binary.Uvarint(code[end+len(tail)+1:])
		tail = bytes.Clone(code[end : end+len(tail)+1+size])
		end += len(tail)

		var rows []byte
		for _, id := range addedSkills {
			if present := pool.pushes("id", strconv.Itoa(id), "codeName"); present != nil && bytes.Contains(code, present) {
				continue
			}
			texts, err := flashSkillRow(skillXML, id)
			if err != nil {
				return nil, false, err
			}
			if len(texts) != pairs {
				return nil, false, fmt.Errorf("skill %d has %d values, want %d", id, len(texts)/2, pairs/2)
			}
			rows = append(rows, frame...)
			rows = binary.AppendUvarint(append(rows, opPushShort), uint64(id))
			rows = append(append(rows, pool.pushAll(texts...)...), tail...)
		}
		if len(rows) == 0 {
			return nil, true, nil
		}
		return []splice{{at: end, insert: rows}}, true, nil
	})
}

func setHandbookSkill(body []byte) ([]byte, error) {
	return editTables(body, func(pool *stringPool, code []byte) ([]splice, bool, error) {
		row := pool.pushes("id", strconv.Itoa(handbookSkill.row), "name", handbookSkill.name, "classId")
		if row == nil || bytes.Count(code, row) != 1 {
			return nil, false, nil
		}
		start := bytes.Index(code, row)
		empty := pool.pushes(handbookSkill.key, "", "skillId4")
		done := pool.pushAll(handbookSkill.key, handbookSkill.value, "skillId4")
		limit := min(start+400, len(code))
		if bytes.Contains(code[start:limit], done) {
			return nil, true, nil
		}
		offset := bytes.Index(code[start:limit], empty)
		if empty == nil || offset < 0 {
			return nil, false, errors.New("handbook row already names another skill")
		}
		return []splice{{at: start + offset, remove: len(empty), insert: done}}, true, nil
	})
}

func tableFrame(code []byte) []byte {
	for length := 6; length <= 14 && length <= len(code); length++ {
		frame := code[len(code)-length:]
		if frame[0] != opGetLex {
			continue
		}
		_, name := binary.Uvarint(frame[1:])
		if at := 1 + name; name > 0 && at+3 < length && frame[at] == opPushByte && frame[at+2] == opGetProperty {
			if _, size := binary.Uvarint(frame[at+3:]); size > 0 && at+3+size == length {
				return bytes.Clone(frame)
			}
		}
	}
	return nil
}

func editTables(body []byte, plan func(pool *stringPool, code []byte) ([]splice, bool, error)) ([]byte, error) {
	tags, err := abcTags(body)
	if err != nil {
		return nil, err
	}
	for _, tag := range tags {
		code := body[tag.start : tag.start+tag.length]
		pool, err := readStringPool(code)
		if err != nil {
			return nil, err
		}
		edits, found, err := plan(pool, code)
		if err != nil {
			return nil, err
		}
		if !found {
			continue
		}
		if len(edits) == 0 {
			return body, nil
		}
		next := bytes.Clone(code)
		sort.Slice(edits, func(i, j int) bool { return edits[i].at > edits[j].at })
		for i, edit := range edits {
			var lengthAt, headerDelta int
			if next, lengthAt, headerDelta, err = spliceMethod(next, pool.end, edit); err != nil {
				return nil, err
			}
			if headerDelta != 0 {
				for j := i + 1; j < len(edits); j++ {
					if lengthAt < edits[j].at {
						edits[j].at += headerDelta
					}
				}
			}
		}
		next = pool.withAdded(next)
		out := bytes.Join([][]byte{body[:tag.start], next, body[tag.start+tag.length:]}, nil)
		binary.LittleEndian.PutUint32(out[tag.start-4:], uint32(len(next)))
		return out, nil
	}
	return nil, errors.New("table row not found in the Flash file")
}

func spliceMethod(code []byte, from int, edit splice) ([]byte, int, int, error) {
	lengthAt, size, length, matches := 0, 0, 0, 0
	for at := from; at < edit.at; at++ {
		value, used := binary.Uvarint(code[at:min(at+5, len(code))])
		if used <= 0 || !bytes.HasPrefix(code[at+used:], methodStart) {
			continue
		}
		end := at + used + int(value)
		if int(value) > len(code) || end >= len(code) || end <= edit.at || code[end-1] != opReturnVoid || code[end] != 0 {
			continue
		}
		lengthAt, size, length = at, used, int(value)
		matches++
	}
	if matches != 1 {
		return nil, 0, 0, fmt.Errorf("%d methods could hold the row, want 1", matches)
	}
	grown := binary.AppendUvarint(nil, uint64(length+len(edit.insert)-edit.remove))
	next := bytes.Join([][]byte{
		code[:lengthAt], grown, code[lengthAt+size : edit.at], edit.insert, code[edit.at+edit.remove:],
	}, nil)
	return next, lengthAt, len(grown) - size, nil
}
