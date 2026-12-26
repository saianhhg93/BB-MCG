// Guild skill constants and family rules (use_env=4, levels 1..6, 4 locked families per Q4).
package guild

import "strings"

const (
	GuildSkillUseEnv     = 4
	GuildSkillMaxLevel   = 6
	GuildAcademyCodeName = "BUILD100004"
)

var lockedGuildSkillFamilies = map[string]bool{
	"SKILL534701": true,
	"SKILL534801": true,
	"SKILL534901": true,
	"SKILL535001": true,
}

func IsLockedGuildSkillFamily(codeName string) bool {
	return lockedGuildSkillFamilies[strings.TrimSpace(codeName)]
}

func IsGuildSkillAllowed(useEnv, level int, codeName string) (valid bool, locked bool) {
	if useEnv != GuildSkillUseEnv {
		return false, false
	}
	trimmed := strings.TrimSpace(codeName)
	if level < 1 || level > GuildSkillMaxLevel || trimmed == "" || strings.HasSuffix(trimmed, "NO") {
		return false, false
	}
	if IsLockedGuildSkillFamily(trimmed) {
		return false, true
	}
	return true, false
}
