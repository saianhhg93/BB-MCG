// The integer and string constants of one code tag. New strings go to the end, so no index moves.
package clientdata

import (
	"bytes"
	"encoding/binary"
	"errors"
)

type pool struct {
	countAt    int
	start, end int
	ints       []int64
	values     []string
	index      map[string]int
	added      int
}

func readPool(code []byte) (*pool, error) {
	broken := errors.New("broken constant pool")
	if len(code) < 8 {
		return nil, broken
	}
	nameEnd := bytes.IndexByte(code[4:], 0)
	if nameEnd < 0 {
		return nil, broken
	}
	at, failed := 4+nameEnd+1+4, false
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
	p := &pool{ints: []int64{0}, values: []string{""}, index: map[string]int{}}
	for count := next(); count > 1 && !failed; count-- {
		p.ints = append(p.ints, int64(int32(uint32(next()))))
	}
	for count := next(); count > 1 && !failed; count-- {
		next()
	}
	at += 8 * max(next()-1, 0)
	p.countAt = at
	count := next()
	p.start = at
	for ; count > 1 && !failed; count-- {
		length := next()
		if failed || length < 0 || length > len(code)-at {
			return nil, broken
		}
		p.values = append(p.values, string(code[at:at+length]))
		at += length
	}
	if failed {
		return nil, broken
	}
	p.end = at
	for i := len(p.values) - 1; i > 0; i-- {
		p.index[p.values[i]] = i
	}
	return p, nil
}

func (p *pool) push(text string) []byte {
	at, ok := p.index[text]
	if !ok {
		at = len(p.values)
		p.values, p.index[text] = append(p.values, text), at
		p.added++
	}
	return binary.AppendUvarint([]byte{opPushString}, uint64(at))
}

func (p *pool) withAdded(code []byte) []byte {
	out := bytes.Clone(code[:p.countAt])
	out = binary.AppendUvarint(out, uint64(len(p.values)))
	out = append(out, code[p.start:p.end]...)
	for _, value := range p.values[len(p.values)-p.added:] {
		out = binary.AppendUvarint(out, uint64(len(value)))
		out = append(out, value...)
	}
	return append(out, code[p.end:]...)
}
