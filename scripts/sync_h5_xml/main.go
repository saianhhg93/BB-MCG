// Syncs H5 skill, creature_handbook, and creature_skill XML files and .xml.gz archives with FIX_20 DB cleanups.
package main

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"encoding/xml"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

type flexStr string

func (f *flexStr) UnmarshalJSON(data []byte) error {
	trimmed := strings.TrimSpace(string(data))
	if trimmed == "" || trimmed == "null" {
		*f = ""
		return nil
	}
	if strings.HasPrefix(trimmed, `"`) {
		var s string
		if err := json.Unmarshal(data, &s); err != nil {
			return err
		}
		*f = flexStr(s)
		return nil
	}
	*f = flexStr(trimmed)
	return nil
}

type dbSkillRow struct {
	ID              int     `json:"id"`
	CodeName        string  `json:"code_name"`
	Name            string  `json:"name"`
	Kind            int     `json:"kind"`
	Type            int     `json:"type"`
	Level           int     `json:"level"`
	UseEnv          int     `json:"use_env"`
	Price           int     `json:"price"`
	Gold            int     `json:"gold"`
	ExpSkill        int64   `json:"exp_skill"`
	DexSkill        int     `json:"dex_skill"`
	ReqLevel        int     `json:"req_level"`
	ReqClass        flexStr `json:"req_class"`
	CreKind         flexStr `json:"cre_kind"`
	ReqCL           int     `json:"req_c_l"`
	Element         int     `json:"element"`
	Description     flexStr `json:"description"`
	Info            flexStr `json:"info"`
	UseMP           float64 `json:"use_mp"`
	UseHP           float64 `json:"use_hp"`
	UseSP           float64 `json:"use_sp"`
	UseItemType     int     `json:"use_item_type"`
	UseItemID       int     `json:"use_item_id"`
	UseItemNum      int     `json:"use_item_num"`
	IconCode        int64   `json:"icon_code"`
	TargetType      int     `json:"target_type"`
	TargetNum       int     `json:"target_num"`
	AttackNum       int     `json:"attack_num"`
	MultiAttack     int     `json:"multi_attack"`
	AreaAttack      int     `json:"area_attack"`
	BuffID          int     `json:"buff_id"`
	BuffRate        int     `json:"buff_rate"`
	BuffRound       int     `json:"buff_round"`
	ScriptReqL      flexStr `json:"script_req_l"`
	GuildDevMoney   int     `json:"guild_dev_money"`
	GuildDevExp     int     `json:"guild_dev_exp"`
	CostGuildCont   int     `json:"cost_guild_contrib"`
	IsTest          int     `json:"is_test"`
	ExSid1          int     `json:"ex_sid1"`
	ExSid2          int     `json:"ex_sid2"`
	ExSid3          int     `json:"ex_sid3"`
	RestoreSid      int     `json:"restore_sid"`
	ExStoneSid      flexStr `json:"ex_stone_sid"`
	RestoreStoneSid flexStr `json:"restore_stone_sid"`
}

var (
	attrIDPattern       = regexp.MustCompile(`\bid="(\d+)"`)
	attrCIDPattern      = regexp.MustCompile(`\bcid="(\d+)"`)
	attrSIDPattern      = regexp.MustCompile(`\bsid="(\d+)"`)
	attrBuffIDPattern   = regexp.MustCompile(`buffId="[^"]*"`)
	attrIconCodePattern = regexp.MustCompile(`iconCode="[^"]*"`)
	attrRowsPattern     = regexp.MustCompile(`rows="\d+"`)
)

func xmlAttrEscape(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		switch r {
		case '&':
			b.WriteString("&amp;")
		case '"':
			b.WriteString("&quot;")
		case '<':
			b.WriteString("&lt;")
		case '>':
			b.WriteString("&gt;")
		case '\r':
			b.WriteString("&#13;")
		case '\n':
			b.WriteString("&#10;")
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

func formatSkillRow(s dbSkillRow) string {
	return fmt.Sprintf(
		`<r id="%d" codeName="%s" name="%s" kind="%d" type="%d" level="%d" useEnv="%d" price="%d" gold="%d" expSkill="%d" dexSkill="%d" reqLevel="%d" reqClass="%s" creKind="%s" reqCL="%d" element="%d" description="%s" info="%s" useMp="%.3f" useHp="%.3f" useSp="%.3f" useItemType="%d" useItemId="%d" useItemNum="%d" iconCode="%d" targetType="%d" targetNum="%d" attackNum="%d" multiAttack="%d" areaAttack="%d" buffId="%d" buffRate="%d" buffRound="%d" scriptReqL="%s" guildDevMoney="%d" guildDevExp="%d" costGuildContrib="%d" isTest="%d" exSid1="%d" exSid2="%d" exSid3="%d" restoreSid="%d" exStoneSid="%s" restoreStoneSid="%s"/>`,
		s.ID, xmlAttrEscape(s.CodeName), xmlAttrEscape(s.Name),
		s.Kind, s.Type, s.Level, s.UseEnv, s.Price, s.Gold, s.ExpSkill, s.DexSkill,
		s.ReqLevel, xmlAttrEscape(string(s.ReqClass)), xmlAttrEscape(string(s.CreKind)),
		s.ReqCL, s.Element, xmlAttrEscape(string(s.Description)), xmlAttrEscape(string(s.Info)),
		s.UseMP, s.UseHP, s.UseSP,
		s.UseItemType, s.UseItemID, s.UseItemNum, s.IconCode,
		s.TargetType, s.TargetNum, s.AttackNum, s.MultiAttack, s.AreaAttack,
		s.BuffID, s.BuffRate, s.BuffRound, xmlAttrEscape(string(s.ScriptReqL)),
		s.GuildDevMoney, s.GuildDevExp, s.CostGuildCont, s.IsTest,
		s.ExSid1, s.ExSid2, s.ExSid3, s.RestoreSid,
		xmlAttrEscape(string(s.ExStoneSid)), xmlAttrEscape(string(s.RestoreStoneSid)),
	)
}

func extractIntAttr(line string, re *regexp.Regexp) (int, bool) {
	m := re.FindStringSubmatch(line)
	if len(m) < 2 {
		return 0, false
	}
	v, err := strconv.Atoi(m[1])
	return v, err == nil
}

func writeXMLAndGzip(path string, content []byte) error {
	if err := os.WriteFile(path, content, 0644); err != nil {
		return err
	}
	var gzBuf bytes.Buffer
	gw, err := gzip.NewWriterLevel(&gzBuf, gzip.BestCompression)
	if err != nil {
		return err
	}
	if _, err := gw.Write(content); err != nil {
		return err
	}
	if err := gw.Close(); err != nil {
		return err
	}
	return os.WriteFile(path+".gz", gzBuf.Bytes(), 0644)
}

func validateXMLAndGzip(path string, expectedRows int) error {
	xmlData, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	dec := xml.NewDecoder(bytes.NewReader(xmlData))
	rowCount := 0
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return fmt.Errorf("xml decode %s: %w", path, err)
		}
		if se, ok := tok.(xml.StartElement); ok && se.Name.Local == "r" {
			rowCount++
		}
	}
	if rowCount != expectedRows {
		return fmt.Errorf("%s: decoded %d rows, expected %d", path, rowCount, expectedRows)
	}
	gzRaw, err := os.ReadFile(path + ".gz")
	if err != nil {
		return err
	}
	gr, err := gzip.NewReader(bytes.NewReader(gzRaw))
	if err != nil {
		return err
	}
	defer gr.Close()
	unzipped, err := io.ReadAll(gr)
	if err != nil {
		return err
	}
	if !bytes.Equal(xmlData, unzipped) {
		return fmt.Errorf("%s.gz does not match %s byte-for-byte", path, path)
	}
	return nil
}

func syncSkillXML(dataDir string, skills []dbSkillRow) (int, error) {
	path := filepath.Join(dataDir, "skill.xml")
	raw, err := os.ReadFile(path)
	if err != nil {
		return 0, err
	}
	byID := make(map[int]dbSkillRow, len(skills))
	for _, s := range skills {
		byID[s.ID] = s
	}
	missingIDs := []int{3391, 3392, 3427, 3428, 3430, 3431, 3432, 3433, 3434, 3435, 3436, 3437}
	existing := make(map[int]bool)

	lines := strings.Split(strings.ReplaceAll(string(raw), "\r\n", "\n"), "\n")
	type skillEntry struct {
		id   int
		line string
	}
	var prefixLines []string
	var rowEntries []skillEntry
	var suffixLines []string
	inRows := false

	for _, line := range lines {
		if strings.HasPrefix(line, "<r ") {
			inRows = true
			id, ok := extractIntAttr(line, attrIDPattern)
			if !ok {
				return 0, fmt.Errorf("skill.xml row missing id: %s", line)
			}
			existing[id] = true
			if updated, found := byID[id]; found {
				line = attrBuffIDPattern.ReplaceAllString(line, fmt.Sprintf(`buffId="%d"`, updated.BuffID))
				line = attrIconCodePattern.ReplaceAllString(line, fmt.Sprintf(`iconCode="%d"`, updated.IconCode))
			}
			rowEntries = append(rowEntries, skillEntry{id: id, line: line})
		} else if !inRows {
			prefixLines = append(prefixLines, line)
		} else if line != "" || len(suffixLines) == 0 {
			suffixLines = append(suffixLines, line)
		}
	}

	for _, id := range missingIDs {
		if existing[id] {
			continue
		}
		s, ok := byID[id]
		if !ok {
			return 0, fmt.Errorf("missing skill id=%d from DB JSON", id)
		}
		rowEntries = append(rowEntries, skillEntry{id: id, line: formatSkillRow(s)})
	}

	sort.Slice(rowEntries, func(i, j int) bool {
		return rowEntries[i].id < rowEntries[j].id
	})

	for i, l := range prefixLines {
		if strings.HasPrefix(l, "<table ") {
			prefixLines[i] = attrRowsPattern.ReplaceAllString(l, fmt.Sprintf(`rows="%d"`, len(rowEntries)))
		}
	}

	var out bytes.Buffer
	for _, l := range prefixLines {
		out.WriteString(l)
		out.WriteByte('\n')
	}
	for _, e := range rowEntries {
		out.WriteString(e.line)
		out.WriteByte('\n')
	}
	for i, l := range suffixLines {
		out.WriteString(l)
		if i < len(suffixLines)-1 {
			out.WriteByte('\n')
		}
	}

	if err := writeXMLAndGzip(path, out.Bytes()); err != nil {
		return 0, err
	}
	if err := validateXMLAndGzip(path, len(rowEntries)); err != nil {
		return 0, err
	}
	return len(rowEntries), nil
}

func syncCreatureHandbookXML(dataDir string) (int, error) {
	path := filepath.Join(dataDir, "creature_handbook.xml")
	raw, err := os.ReadFile(path)
	if err != nil {
		return 0, err
	}
	lines := strings.Split(strings.ReplaceAll(string(raw), "\r\n", "\n"), "\n")
	rowCount := 0
	for i, line := range lines {
		if strings.HasPrefix(line, "<r ") {
			rowCount++
			if id, ok := extractIntAttr(line, attrIDPattern); ok && id == 65 {
				lines[i] = strings.Replace(line, `skillId1="5916"`, `skillId1=""`, 1)
			}
		}
	}
	content := []byte(strings.Join(lines, "\n"))
	if err := writeXMLAndGzip(path, content); err != nil {
		return 0, err
	}
	if err := validateXMLAndGzip(path, rowCount); err != nil {
		return 0, err
	}
	return rowCount, nil
}

func isOrphanCreatureSkill(cid, sid int) bool {
	switch cid {
	case 281, 283, 345, 500, 594, 757, 758, 886:
		return true
	}
	return (cid == 152 && sid == 2654) || (cid == 169 && sid == 2602) || (cid == 231 && sid == 2345)
}

func syncCreatureSkillXML(dataDir string) (int, int, error) {
	path := filepath.Join(dataDir, "creature_skill.xml")
	raw, err := os.ReadFile(path)
	if err != nil {
		return 0, 0, err
	}
	lines := strings.Split(strings.ReplaceAll(string(raw), "\r\n", "\n"), "\n")
	kept := make([]string, 0, len(lines))
	rowCount := 0
	removed := 0
	for _, line := range lines {
		if strings.HasPrefix(line, "<r ") {
			cid, okC := extractIntAttr(line, attrCIDPattern)
			sid, okS := extractIntAttr(line, attrSIDPattern)
			if okC && okS && isOrphanCreatureSkill(cid, sid) {
				removed++
				continue
			}
			rowCount++
		}
		kept = append(kept, line)
	}
	for i, l := range kept {
		if strings.HasPrefix(l, "<table ") {
			kept[i] = attrRowsPattern.ReplaceAllString(l, fmt.Sprintf(`rows="%d"`, rowCount))
		}
	}
	content := []byte(strings.Join(kept, "\n"))
	if err := writeXMLAndGzip(path, content); err != nil {
		return 0, 0, err
	}
	if err := validateXMLAndGzip(path, rowCount); err != nil {
		return 0, 0, err
	}
	return rowCount, removed, nil
}

func main() {
	dataDir := flag.String("data-dir", "frontend/h5/data", "H5 XML directory")
	skillsJSONPath := flag.String("skills-json", "", "path to DB JSON array from data.data_tbl_skill")
	shopsJSONPath := flag.String("shops-json", "", "path to DB JSON array from data.data_tbl_shop")
	shopSlotsJSONPath := flag.String("shop-slots-json", "", "path to DB JSON array from data.data_tbl_shop_slot")
	flag.Parse()

	if strings.TrimSpace(*skillsJSONPath) == "" && strings.TrimSpace(*shopsJSONPath) == "" && strings.TrimSpace(*shopSlotsJSONPath) == "" {
		fmt.Fprintln(os.Stderr, "at least one of -skills-json, -shops-json, or -shop-slots-json is required")
		os.Exit(1)
	}
	if strings.TrimSpace(*skillsJSONPath) != "" {
		rawJSON, err := os.ReadFile(*skillsJSONPath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "read skills json: %v\n", err)
			os.Exit(1)
		}
		var skills []dbSkillRow
		if err := json.Unmarshal(rawJSON, &skills); err != nil {
			fmt.Fprintf(os.Stderr, "parse skills json: %v\n", err)
			os.Exit(1)
		}

		skillRows, err := syncSkillXML(*dataDir, skills)
		if err != nil {
			fmt.Fprintf(os.Stderr, "sync skill.xml: %v\n", err)
			os.Exit(1)
		}
		hbRows, err := syncCreatureHandbookXML(*dataDir)
		if err != nil {
			fmt.Fprintf(os.Stderr, "sync creature_handbook.xml: %v\n", err)
			os.Exit(1)
		}
		csRows, csRemoved, err := syncCreatureSkillXML(*dataDir)
		if err != nil {
			fmt.Fprintf(os.Stderr, "sync creature_skill.xml: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("SYNC_H5_XML_OK skill_rows=%d handbook_rows=%d creature_skill_rows=%d creature_skill_removed=%d\n",
			skillRows, hbRows, csRows, csRemoved)
	}
	if strings.TrimSpace(*shopsJSONPath) != "" {
		shopRows, err := syncShopXML(*dataDir, *shopsJSONPath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "sync shop.xml: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("SYNC_H5_SHOP_OK shop_rows=%d\n", shopRows)
	}
	if strings.TrimSpace(*shopSlotsJSONPath) != "" {
		slotRows, err := syncShopSlotXML(*dataDir, *shopSlotsJSONPath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "sync shop_slot.xml: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("SYNC_H5_SHOP_SLOT_OK shop_slot_rows=%d\n", slotRows)
	}
}
