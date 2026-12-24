// Wing visibility settings helpers shared by appearance, scene, battle, and RPC handlers.
package item

import (
	domainchar "mcgame-server/internal/domain/character"
)

const interfaceSettingWingHide = "wingHide"

func ApplyWingVisibilityToAppearance(appearance CharacterAppearance, wingHidden bool) CharacterAppearance {
	if wingHidden {
		appearance.WingResCode = 0
	}
	return appearance
}

func WingHiddenFromCharacter(char *domainchar.Character) bool {
	if char == nil || char.PMProcessData == nil {
		return false
	}
	rawSettings, ok := char.PMProcessData[interfaceSettingsPMKey]
	if !ok {
		return false
	}
	settings, ok := rawSettings.(map[string]interface{})
	if !ok {
		return false
	}
	return WingHiddenFromSettings(settings)
}

func WingHiddenFromSettings(settings map[string]interface{}) bool {
	return interfaceSettingBool(settings, interfaceSettingWingHide)
}

func interfaceSettingBool(settings map[string]interface{}, key string) bool {
	if len(settings) == 0 {
		return false
	}
	value, ok := settings[key]
	if !ok {
		return false
	}
	switch typed := value.(type) {
	case bool:
		return typed
	case int:
		return typed != 0
	case int8:
		return typed != 0
	case int16:
		return typed != 0
	case int32:
		return typed != 0
	case int64:
		return typed != 0
	case uint:
		return typed != 0
	case uint8:
		return typed != 0
	case uint16:
		return typed != 0
	case uint32:
		return typed != 0
	case uint64:
		return typed != 0
	case float32:
		return typed != 0
	case float64:
		return typed != 0
	case string:
		return typed == "1" || typed == "true"
	default:
		return false
	}
}
