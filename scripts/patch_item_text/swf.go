// Replaces strings of the ActionScript constant pool inside a zlib-compressed SWF and repairs the three lengths that
// depend on them: the string length, the DoABC tag length and the file length.
package main

import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"strings"
)

const (
	swfHeaderSize = 8
	tagDoABC      = 82
	longTagMarker = 0x3f
)

func patchSWF(file []byte, edits []textEdit) ([]byte, error) {
	body, err := unpackSWF(file)
	if err != nil {
		return nil, err
	}
	changed := false
	for _, edit := range edits {
		next, err := patchPoolString(body, edit)
		if err != nil {
			return nil, fmt.Errorf("item %d: %w", edit.itemID, err)
		}
		changed = changed || !bytes.Equal(next, body)
		body = next
	}
	if !changed {
		return file, nil
	}
	return packSWF(file[3], body)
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

func patchPoolString(body []byte, edit textEdit) ([]byte, error) {
	start := bytes.Index(body, []byte(edit.anchor))
	if start < 0 || bytes.Count(body, []byte(edit.anchor)) != 1 {
		return nil, errors.New("the description is missing or not unique")
	}
	lengthAt, length, err := lengthBefore(body, start, len(edit.anchor))
	if err != nil {
		return nil, err
	}
	text := string(body[start : start+length])
	replaced, err := applyPhrases(text, edit.phrases)
	if err != nil || replaced == text {
		return body, err
	}
	tagStart, tagLength, err := findABCTag(body, start)
	if err != nil {
		return nil, err
	}
	entry := append(encodeU30(len(replaced)), replaced...)
	out := make([]byte, 0, len(body)+len(entry))
	out = append(out, body[:lengthAt]...)
	out = append(out, entry...)
	out = append(out, body[start+length:]...)
	binary.LittleEndian.PutUint32(out[tagStart-4:], uint32(tagLength+len(out)-len(body)))
	return out, nil
}

func lengthBefore(body []byte, start, minimum int) (int, int, error) {
	for size := 2; size <= 3; size++ {
		at := start - size
		if at < 0 {
			break
		}
		value, used := decodeU30(body[at:start])
		if used == size && value >= minimum && start+value <= len(body) && value < 1<<14 {
			return at, value, nil
		}
	}
	return 0, 0, errors.New("no string length before the description")
}

func findABCTag(body []byte, position int) (int, int, error) {
	at := (5+4*int(body[0]>>3)+7)/8 + 4
	for at+6 <= len(body) {
		header := binary.LittleEndian.Uint16(body[at:])
		at += 2
		length := int(header & longTagMarker)
		long := length == longTagMarker
		if long {
			length = int(binary.LittleEndian.Uint32(body[at:]))
			at += 4
		}
		if position >= at && position < at+length {
			if header>>6 != tagDoABC || !long {
				return 0, 0, fmt.Errorf("the description is in tag %d", header>>6)
			}
			return at, length, nil
		}
		at += length
	}
	return 0, 0, errors.New("no tag holds the description")
}

func applyPhrases(text string, phrases []phrase) (string, error) {
	for _, p := range phrases {
		switch {
		case strings.Contains(text, p.old):
			text = strings.ReplaceAll(text, p.old, p.new)
		case !strings.Contains(text, p.new):
			return "", fmt.Errorf("neither %q nor %q found", p.old, p.new)
		}
	}
	return text, nil
}

func encodeU30(value int) []byte {
	return binary.AppendUvarint(nil, uint64(value))
}

func decodeU30(data []byte) (int, int) {
	value, used := binary.Uvarint(data)
	return int(value), used
}
