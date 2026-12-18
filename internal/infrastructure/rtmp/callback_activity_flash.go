// Open-sourced by BaoLT

// Flash ActivityCanvas compatibility for activity list callbacks.
// The Flash client styles activity buttons through ActivityCanvas.ACTIVITY_STYLE_ARR,
// which only defines ids 0..83; any higher id (for example 84 Ma Pháp Chi Vương and
// 85 Thành Phố Chìm Đắm, which exist only in the H5 client) renders as a blank 48x48
// button. For non-WebSocket (Flash) connections the entries above FlashMaxActivityStyleID
// are rewritten to a disabled entry (flag false / flag 0) so ActivityCanvas runs
// deleteActivity instead of creating an unstyled button. WebSocket (H5) connections
// receive the payload untouched. Covered methods: onChooseCharactor (cData.startedActList),
// updateActivityList (full list) and updateActivityState (single changeView entry).
package rtmp

const FlashMaxActivityStyleID = 83

func adaptActivityCallbackArgs(method string, args []interface{}, isWebSocket bool) []interface{} {
	if isWebSocket || len(args) == 0 {
		return args
	}
	switch method {
	case "onChooseCharactor":
		data, ok := args[0].(map[string]interface{})
		if !ok {
			return args
		}
		list, ok := data["startedActList"].([]interface{})
		if !ok {
			return args
		}
		copied := make(map[string]interface{}, len(data))
		for k, v := range data {
			copied[k] = v
		}
		copied["startedActList"] = AdaptActivityListForFlash(list)
		return replaceFirstArg(args, copied)
	case "updateActivityList":
		list, ok := args[0].([]interface{})
		if !ok {
			return args
		}
		return replaceFirstArg(args, AdaptActivityListForFlash(list))
	case "updateActivityState":
		entry, ok := args[0].(map[string]interface{})
		if !ok || !activityHiddenOnFlash(entry) {
			return args
		}
		return replaceFirstArg(args, map[string]interface{}{
			"id":       entry["id"],
			"name":     entry["name"],
			"sortType": entry["sortType"],
			"type":     entry["type"],
			"flag":     0,
		})
	}
	return args
}

func AdaptActivityListForFlash(list []interface{}) []interface{} {
	out := make([]interface{}, 0, len(list))
	for _, raw := range list {
		entry, ok := raw.(map[string]interface{})
		if !ok || !activityHiddenOnFlash(entry) {
			out = append(out, raw)
			continue
		}
		out = append(out, map[string]interface{}{
			"id":       entry["id"],
			"name":     entry["name"],
			"sortType": entry["sortType"],
			"flag":     false,
		})
	}
	return out
}

func activityHiddenOnFlash(entry map[string]interface{}) bool {
	id, ok := activityEntryID(entry["id"])
	return ok && id > FlashMaxActivityStyleID
}

func activityEntryID(v interface{}) (int, bool) {
	switch n := v.(type) {
	case int:
		return n, true
	case int32:
		return int(n), true
	case int64:
		return int(n), true
	case float64:
		return int(n), true
	}
	return 0, false
}

func replaceFirstArg(args []interface{}, first interface{}) []interface{} {
	out := make([]interface{}, len(args))
	copy(out, args)
	out[0] = first
	return out
}
