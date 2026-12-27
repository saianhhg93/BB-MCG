// Kiếp Nạn Vô Ưu (Nine Floor Boss) RTMP handlers starting real in-place group combat and syncing K3 rewards.
package instance

import (
	"context"

	appcombat "mcgame-server/internal/application/combat"
	appinstance "mcgame-server/internal/application/instance"
	appitem "mcgame-server/internal/application/item"
	"mcgame-server/internal/application/stagerun"
	domainchar "mcgame-server/internal/domain/character"
	combatdomain "mcgame-server/internal/domain/combat"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/infrastructure/rtmp"
	rtmputils "mcgame-server/internal/presentation/rtmp/utils"

	"go.uber.org/zap"
)

type StageCombatStarter interface {
	ResolveStageRoster(ctx context.Context, callerID int64, mapID int) (inGroup bool, isLeader bool, isAFK bool, chars []*domainchar.Character, err error)
	StartStageBattle(ctx context.Context, roster []int64, mapID, channelID int, enemyTemplates []appcombat.NPCTemplateData, playerInFront bool, bossCtx *combatdomain.BossContext) (*combatdomain.Battle, error)
	IsCharacterInBattle(charID int64) bool
	StageCharacterConn(charID int64) *rtmp.Connection
}

func (h *Handler) SetStageCombatStarter(starter StageCombatStarter) {
	h.stageCombat = starter
}

func (h *Handler) SetGameDataManager(gm *gamedata.Manager) {
	h.gameData = gm
}

func (h *Handler) SetItemService(svc *appitem.Service) {
	h.itemSvc = svc
}

func (h *Handler) SetCorridorService(svc *stagerun.CorridorService) {
	h.corridorSvc = svc
}

func (h *Handler) SetLogger(logger *zap.Logger) {
	h.logger = logger
}

func (h *Handler) flushNineFloorPending(ctx *rtmp.RPCContext, charID int64) {
	if h.service == nil || ctx == nil || ctx.Connection == nil {
		return
	}
	res, err := h.service.FlushNineFloorPending(ctx.Context, charID)
	if err != nil || res == nil {
		return
	}
	if res.GrantedCount > 0 {
		rtmputils.SendLedgerBagUpdates(ctx.Context, ctx.Connection, h.itemSvc, charID, res.Changes)
	}
	if res.BagFull && res.Notice != "" {
		_ = ctx.Connection.SendCallback("onSystemMidMsg", res.Notice)
	}
}

func (h *Handler) InitNineFloorPanel(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.service == nil {
		return map[string]interface{}{"f": 0, "df": map[string]interface{}{"1": 0, "2": "", "3": appinstance.NineFloorDailyMax}}, nil
	}
	charID := ctx.Connection.GetCharacterID()
	h.flushNineFloorPending(ctx, charID)
	return h.service.InitNineFloorPanel(ctx.Context, charID), nil
}

func (h *Handler) AttachThisFloorBoss(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.service == nil || len(args) < 1 {
		return nil, nil
	}
	if !appinstance.NineFloorOpen() {
		_ = ctx.Connection.SendCallback("onSystemMidMsg", appinstance.FeatureNotOpenMessage)
		return nil, nil
	}
	floor, ok := parseInstInt(args[0])
	if !ok {
		return nil, nil
	}
	charID := ctx.Connection.GetCharacterID()
	h.flushNineFloorPending(ctx, charID)

	if h.stageCombat == nil || h.gameData == nil {
		_ = ctx.Connection.SendCallback("onSystemMidMsg", "Tính năng chưa sẵn sàng.")
		return nil, nil
	}
	mapID, _ := ctx.Connection.GetSceneInfo()
	inGroup, isLeader, isAFK, chars, err := h.stageCombat.ResolveStageRoster(ctx.Context, charID, mapID)
	if err != nil {
		_ = ctx.Connection.SendCallback("onSystemMidMsg", "Không thể kiểm tra thành viên nhóm.")
		return nil, nil
	}
	if okLeader, msg := stagerun.ValidatePartyLeader(inGroup, isLeader, isAFK); !okLeader {
		_ = ctx.Connection.SendCallback("onSystemMidMsg", msg)
		return nil, nil
	}
	copyFlag := 0
	if mt := h.gameData.GetMap(mapID); mt != nil {
		copyFlag = int(mt.CopyFlag)
	}
	maxLv, msg, vErr := h.service.ValidateNineFloorChallenge(ctx.Context, chars, mapID, copyFlag, floor, h.stageCombat.IsCharacterInBattle)
	if vErr != nil || msg != "" {
		if msg == "" {
			msg = "Không thể khiêu chiến tầng này."
		}
		_ = ctx.Connection.SendCallback("onSystemMidMsg", msg)
		return nil, nil
	}
	enemies, bossNID, bErr := stagerun.BuildFormation(h.gameData, stagerun.StageNineFloor, floor, maxLv, h.logger)
	if bErr != nil {
		_ = ctx.Connection.SendCallback("onSystemMidMsg", "Không thể tạo trận đấu do thiếu dữ liệu quái.")
		return nil, nil
	}
	roster := make([]int64, 0, len(chars))
	for _, c := range chars {
		if c != nil {
			roster = append(roster, c.ID)
		}
	}
	bossCtx := &combatdomain.BossContext{
		BossNID:    bossNID,
		Source:     "stage",
		StageKey:   stagerun.StageNineFloor,
		StageFloor: floor,
	}
	if _, err := h.stageCombat.StartStageBattle(ctx.Context, roster, mapID, ctx.Connection.GetChannelID(), enemies, ctx.Connection.IsPlayerInFront(), bossCtx); err != nil {
		_ = ctx.Connection.SendCallback("onSystemMidMsg", "Không thể bắt đầu trận đấu Kiếp Nạn Vô Ưu.")
	}
	return nil, nil
}

func (h *Handler) GetNineBossAward(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.service == nil {
		return map[string]interface{}{"f": 0, "df": map[string]interface{}{"1": 0, "2": "", "3": appinstance.NineFloorDailyMax}}, nil
	}
	if !appinstance.NineFloorOpen() {
		_ = ctx.Connection.SendCallback("onSystemMidMsg", appinstance.FeatureNotOpenMessage)
		return map[string]interface{}{"f": 0, "df": map[string]interface{}{"1": 0, "2": "", "3": appinstance.NineFloorDailyMax}}, nil
	}
	floorID, awardType := 9, 2
	if len(args) >= 1 {
		if v, ok := parseInstInt(args[0]); ok {
			floorID = v
		}
	}
	if len(args) >= 2 {
		if v, ok := parseInstInt(args[1]); ok {
			awardType = v
		}
	}
	charID := ctx.Connection.GetCharacterID()
	res := h.service.ClaimNineFloorAwardDetailed(ctx.Context, charID, floorID, awardType)
	if res.Flush != nil && res.Flush.GrantedCount > 0 {
		rtmputils.SendLedgerBagUpdates(ctx.Context, ctx.Connection, h.itemSvc, charID, res.Flush.Changes)
	}
	if res.OK {
		rtmputils.SendLedgerBagUpdates(ctx.Context, ctx.Connection, h.itemSvc, charID, res.Changes)
		if res.GoldChanged && res.Char != nil {
			_ = ctx.Connection.SendCallback("onUPP", map[string]interface{}{"gold": res.Char.Gold})
		}
	}
	if res.Notice != "" {
		_ = ctx.Connection.SendCallback("onSystemMidMsg", res.Notice)
	}
	return res.Payload, nil
}
