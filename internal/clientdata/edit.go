// Changes rows of the Flash tables and adds new ones. The table code has no jumps, so only the code length of the method and the length of
// the code tag have to follow.
package clientdata

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"slices"
)

const (
	opReturnVoid = 0x47
	maxFlashID   = 32767
)

var methodStart = []byte{0xd0, 0x30}

type splice struct {
	at, remove int
	insert     []byte
}

type FlashEdit struct {
	Row    Row
	NewID  int
	Values map[string]string
}

func (f *Flash) Apply(edits []FlashEdit) error {
	f.dirty = f.dirty || len(edits) > 0
	perTag := map[int][]splice{}
	for _, edit := range edits {
		s, err := f.spliceOf(edit)
		if err != nil {
			return err
		}
		perTag[edit.Row.tag] = append(perTag[edit.Row.tag], s)
	}
	for i := len(f.tags) - 1; i >= 0; i-- {
		if len(perTag[i]) == 0 {
			continue
		}
		code, err := spliceAll(f.code(i), f.pools[i].end, perTag[i])
		if err != nil {
			return err
		}
		code = f.pools[i].withAdded(code)
		t := f.tags[i]
		f.body = bytes.Join([][]byte{f.body[:t.start], code, f.body[t.start+t.length:]}, nil)
		binary.LittleEndian.PutUint32(f.body[t.start-4:], uint32(len(code)))
	}
	return f.index()
}

func (f *Flash) spliceOf(edit FlashEdit) (splice, error) {
	row, code, pool := edit.Row, f.code(edit.Row.tag), f.pools[edit.Row.tag]
	var pushes []byte
	for _, key := range row.Keys {
		value, ok := edit.Values[key]
		if !ok {
			value = row.Values[key]
		}
		pushes = append(append(pushes, pool.push(key)...), pool.push(value)...)
	}
	tail := bytes.LastIndex(code[row.pairs:row.end], binary.AppendUvarint([]byte{opNewObject}, uint64(len(row.Keys))))
	if tail < 0 {
		return splice{}, fmt.Errorf("row %d has no end", row.ID)
	}
	tail += row.pairs
	if edit.NewID == 0 {
		return splice{at: row.pairs, remove: tail - row.pairs, insert: pushes}, nil
	}
	if edit.NewID < 0 || edit.NewID > maxFlashID {
		return splice{}, fmt.Errorf("id %d does not fit into the Flash table", edit.NewID)
	}
	head := bytes.IndexByte(code[row.frame:row.pairs], opGetProperty)
	_, size := binary.Uvarint(code[row.frame+head+1:])
	out := bytes.Clone(code[row.frame : row.frame+head+1+size])
	out = binary.AppendUvarint(append(out, opPushShort), uint64(edit.NewID))
	out = append(append(out, pushes...), code[tail:row.end]...)
	return splice{at: row.end, insert: out}, nil
}

func spliceAll(code []byte, from int, list []splice) ([]byte, error) {
	slices.SortStableFunc(list, func(a, b splice) int { return b.at - a.at })
	for len(list) > 0 {
		lengthAt, size, length, err := methodAround(code, from, list[0].at)
		if err != nil {
			return nil, err
		}
		body, grown := lengthAt+size, 0
		parts, last := [][]byte{}, len(code)
		for len(list) > 0 && list[0].at >= body {
			s := list[0]
			parts = append(parts, code[s.at+s.remove:last], s.insert)
			grown += len(s.insert) - s.remove
			last, list = s.at, list[1:]
		}
		parts = append(parts, code[body:last], binary.AppendUvarint(nil, uint64(length+grown)), code[:lengthAt])
		slices.Reverse(parts)
		code = bytes.Join(parts, nil)
	}
	return code, nil
}

func methodAround(code []byte, from, target int) (lengthAt, size, length int, err error) {
	found := 0
	for at := from; at < target; {
		hit := bytes.Index(code[at:target], methodStart)
		if hit < 0 {
			break
		}
		start := at + hit
		at = start + 1
		for used := 1; used <= 4; used++ {
			value, n := binary.Uvarint(code[start-used : start])
			end := start + int(value)
			if n != used || int(value) > len(code) || end >= len(code) || end <= target || code[end-1] != opReturnVoid || code[end] != 0 {
				continue
			}
			if used > 1 || code[start-used] < 0x80 {
				lengthAt, size, length = start-used, used, int(value)
				found++
			}
		}
	}
	if found != 1 {
		return 0, 0, 0, errors.Join(err, fmt.Errorf("%d methods could hold the row, want 1", found))
	}
	return lengthAt, size, length, nil
}
