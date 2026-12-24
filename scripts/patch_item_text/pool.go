// The string constant pool of one DoABC tag.
package main

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"strings"
)

type stringPool struct {
	countAt    int
	start, end int
	ints       []int64
	values     []string
	added      []string
}

func readStringPool(code []byte) (*stringPool, error) {
	nameEnd := -1
	if len(code) > 4 {
		nameEnd = bytes.IndexByte(code[4:], 0)
	}
	if nameEnd < 0 {
		return nil, errors.New("no code name")
	}
	at := 4 + nameEnd + 1 + 4
	failed := false
	next := func() int {
		if at < 0 || at >= len(code) {
			failed = true
			return 0
		}
		value, used := binary.Uvarint(code[at:])
		if used <= 0 {
			failed = true
			return 0
		}
		at += used
		return int(value)
	}
	ints := []int64{0}
	for count := next(); count > 1 && !failed; count-- {
		if at < 0 || at >= len(code) {
			failed = true
			break
		}
		val, used := binary.Uvarint(code[at:])
		if used <= 0 {
			failed = true
			break
		}
		at += used
		ints = append(ints, int64(int32(val)))
	}
	for count := next(); count > 1 && !failed; count-- {
		next()
	}
	at += 8 * max(next()-1, 0)
	countAt := at
	count := next()
	pool := &stringPool{countAt: countAt, start: at, ints: ints, values: []string{""}}
	for ; count > 1 && !failed; count-- {
		length := next()
		if failed || length > len(code)-at {
			return nil, errors.New("broken string pool")
		}
		pool.values = append(pool.values, string(code[at:at+length]))
		at += length
	}
	if failed {
		return nil, errors.New("broken constant pool")
	}
	pool.end = at
	return pool, nil
}

func (p *stringPool) replace(code []byte, list []phrase) ([]byte, error) {
	all := strings.Join(p.values, "\n")
	if err := checkPhrases(all, list); err != nil {
		return nil, err
	}
	return p.rewrite(code, func(value string) string { return applyPhrases(value, list) }), nil
}

func (p *stringPool) rewrite(code []byte, change func(string) string) []byte {
	out := bytes.Clone(code[:p.start])
	for _, value := range p.values[1:] {
		value = change(value)
		out = binary.AppendUvarint(out, uint64(len(value)))
		out = append(out, value...)
	}
	return append(out, code[p.end:]...)
}

func (p *stringPool) pushes(texts ...string) []byte {
	var out []byte
	for _, text := range texts {
		index := -1
		for i, value := range p.values[1:] {
			if value == text {
				index = i + 1
				break
			}
		}
		if index < 0 {
			return nil
		}
		out = binary.AppendUvarint(append(out, opPushString), uint64(index))
	}
	return out
}

func (p *stringPool) pushID(id int) []byte {
	if id >= 0 && id <= 127 {
		return []byte{opPushByte, byte(id)}
	}
	if id >= 128 && id <= 32767 {
		return binary.AppendUvarint([]byte{opPushShort}, uint64(id))
	}
	for i := 1; i < len(p.ints); i++ {
		if p.ints[i] == int64(id) {
			return binary.AppendUvarint([]byte{0x2d}, uint64(i))
		}
	}
	return nil
}

func (p *stringPool) pushAll(texts ...string) []byte {
	var out []byte
	for _, text := range texts {
		one := p.pushes(text)
		if one == nil {
			p.values = append(p.values, text)
			p.added = append(p.added, text)
			one = p.pushes(text)
		}
		out = append(out, one...)
	}
	return out
}

func (p *stringPool) withAdded(code []byte) []byte {
	out := bytes.Clone(code[:p.countAt])
	out = binary.AppendUvarint(out, uint64(len(p.values)))
	out = append(out, code[p.start:p.end]...)
	for _, value := range p.added {
		out = binary.AppendUvarint(out, uint64(len(value)))
		out = append(out, value...)
	}
	return append(out, code[p.end:]...)
}

func checkPhrases(text string, list []phrase) error {
	for _, p := range list {
		if !strings.Contains(text, p.old) && !strings.Contains(text, p.new) {
			return fmt.Errorf("neither %q nor %q found", p.old, p.new)
		}
	}
	return nil
}

func applyPhrases(text string, list []phrase) string {
	for _, p := range list {
		text = strings.ReplaceAll(text, p.old, p.new)
	}
	return text
}
