// Copies dressResCode into resCode on WebSocket (H5) login and scene callbacks without mutating shared Flash payloads.
package rtmp

import "strconv"

func adaptAppearanceCallbackArgsForWS(method string, args []interface{}, isWebSocket bool) []interface{} {
	if !isWebSocket || len(args) == 0 {
		return args
	}
	switch method {
	case "onChooseCharactor":
		data, ok := args[0].(map[string]interface{})
		if !ok {
			return args
		}
		cData, ok := data["cData"].(map[string]interface{})
		if !ok {
			return args
		}
		nextCData, changed := adaptCharRowForWS(cData)
		if !changed {
			return args
		}
		copied := shallowCopyMap(data)
		copied["cData"] = nextCData
		return replaceFirstArg(args, copied)
	case "onCreateChars":
		switch v := args[0].(type) {
		case map[string]interface{}:
			var copied map[string]interface{}
			for k, raw := range v {
				row, ok := raw.(map[string]interface{})
				if !ok {
					continue
				}
				nextRow, changed := adaptCharRowForWS(row)
				if !changed {
					continue
				}
				if copied == nil {
					copied = shallowCopyMap(v)
				}
				copied[k] = nextRow
			}
			if copied == nil {
				return args
			}
			return replaceFirstArg(args, copied)
		case []map[string]interface{}:
			var copied []map[string]interface{}
			for i, row := range v {
				nextRow, changed := adaptCharRowForWS(row)
				if !changed {
					continue
				}
				if copied == nil {
					copied = make([]map[string]interface{}, len(v))
					copy(copied, v)
				}
				copied[i] = nextRow
			}
			if copied == nil {
				return args
			}
			return replaceFirstArg(args, copied)
		case []interface{}:
			var copied []interface{}
			for i, raw := range v {
				row, ok := raw.(map[string]interface{})
				if !ok {
					continue
				}
				nextRow, changed := adaptCharRowForWS(row)
				if !changed {
					continue
				}
				if copied == nil {
					copied = make([]interface{}, len(v))
					copy(copied, v)
				}
				copied[i] = nextRow
			}
			if copied == nil {
				return args
			}
			return replaceFirstArg(args, copied)
		}
	case "onScenePlayerEntered":
		row, ok := args[0].(map[string]interface{})
		if !ok {
			return args
		}
		nextRow, changed := adaptCharRowForWS(row)
		if !changed {
			return args
		}
		return replaceFirstArg(args, nextRow)
	}
	return args
}

func adaptCharRowForWS(row map[string]interface{}) (map[string]interface{}, bool) {
	if row == nil {
		return nil, false
	}
	dressRes, ok := parseAppearanceResCode(row["dressResCode"])
	if !ok || dressRes <= 0 {
		return row, false
	}
	copied := shallowCopyMap(row)
	if _, isStr := row["resCode"].(string); isStr {
		copied["resCode"] = strconv.FormatInt(dressRes, 10)
	} else {
		copied["resCode"] = dressRes
	}
	return copied, true
}

func parseAppearanceResCode(v interface{}) (int64, bool) {
	switch n := v.(type) {
	case int64:
		return n, true
	case int:
		return int64(n), true
	case int32:
		return int64(n), true
	case float64:
		return int64(n), true
	case string:
		parsed, err := strconv.ParseInt(n, 10, 64)
		if err != nil {
			return 0, false
		}
		return parsed, true
	default:
		return 0, false
	}
}

func shallowCopyMap(src map[string]interface{}) map[string]interface{} {
	dst := make(map[string]interface{}, len(src))
	for k, v := range src {
		dst[k] = v
	}
	return dst
}
