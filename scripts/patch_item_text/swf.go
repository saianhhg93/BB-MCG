// Reads and writes zlib-compressed SWF files, and patches the two that hold client texts.
//
// The main file is stored with every byte XORed with (position % 3), positions counted from 1, as DisplayLoader reads
// it. A mount name there is one pushstring operand. The new name must already be in the constant pool, so only that
// operand changes and no length or jump moves; other objects that share the old name keep it.
package main

import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"strconv"
)

const (
	swfHeaderSize = 8
	tagDoABC      = 82
	longTagMarker = 0x3f
	opPushString  = 0x2c
)

type abcTag struct{ start, length int }

func maskMainFile(data []byte) []byte {
	out := make([]byte, len(data))
	for i, b := range data {
		out[i] = b ^ byte((i+1)%3)
	}
	return out
}

func patchTextSWF(file []byte) ([]byte, error) {
	body, err := unpackSWF(file)
	if err != nil {
		return nil, err
	}
	tags, err := abcTags(body)
	if err != nil {
		return nil, err
	}
	if len(tags) != 1 {
		return nil, fmt.Errorf("%d code tags, want 1", len(tags))
	}
	tag := tags[0]
	code := body[tag.start : tag.start+tag.length]
	pool, err := readStringPool(code)
	if err != nil {
		return nil, err
	}
	originalBody := bytes.Clone(body)
	next, err := pool.replace(code, phrases)
	if err != nil {
		return nil, err
	}
	if !bytes.Equal(next, code) {
		body = bytes.Join([][]byte{body[:tag.start], next, body[tag.start+tag.length:]}, nil)
		binary.LittleEndian.PutUint32(body[tag.start-4:], uint32(len(next)))
	}
	if body, err = patchRuneBagDescriptions(body); err != nil {
		return nil, err
	}
	if body, err = patchChFieldsText(body); err != nil {
		return nil, err
	}
	if bytes.Equal(body, originalBody) {
		return file, nil
	}
	return packSWF(file[3], body)
}

func patchMainSWF(stored, skillXML []byte) ([]byte, error) {
	file := maskMainFile(stored)
	body, err := unpackSWF(file)
	if err != nil {
		return nil, err
	}
	original := bytes.Clone(body)
	if body, err = patchMarkCode(body); err != nil {
		return nil, err
	}
	if skillXML != nil {
		if body, err = addSkillRows(body, skillXML); err != nil {
			return nil, err
		}
		if body, err = setHandbookSkill(body); err != nil {
			return nil, err
		}
		if body, err = patchRuneBagNames(body); err != nil {
			return nil, err
		}
		if body, err = patchMainText(body); err != nil {
			return nil, err
		}
	}
	tags, err := abcTags(body)
	if err != nil {
		return nil, err
	}
	for _, name := range mountNames {
		found := false
		for _, tag := range tags {
			ok, err := renameMount(body[tag.start:tag.start+tag.length], name)
			if err != nil {
				return nil, fmt.Errorf("mount %d: %w", name.id, err)
			}
			found = found || ok
		}
		if !found {
			return nil, fmt.Errorf("mount %d not found", name.id)
		}
	}
	if bytes.Equal(body, original) {
		return stored, nil
	}
	packed, err := packSWF(file[3], body)
	if err != nil {
		return nil, err
	}
	return maskMainFile(packed), nil
}

func renameMount(code []byte, name mountName) (bool, error) {
	pool, err := readStringPool(code)
	if err != nil {
		return false, err
	}
	before := pool.pushes("id", strconv.Itoa(name.id), "name", name.old, "description", "", "type", "1", "gold")
	after := pool.pushes("id", strconv.Itoa(name.id), "name", name.new, "description", "", "type", "1", "gold")
	if after != nil && bytes.Count(code, after) == 1 {
		return true, nil
	}
	if before == nil || bytes.Count(code, before) == 0 {
		return false, nil
	}
	if after == nil || len(after) != len(before) || bytes.Count(code, before) != 1 {
		return false, errors.New("the name cannot be replaced in place")
	}
	copy(code[bytes.Index(code, before):], after)
	return true, nil
}

func unpackSWF(file []byte) ([]byte, error) {
	if len(file) < swfHeaderSize || string(file[:3]) != "CWS" {
		return nil, errors.New("not a zlib-compressed SWF")
	}
	reader, err := zlib.NewReader(bytes.NewReader(file[swfHeaderSize:]))
	if err != nil {
		return nil, err
	}
	defer reader.Close()
	body, err := io.ReadAll(reader)
	if err != nil {
		return nil, err
	}
	if int(binary.LittleEndian.Uint32(file[4:8])) != len(body)+swfHeaderSize {
		return nil, errors.New("file length does not match the header")
	}
	return body, nil
}

func packSWF(version byte, body []byte) ([]byte, error) {
	var out bytes.Buffer
	out.WriteString("CWS")
	out.WriteByte(version)
	_ = binary.Write(&out, binary.LittleEndian, uint32(len(body)+swfHeaderSize))
	writer, err := zlib.NewWriterLevel(&out, zlib.BestCompression)
	if err != nil {
		return nil, err
	}
	if _, err := writer.Write(body); err != nil {
		return nil, err
	}
	if err := writer.Close(); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

func abcTags(body []byte) ([]abcTag, error) {
	var tags []abcTag
	at := (5+4*int(body[0]>>3)+7)/8 + 4
	for at+2 <= len(body) {
		header := binary.LittleEndian.Uint16(body[at:])
		at += 2
		length := int(header & longTagMarker)
		if length == longTagMarker && at+4 <= len(body) {
			length = int(binary.LittleEndian.Uint32(body[at:]))
			at += 4
			if header>>6 == tagDoABC {
				tags = append(tags, abcTag{at, length})
			}
		}
		at += length
	}
	if at != len(body) || len(tags) == 0 {
		return nil, errors.New("broken tag list or no code tag")
	}
	return tags, nil
}
