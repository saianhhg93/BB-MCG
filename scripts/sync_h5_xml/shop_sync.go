// Syncs H5 shop.xml and shop_slot.xml (plus compressed .xml.gz) from database JSON exports.
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type dbShopRow struct {
	ID   int64   `json:"id"`
	Name flexStr `json:"name"`
	Type float64 `json:"type"`
}

type dbShopSlotRow struct {
	ID       int64    `json:"id"`
	Sid      float64  `json:"sid"`
	St       float64  `json:"st"`
	Position float64  `json:"position"`
	Type     float64  `json:"type"`
	ItemID   float64  `json:"item_id"`
	Quality  float64  `json:"quality"`
	Money    float64  `json:"money"`
	Gold     float64  `json:"gold"`
	PriceAll *float64 `json:"price_all"`
	Point    float64  `json:"point"`
	Amount   float64  `json:"amount"`
	PType1   float64  `json:"p_type1"`
	PNum1    float64  `json:"p_num1"`
	PType2   float64  `json:"p_type2"`
	PNum2    float64  `json:"p_num2"`
	Sale     float64  `json:"sale"`
	Gt       float64  `json:"gt"`
	R        float64  `json:"r"`
}

func isSystemGoldShopSIDSync(sid int64) bool {
	switch sid {
	case 35, 36, 65, 66, 67, 81, 88, 89:
		return true
	default:
		return false
	}
}

func syncShopXML(dataDir string, jsonPath string) (int, error) {
	raw, err := os.ReadFile(jsonPath)
	if err != nil {
		return 0, err
	}
	raw = bytes.TrimPrefix(raw, []byte{0xEF, 0xBB, 0xBF})
	var rows []dbShopRow
	if err := json.Unmarshal(raw, &rows); err != nil {
		return 0, err
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].ID < rows[j].ID })

	var out bytes.Buffer
	out.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n")
	out.WriteString(fmt.Sprintf(`<table id="53" name="shop" rows="%d">`+"\n", len(rows)))
	for _, r := range rows {
		out.WriteString(fmt.Sprintf(`<r id="%d" name="%s" type="%d"/>`+"\n",
			r.ID, xmlAttrEscape(string(r.Name)), int64(r.Type)))
	}
	out.WriteString("</table>\n")

	path := filepath.Join(dataDir, "shop.xml")
	if err := writeXMLAndGzip(path, out.Bytes()); err != nil {
		return 0, err
	}
	if err := validateXMLAndGzip(path, len(rows)); err != nil {
		return 0, err
	}
	return len(rows), nil
}

func syncShopSlotXML(dataDir string, jsonPath string) (int, error) {
	raw, err := os.ReadFile(jsonPath)
	if err != nil {
		return 0, err
	}
	raw = bytes.TrimPrefix(raw, []byte{0xEF, 0xBB, 0xBF})
	var rows []dbShopSlotRow
	if err := json.Unmarshal(raw, &rows); err != nil {
		return 0, err
	}
	filtered := make([]dbShopSlotRow, 0, len(rows))
	for _, r := range rows {
		sid := int64(r.Sid)
		st := int64(r.St)
		if st == 5 && isSystemGoldShopSIDSync(sid) {
			continue
		}
		filtered = append(filtered, r)
	}
	sort.Slice(filtered, func(i, j int) bool { return filtered[i].ID < filtered[j].ID })

	var out bytes.Buffer
	out.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n")
	out.WriteString(fmt.Sprintf(`<table id="51" name="shop_slot" rows="%d">`+"\n", len(filtered)))
	for _, r := range filtered {
		priceAll := int64(0)
		if r.PriceAll != nil {
			priceAll = int64(*r.PriceAll)
		}
		out.WriteString(fmt.Sprintf(
			`<r id="%d" sid="%d" st="%d" position="%d" type="%d" itemId="%d" quality="%d" money="%d" gold="%d" priceAll="%d" point="%d" amount="%d" pType1="%d" pNum1="%d" pType2="%d" pNum2="%d" sale="%d" gt="%d" r="%.6f"/>`+"\n",
			r.ID,
			int64(r.Sid),
			int64(r.St),
			int64(r.Position),
			int64(r.Type),
			int64(r.ItemID),
			int64(r.Quality),
			int64(r.Money),
			int64(r.Gold),
			priceAll,
			int64(r.Point),
			int64(r.Amount),
			int64(r.PType1),
			int64(r.PNum1),
			int64(r.PType2),
			int64(r.PNum2),
			int64(r.Sale),
			int64(r.Gt),
			r.R,
		))
	}
	out.WriteString("</table>\n")

	path := filepath.Join(dataDir, "shop_slot.xml")
	content := []byte(strings.ReplaceAll(out.String(), "\r\n", "\n"))
	if err := writeXMLAndGzip(path, content); err != nil {
		return 0, err
	}
	if err := validateXMLAndGzip(path, len(filtered)); err != nil {
		return 0, err
	}
	return len(filtered), nil
}
