// Adds our own code to the Flash client as one more code tag, named extensionName. The tag is not lazy, so its class starts by itself and no
// byte of the original code changes; taking the tag out gives the original file content back.
package clientdata

import (
	"bytes"
	"encoding/binary"
	"errors"
	"slices"
)

const extensionName = "mcg-ext\x00"

var errNoExtension = errors.New("the file has no extension tag")

func (f *Flash) extension() int {
	return slices.IndexFunc(f.tags, func(t tag) bool {
		return bytes.HasPrefix(f.body[t.start+4:], []byte(extensionName))
	})
}

func (f *Flash) SetExtension(abc []byte) (bool, error) {
	var block []byte
	if len(abc) > 0 {
		content := append(append(make([]byte, 4), extensionName...), abc...)
		block = binary.LittleEndian.AppendUint16(nil, tagDoABC<<6|longTagMarker)
		block = append(binary.LittleEndian.AppendUint32(block, uint32(len(content))), content...)
	}
	last := f.tags[len(f.tags)-1]
	from := last.start + last.length
	to := from
	if i := f.extension(); i >= 0 {
		from, to = f.tags[i].start-6, f.tags[i].start+f.tags[i].length
	}
	if bytes.Equal(f.body[from:to], block) {
		return false, nil
	}
	f.body = bytes.Join([][]byte{f.body[:from], block, f.body[to:]}, nil)
	f.dirty = true
	return true, f.index()
}

func ExtensionCode(file []byte) ([]byte, error) {
	at := bytes.Index(file, []byte(extensionName))
	if at < 10 {
		return nil, errNoExtension
	}
	size := int(binary.LittleEndian.Uint32(file[at-8:])) - 4 - len(extensionName)
	start := at + len(extensionName)
	if size <= 0 || start+size > len(file) {
		return nil, errNoExtension
	}
	return bytes.Clone(file[start : start+size]), nil
}
