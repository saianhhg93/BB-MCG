// XLSX reader for workbook sheets, shared strings, and sparse cell coordinates.
package main

import (
	"archive/zip"
	"encoding/xml"
	"fmt"
	"io"
	"path"
	"strconv"
	"strings"
)

type sheetRow struct {
	RowNum int
	Cols   map[string]string
}

type xmlWorkbook struct {
	Sheets []struct {
		Name    string `xml:"name,attr"`
		SheetID string `xml:"sheetId,attr"`
		RID     string `xml:"id,attr"`
	} `xml:"sheets>sheet"`
}

type xmlRelationships struct {
	Items []struct {
		ID     string `xml:"Id,attr"`
		Target string `xml:"Target,attr"`
	} `xml:"Relationship"`
}

type xmlSharedStrings struct {
	Items []struct {
		T *string `xml:"t"`
		R []struct {
			T string `xml:"t"`
		} `xml:"r"`
	} `xml:"si"`
}

func readZipEntry(rc *zip.ReadCloser, name string) ([]byte, error) {
	clean := strings.TrimPrefix(name, "/")
	for _, f := range rc.File {
		if f.Name == clean {
			r, err := f.Open()
			if err != nil {
				return nil, err
			}
			defer r.Close()
			return io.ReadAll(r)
		}
	}
	return nil, fmt.Errorf("zip entry not found: %s", name)
}

func readSharedStrings(rc *zip.ReadCloser) ([]string, error) {
	data, err := readZipEntry(rc, "xl/sharedStrings.xml")
	if err != nil {
		return nil, nil
	}
	var ss xmlSharedStrings
	if err := xml.Unmarshal(data, &ss); err != nil {
		return nil, fmt.Errorf("parse sharedStrings: %w", err)
	}
	out := make([]string, len(ss.Items))
	for i, si := range ss.Items {
		if si.T != nil {
			out[i] = *si.T
			continue
		}
		var b strings.Builder
		for _, r := range si.R {
			b.WriteString(r.T)
		}
		out[i] = b.String()
	}
	return out, nil
}

func colFromCellRef(ref string) string {
	for i := 0; i < len(ref); i++ {
		if ref[i] >= '0' && ref[i] <= '9' {
			return ref[:i]
		}
	}
	return ref
}

func parseSheetXML(r io.Reader, shared []string) ([]sheetRow, error) {
	dec := xml.NewDecoder(r)
	var rows []sheetRow
	var curRow *sheetRow
	curCol := ""
	curType := ""

	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		switch el := tok.(type) {
		case xml.StartElement:
			switch el.Name.Local {
			case "row":
				rowNum := 0
				for _, a := range el.Attr {
					if a.Name.Local == "r" {
						rowNum, _ = strconv.Atoi(a.Value)
					}
				}
				curRow = &sheetRow{
					RowNum: rowNum,
					Cols:   make(map[string]string),
				}
			case "c":
				curCol = ""
				curType = ""
				for _, a := range el.Attr {
					switch a.Name.Local {
					case "r":
						curCol = colFromCellRef(a.Value)
					case "t":
						curType = a.Value
					}
				}
			case "v":
				if curRow != nil && curCol != "" {
					var val string
					if err := dec.DecodeElement(&val, &el); err != nil {
						return nil, err
					}
					if curType == "s" {
						idx, convErr := strconv.Atoi(strings.TrimSpace(val))
						if convErr == nil && idx >= 0 && idx < len(shared) {
							curRow.Cols[curCol] = shared[idx]
						}
					} else {
						curRow.Cols[curCol] = val
					}
				}
			case "t":
				if curRow != nil && curCol != "" && curType == "inlineStr" {
					var val string
					if err := dec.DecodeElement(&val, &el); err != nil {
						return nil, err
					}
					curRow.Cols[curCol] += val
				}
			}
		case xml.EndElement:
			if el.Name.Local == "row" && curRow != nil {
				if curRow.RowNum == 0 {
					curRow.RowNum = len(rows) + 1
				}
				rows = append(rows, *curRow)
				curRow = nil
			}
		}
	}
	return rows, nil
}

func readWorkbookSheets(xlsxPath string) (map[string][]sheetRow, error) {
	rc, err := zip.OpenReader(xlsxPath)
	if err != nil {
		return nil, fmt.Errorf("open xlsx: %w", err)
	}
	defer rc.Close()

	wbData, err := readZipEntry(rc, "xl/workbook.xml")
	if err != nil {
		return nil, err
	}
	var wb xmlWorkbook
	if err := xml.Unmarshal(wbData, &wb); err != nil {
		return nil, fmt.Errorf("parse workbook.xml: %w", err)
	}

	relsData, err := readZipEntry(rc, "xl/_rels/workbook.xml.rels")
	if err != nil {
		return nil, err
	}
	var rels xmlRelationships
	if err := xml.Unmarshal(relsData, &rels); err != nil {
		return nil, fmt.Errorf("parse workbook.xml.rels: %w", err)
	}
	relMap := make(map[string]string, len(rels.Items))
	for _, rel := range rels.Items {
		target := strings.TrimPrefix(rel.Target, "/")
		if !strings.HasPrefix(target, "xl/") {
			target = path.Join("xl", target)
		}
		relMap[rel.ID] = target
	}

	shared, err := readSharedStrings(rc)
	if err != nil {
		return nil, err
	}

	result := make(map[string][]sheetRow, len(wb.Sheets))
	for _, sh := range wb.Sheets {
		target, ok := relMap[sh.RID]
		if !ok {
			return nil, fmt.Errorf("missing relationship for sheet %s (%s)", sh.Name, sh.RID)
		}
		var sheetRows []sheetRow
		found := false
		for _, f := range rc.File {
			if f.Name == target {
				found = true
				r, openErr := f.Open()
				if openErr != nil {
					return nil, openErr
				}
				sheetRows, err = parseSheetXML(r, shared)
				_ = r.Close()
				if err != nil {
					return nil, fmt.Errorf("parse sheet %s: %w", sh.Name, err)
				}
				break
			}
		}
		if !found {
			return nil, fmt.Errorf("sheet file not found: %s", target)
		}
		result[sh.Name] = sheetRows
	}
	return result, nil
}
