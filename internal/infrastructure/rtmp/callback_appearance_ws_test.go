// Unit tests for FIX_53 WebSocket appearance callback adapter ensuring Flash payloads stay untouched and immutable.
package rtmp

import (
	"testing"
)

func TestAdaptAppearanceCallbackArgsForWS_OnChooseCharactor(t *testing.T) {
	cData := map[string]interface{}{
		"resCode":      "2060100100001",
		"dressResCode": int64(2060100200043),
	}
	payload := map[string]interface{}{"cData": cData}

	outRTMP := adaptAppearanceCallbackArgsForWS("onChooseCharactor", []interface{}{payload}, false)
	if outRTMP[0].(map[string]interface{})["cData"].(map[string]interface{})["resCode"] != "2060100100001" {
		t.Fatal("RTMP payload must not be rewritten")
	}

	outWS := adaptAppearanceCallbackArgsForWS("onChooseCharactor", []interface{}{payload}, true)
	gotCData := outWS[0].(map[string]interface{})["cData"].(map[string]interface{})
	if gotCData["resCode"] != "2060100200043" || gotCData["dressResCode"] != int64(2060100200043) {
		t.Fatalf("unexpected WS cData: %#v", gotCData)
	}
	if cData["resCode"] != "2060100100001" {
		t.Fatal("original cData map was mutated")
	}
}

func TestAdaptAppearanceCallbackArgsForWS_OnCreateCharsBothShapes(t *testing.T) {
	rowWithDress := map[string]interface{}{
		"resCode":      int64(2060100100001),
		"dressResCode": int64(2060100200043),
	}
	rowNoDress := map[string]interface{}{
		"resCode":      "2060100100002",
		"dressResCode": int64(-2),
	}
	rowZero := map[string]interface{}{
		"resCode":      "2060100100003",
		"dressResCode": int64(0),
	}
	rowMissing := map[string]interface{}{
		"resCode": "2060100100004",
	}

	byID := map[string]interface{}{
		"1": rowWithDress,
		"2": rowNoDress,
		"3": rowZero,
		"4": rowMissing,
	}
	outMap := adaptAppearanceCallbackArgsForWS("onCreateChars", []interface{}{byID}, true)
	gotMap := outMap[0].(map[string]interface{})
	if gotMap["1"].(map[string]interface{})["resCode"] != int64(2060100200043) {
		t.Fatalf("expected int64 dress resCode, got %#v", gotMap["1"])
	}
	if gotMap["2"].(map[string]interface{})["resCode"] != "2060100100002" ||
		gotMap["3"].(map[string]interface{})["resCode"] != "2060100100003" ||
		gotMap["4"].(map[string]interface{})["resCode"] != "2060100100004" {
		t.Fatal("rows with dressResCode <= 0 or missing must stay unchanged")
	}
	if rowWithDress["resCode"] != int64(2060100100001) {
		t.Fatal("original map row was mutated")
	}

	slice := []map[string]interface{}{rowWithDress, rowNoDress}
	outSlice := adaptAppearanceCallbackArgsForWS("onCreateChars", []interface{}{slice}, true)
	gotSlice := outSlice[0].([]map[string]interface{})
	if gotSlice[0]["resCode"] != int64(2060100200043) {
		t.Fatalf("expected slice row rewritten, got %#v", gotSlice[0])
	}
	if slice[0]["resCode"] != int64(2060100100001) {
		t.Fatal("original slice was mutated")
	}
}

func TestAdaptAppearanceCallbackArgsForWS_OnScenePlayerEntered(t *testing.T) {
	row := map[string]interface{}{
		"id":           int64(9),
		"resCode":      "2060100100001",
		"dressResCode": float64(2060100200043),
	}
	out := adaptAppearanceCallbackArgsForWS("onScenePlayerEntered", []interface{}{row}, true)
	got := out[0].(map[string]interface{})
	if got["resCode"] != "2060100200043" {
		t.Fatalf("got resCode=%#v, want string 2060100200043", got["resCode"])
	}
	if row["resCode"] != "2060100100001" {
		t.Fatal("original row was mutated")
	}
	rtmpOut := adaptAppearanceCallbackArgsForWS("onScenePlayerEntered", []interface{}{row}, false)
	if rtmpOut[0].(map[string]interface{})["resCode"] != "2060100100001" {
		t.Fatal("RTMP onScenePlayerEntered must not be rewritten")
	}
}
