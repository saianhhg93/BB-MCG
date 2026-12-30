// The H5 client keeps one XML file per table, one row per line. index.xml holds the size and the version of each file; the version is the
// first 12 hex digits of its SHA-256, and a changed version makes the browser fetch the file again.
package clientdata

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"html"
	"regexp"
	"strconv"
	"strings"
)

var (
	xmlRow       = regexp.MustCompile(`(?m)^<r id="(\d+)" ([^\n]*?)/>\r?$`)
	xmlAttribute = regexp.MustCompile(`(\w+)="([^"]*)"`)
	tableHead    = regexp.MustCompile(`(<table [^>]*rows=")\d+`)
	indexVersion = regexp.MustCompile(`<gamedata version="[0-9a-f]+"`)
	xmlEscape    = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;", "\r", "&#13;", "\n", "&#10;")
)

type XMLTable struct {
	lines []string
	at    map[int]int
	last  int
}

func OpenXML(content []byte) (*XMLTable, error) {
	t := &XMLTable{lines: strings.Split(string(content), "\n"), at: map[int]int{}, last: -1}
	for i, line := range t.lines {
		if m := xmlRow.FindStringSubmatch(line); m != nil {
			id, _ := strconv.Atoi(m[1])
			t.at[id], t.last = i, i
		}
	}
	if t.last < 0 {
		return nil, fmt.Errorf("no rows")
	}
	return t, nil
}

func (t *XMLTable) Row(id int) (keys []string, values map[string]string, ok bool) {
	i, ok := t.at[id]
	if !ok {
		return nil, nil, false
	}
	values = map[string]string{}
	for _, m := range xmlAttribute.FindAllStringSubmatch(t.lines[i], -1) {
		keys = append(keys, m[1])
		values[m[1]] = html.UnescapeString(m[2])
	}
	return keys, values, true
}

func (t *XMLTable) LastID() int {
	id, _ := strconv.Atoi(xmlRow.FindStringSubmatch(t.lines[t.last])[1])
	return id
}

func (t *XMLTable) Set(id int, keys []string, values map[string]string) {
	var out strings.Builder
	out.WriteString("<r")
	for _, key := range keys {
		fmt.Fprintf(&out, ` %s="%s"`, key, xmlEscape.Replace(values[key]))
	}
	out.WriteString("/>")
	if i, ok := t.at[id]; ok {
		if strings.HasSuffix(t.lines[i], "\r") {
			out.WriteString("\r")
		}
		t.lines[i] = out.String()
		return
	}
	t.last++
	t.lines = append(t.lines[:t.last], append([]string{out.String()}, t.lines[t.last:]...)...)
	t.at[id] = t.last
}

func (t *XMLTable) Bytes() []byte {
	content := []byte(strings.Join(t.lines, "\n"))
	return tableHead.ReplaceAll(content, []byte(fmt.Sprintf("${1}%d", len(t.at))))
}

func (t *XMLTable) Count() int { return len(t.at) }

func UpdateIndex(index []byte, name string, rows int, content []byte) ([]byte, error) {
	pattern := regexp.MustCompile(`(name="` + name + `" )rows="\d+" bytes="\d+" v="[0-9a-f]+"`)
	if !pattern.Match(index) || !indexVersion.Match(index) {
		return nil, fmt.Errorf("index.xml has no table %s", name)
	}
	next := pattern.ReplaceAll(index, []byte(fmt.Sprintf(`${1}rows="%d" bytes="%d" v="%s"`, rows, len(content), shortHash(content))))
	if bytes.Equal(next, index) {
		return index, nil
	}
	return indexVersion.ReplaceAll(next, []byte(`<gamedata version="`+shortHash(next)+`"`)), nil
}

func shortHash(content []byte) string {
	sum := sha256.Sum256(content)
	return hex.EncodeToString(sum[:])[:12]
}
