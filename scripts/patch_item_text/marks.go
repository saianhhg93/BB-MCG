// Marks of the enhanced pet skills: ◆name◆ is the purple gear version, ★name★ the orange one. The old data wrote them
// with ∮ and ㄨ, sometimes with spaces inside. A "colour|ㄨ|ㄨ" string is the frame of a player title and is kept.
package main

import (
	"bytes"
	"encoding/binary"
	"regexp"
	"strings"
)

const oldMarks = "∮ㄨ"

var (
	markReplacer   = strings.NewReplacer("∮", "◆", "ㄨ", "★")
	spaceAfterMark = regexp.MustCompile(`([◆★])[ \x{3000}]+`)
	spaceToMark    = regexp.MustCompile(`[ \x{3000}]+([◆★])`)
	xmlName        = regexp.MustCompile(` name="[^"]*[∮ㄨ][^"]*"`)
)

func markText(text string) string {
	if !strings.ContainsAny(text, oldMarks) || strings.Contains(text, "|") {
		return text
	}
	text = markReplacer.Replace(text)
	if strings.Contains(text, ",") {
		return text
	}
	return spaceToMark.ReplaceAllString(spaceAfterMark.ReplaceAllString(text, "$1"), "$1")
}

func patchMarkXML(content []byte) ([]byte, error) {
	return xmlName.ReplaceAllFunc(content, func(attribute []byte) []byte {
		value := strings.TrimSuffix(strings.TrimPrefix(string(attribute), ` name="`), `"`)
		return []byte(` name="` + markText(value) + `"`)
	}), nil
}

func patchMarkCode(body []byte) ([]byte, error) {
	tags, err := abcTags(body)
	if err != nil {
		return nil, err
	}
	for i := len(tags) - 1; i >= 0; i-- {
		tag := tags[i]
		code := body[tag.start : tag.start+tag.length]
		pool, err := readStringPool(code)
		if err != nil {
			return nil, err
		}
		next := pool.rewrite(code, markText)
		if bytes.Equal(next, code) {
			continue
		}
		body = bytes.Join([][]byte{body[:tag.start], next, body[tag.start+tag.length:]}, nil)
		binary.LittleEndian.PutUint32(body[tag.start-4:], uint32(len(next)))
	}
	return body, nil
}
