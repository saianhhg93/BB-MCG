// Choice of difficulty for dungeons that declare more than one, kept through the confirmation of an already rewarded entry.
package npc

import (
	"fmt"
	"strconv"
	"strings"

	"mcgame-server/internal/application/dungeonrun"
	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

const (
	dungeonLevelPrefix = "dungeon_level_"
	difficultyMark     = "@"
)

func splitDungeonKey(raw string) (string, int) {
	key, level, found := strings.Cut(raw, difficultyMark)
	if !found {
		return key, 0
	}
	n, err := strconv.Atoi(level)
	if err != nil {
		return key, 0
	}
	return key, n
}

func dungeonKeyWithLevel(spec dungeonrun.DungeonSpec, difficulty int) string {
	if len(spec.Difficulties) == 0 {
		return spec.Key
	}
	return spec.Key + difficultyMark + strconv.Itoa(difficulty)
}

func (h *Handler) sendDifficultyMenu(ctx *rtmp.RPCContext, npcID int, spec dungeonrun.DungeonSpec) {
	options := make([]map[string]interface{}, 0, len(spec.Difficulties)+1)
	for i, d := range spec.Difficulties {
		options = append(options, map[string]interface{}{
			"label": fmt.Sprintf("%s (%s)", spec.Name, d.Name),
			"func":  fmt.Sprintf("%s%d_%s", dungeonLevelPrefix, npcID, dungeonKeyWithLevel(spec, i+1)),
		})
	}
	options = append(options, map[string]interface{}{"label": "Để sau", "func": fmt.Sprintf("inst_door_close_%d", npcID)})
	content := "Hãy chọn độ khó. Quái càng mạnh thì thưởng boss cuối càng nhiều, vé như nhau."
	if err := ctx.Connection.SendCallbackSync("onList", npcID, spec.Name, content, options); err != nil {
		h.logger.Error("Failed to send dungeon difficulty onList", zap.Int("npc_id", npcID), zap.Error(err))
	}
}

func (h *Handler) enterDungeonAt(ctx *rtmp.RPCContext, charID int64, npcID int, spec dungeonrun.DungeonSpec, difficulty int, confirmed bool) error {
	if len(spec.Difficulties) == 0 {
		return h.enterDungeon(ctx, charID, npcID, spec, 1, confirmed)
	}
	if difficulty < 1 || difficulty > len(spec.Difficulties) {
		h.sendDifficultyMenu(ctx, npcID, spec)
		return nil
	}
	return h.enterDungeon(ctx, charID, npcID, spec, difficulty, confirmed)
}
