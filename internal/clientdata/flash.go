// Package clientdata reads and changes the data tables that ship inside the game clients.
//
// The Flash client keeps every table in straight code without jumps. One row is: push the table, push the row id, push every key and value as
// strings, newobject, setproperty. The main file is stored with every byte XORed with (position % 3), positions counted from 1.
package clientdata

import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"errors"
	"io"
)

const (
	opPushByte    = 0x24
	opPushShort   = 0x25
	opPushString  = 0x2c
	opPushInt     = 0x2d
	opNewObject   = 0x55
	opGetLex      = 0x60
	opSetProperty = 0x61
	opGetProperty = 0x66

	swfHeaderSize = 8
	tagDoABC      = 82
	longTagMarker = 0x3f
)

type tag struct{ start, length int }

type Row struct {
	Table, ID int
	Keys      []string
	Values    map[string]string
	tag       int
	frame     int
	pairs     int
	end       int
}

type Flash struct {
	body   []byte
	tags   []tag
	pools  []*pool
	masked bool
	dirty  bool
	sign   byte
}

func mask(data []byte) []byte {
	out := make([]byte, len(data))
	for i, b := range data {
		out[i] = b ^ byte((i+1)%3)
	}
	return out
}

func OpenFlash(file []byte) (*Flash, error) {
	f := &Flash{}
	if len(file) > swfHeaderSize && string(file[:3]) != "CWS" {
		file, f.masked = mask(file), true
	}
	if len(file) < swfHeaderSize || string(file[:3]) != "CWS" {
		return nil, errors.New("not a zlib-compressed SWF")
	}
	f.sign = file[3]
	reader, err := zlib.NewReader(bytes.NewReader(file[swfHeaderSize:]))
	if err != nil {
		return nil, err
	}
	defer reader.Close()
	if f.body, err = io.ReadAll(reader); err != nil {
		return nil, err
	}
	return f, f.index()
}

func (f *Flash) index() error {
	f.tags, f.pools = nil, nil
	at := (5+4*int(f.body[0]>>3)+7)/8 + 4
	for at+2 <= len(f.body) {
		header := binary.LittleEndian.Uint16(f.body[at:])
		at += 2
		length := int(header & longTagMarker)
		if length == longTagMarker && at+4 <= len(f.body) {
			length = int(binary.LittleEndian.Uint32(f.body[at:]))
			at += 4
			if header>>6 == tagDoABC && at+length <= len(f.body) {
				p, err := readPool(f.body[at : at+length])
				if err != nil {
					return err
				}
				f.tags, f.pools = append(f.tags, tag{at, length}), append(f.pools, p)
			}
		}
		at += length
	}
	if at != len(f.body) || len(f.tags) == 0 {
		return errors.New("broken tag list or no code tag")
	}
	return nil
}

func (f *Flash) Changed() bool { return f.dirty }

func (f *Flash) Body() []byte { return bytes.Clone(f.body) }

func (f *Flash) code(i int) []byte { return f.body[f.tags[i].start : f.tags[i].start+f.tags[i].length] }

func (f *Flash) Bytes() ([]byte, error) {
	var out bytes.Buffer
	out.WriteString("CWS")
	out.WriteByte(f.sign)
	_ = binary.Write(&out, binary.LittleEndian, uint32(len(f.body)+swfHeaderSize))
	writer, err := zlib.NewWriterLevel(&out, zlib.BestCompression)
	if err != nil {
		return nil, err
	}
	if _, err = writer.Write(f.body); err != nil {
		return nil, err
	}
	if err = writer.Close(); err != nil {
		return nil, err
	}
	if f.masked {
		return mask(out.Bytes()), nil
	}
	return out.Bytes(), nil
}

func (f *Flash) Rows(table int) []Row {
	var rows []Row
	for i := range f.tags {
		code, pool := f.code(i), f.pools[i]
		needle := []byte{opPushByte, byte(table), opGetProperty}
		for at := pool.end; ; {
			hit := bytes.Index(code[at:], needle)
			if hit < 0 {
				break
			}
			hit += at
			at = hit + 1
			if row, ok := readRow(code, pool, hit); ok {
				row.Table, row.tag = table, i
				rows = append(rows, row)
				at = row.end
			}
		}
	}
	return rows
}

func readRow(code []byte, p *pool, hit int) (Row, bool) {
	row := Row{frame: -1, Values: map[string]string{}}
	for back := 2; back <= 6 && hit-back >= 0; back++ {
		if _, size := binary.Uvarint(code[hit-back+1:]); code[hit-back] == opGetLex && size == back-1 {
			row.frame = hit - back
			break
		}
	}
	at := hit + 3
	_, size := binary.Uvarint(code[at:])
	if row.frame < 0 || size <= 0 {
		return row, false
	}
	at += size
	switch code[at] {
	case opPushByte:
		row.ID, at = int(int8(code[at+1])), at+2
	case opPushShort, opPushInt:
		value, used := binary.Uvarint(code[at+1:])
		row.ID = int(value)
		if code[at] == opPushInt {
			if int(value) >= len(p.ints) {
				return row, false
			}
			row.ID = int(p.ints[value])
		}
		at += 1 + used
	default:
		return row, false
	}
	row.pairs = at
	var texts []string
	for at < len(code) && code[at] == opPushString {
		index, used := binary.Uvarint(code[at+1:])
		if used <= 0 || int(index) >= len(p.values) {
			return row, false
		}
		texts = append(texts, p.values[index])
		at += 1 + used
	}
	if len(texts) == 0 || len(texts)%2 != 0 || at >= len(code) || code[at] != opNewObject {
		return row, false
	}
	count, used := binary.Uvarint(code[at+1:])
	at += 1 + used
	if int(count) != len(texts)/2 || at >= len(code) || code[at] != opSetProperty {
		return row, false
	}
	_, used = binary.Uvarint(code[at+1:])
	row.end = at + 1 + used
	for i := 0; i < len(texts); i += 2 {
		row.Keys = append(row.Keys, texts[i])
		row.Values[texts[i]] = texts[i+1]
	}
	return row, true
}
