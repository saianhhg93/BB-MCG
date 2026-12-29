// Conversations of Không Gian Ma Chiến: the boss Ma Chiến (171), the free gate (242) and Researcher XX (377).
package warspace

import (
	"context"
	"fmt"
	"sync"
	"time"

	appcombat "mcgame-server/internal/application/combat"
	"mcgame-server/internal/application/dungeonrun"
	appitem "mcgame-server/internal/application/item"
	appwarspace "mcgame-server/internal/application/warspace"
	domainchar "mcgame-server/internal/domain/character"
	combatdomain "mcgame-server/internal/domain/combat"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/infrastructure/rtmp"
	rtmputils "mcgame-server/internal/presentation/rtmp/utils"

	"go.uber.org/zap"
)

const (
	scriptEnter    = "ma_chien_gate_enter"
	scriptAssemble = "ma_chien_assemble"
	scriptGuide    = "ma_chien_guide"
	scriptClose    = "ma_chien_close"
	noteFailed     = "Không thể xử lý yêu cầu, vui lòng thử lại."
	noteGateGone   = "Cổng dịch chuyển đã đóng lại."
	noteBossGone   = "Ma Chiến không còn ở đây."
	guideText      = "Hạ Quái Vật Thần Bí trong Không Gian Ma Chiến có thể nhận Đầu Quái Vật, Tay Chân Quái Vật, Thân Quái Vật và Nguồn Năng Lượng. " +
		"Mang đủ bốn linh kiện cùng một Quy Nguyên Đơn (Thần Thú) đến đây, ta sẽ lắp ráp thành Dê Con II. Nhớ chừa một ô trống trong túi pet."
)

type Battles interface {
	ResolveStageRoster(ctx context.Context, callerID int64, mapID int) (inGroup, isLeader, isAFK bool, chars []*domainchar.Character, err error)
	StartStageBattle(ctx context.Context, roster []int64, mapID, channelID int, enemies []appcombat.NPCTemplateData, playerInFront bool, bossCtx *combatdomain.BossContext) (*combatdomain.Battle, error)
}

type Enemies interface {
	BuildNPCTemplatesForCharacter(ctx context.Context, charID int64, npcID int) ([]appcombat.NPCTemplateData, *combatdomain.BossContext, error)
}

type Doors interface {
	EnterDungeonVia(ctx *rtmp.RPCContext, charID int64, npcID int, spec dungeonrun.DungeonSpec) error
}

type GameData interface {
	GetNPC(id int) *models.NpcTemplate
	GetMap(id int) *models.MapTemplate
}

type Deps struct {
	Space    *appwarspace.Service
	Workshop *appwarspace.Workshop
	Battles  Battles
	Enemies  Enemies
	Doors    Doors
	Data     GameData
	Server   *rtmp.Server
	Logger   *zap.Logger
}

type Handler struct {
	Deps
	mu    sync.Mutex
	shown map[int]spawn
	sync  sync.Mutex
}

func NewHandler(deps Deps) *Handler {
	if deps.Logger == nil {
		deps.Logger = zap.NewNop()
	}
	return &Handler{Deps: deps, shown: map[int]spawn{}}
}

func (h *Handler) npcName(npcID int) string {
	if npc := h.Data.GetNPC(npcID); npc != nil && npc.Name != "" {
		return npc.Name
	}
	return dungeonrun.WarSpaceName
}

func (h *Handler) menu(ctx *rtmp.RPCContext, npcID int, text string, choices ...string) {
	options := make([]map[string]interface{}, 0, len(choices)/2)
	for i := 0; i+1 < len(choices); i += 2 {
		options = append(options, map[string]interface{}{"label": choices[i], "func": choices[i+1]})
	}
	if err := ctx.Connection.SendCallbackSync("onList", npcID, h.npcName(npcID), text, options); err != nil {
		h.Logger.Warn("war space menu not sent", zap.Int("npc_id", npcID), zap.Error(err))
	}
}

func say(ctx *rtmp.RPCContext, npcID int, text string) {
	_ = ctx.Connection.SendCallback("onNpcMsg", npcID, text)
}

func (h *Handler) stands(ctx *rtmp.RPCContext, npcID int) bool {
	mapID, _ := ctx.Connection.GetSceneInfo()
	if h.Space == nil || ctx.Connection.GetChannelID() != h.Space.Channel() {
		return false
	}
	state := h.Space.State()
	if npcID == appwarspace.BossNPC {
		return state.BossAlive && mapID == appwarspace.BossMap
	}
	return state.Gate != nil && mapID == state.Gate.MapID
}

func onMap(ctx *rtmp.RPCContext, want int) bool {
	mapID, _ := ctx.Connection.GetSceneInfo()
	return mapID == want
}

func (h *Handler) Click(ctx *rtmp.RPCContext, charID int64, npcID int) bool {
	switch npcID {
	case appwarspace.BossNPC:
		h.challenge(ctx, charID)
	case dungeonrun.WarSpaceGateNPCID:
		if onMap(ctx, dungeonrun.WarSpaceMapID) {
			return false
		}
		if !h.stands(ctx, npcID) {
			say(ctx, npcID, noteGateGone)
			return true
		}
		left := int(h.Space.State().Gate.Until.Sub(h.Space.Now()).Minutes()) + 1
		h.menu(ctx, npcID, fmt.Sprintf("Cổng do Ma Chiến để lại, còn mở khoảng %d phút. Cấp %d trở lên được thám hiểm miễn phí 1 giờ. Người đang Thiếu Dưỡng Khí chưa thể vào.", left, dungeonrun.WarSpaceFreeLevel),
			"Vào "+dungeonrun.WarSpaceName, scriptEnter, "Rời đi", scriptClose)
	case appwarspace.ResearcherNPC:
		if !onMap(ctx, appwarspace.ResearcherMap) || !h.Workshop.HoldsPart(ctx.Context, charID) {
			return false
		}
		h.menu(ctx, npcID, "Ồ, linh kiện của Quái Vật Thần Bí! Ta rất hứng thú với nó.",
			"Lắp ráp quái vật", scriptAssemble, "Cách lắp ráp", scriptGuide, "Việc khác", fmt.Sprintf("open_npc_interaction_%d", npcID))
	default:
		return false
	}
	return true
}

func (h *Handler) Script(ctx *rtmp.RPCContext, charID int64, funcID string) bool {
	switch funcID {
	case scriptEnter:
		if !h.stands(ctx, dungeonrun.WarSpaceGateNPCID) {
			say(ctx, dungeonrun.WarSpaceGateNPCID, noteGateGone)
			return true
		}
		if err := h.Doors.EnterDungeonVia(ctx, charID, dungeonrun.WarSpaceGateNPCID, dungeonrun.WarSpaceFreeEntry()); err != nil {
			h.Logger.Error("war space entry failed", zap.Int64("char_id", charID), zap.Error(err))
			say(ctx, dungeonrun.WarSpaceGateNPCID, noteFailed)
		}
	case scriptAssemble:
		h.assemble(ctx, charID)
	case scriptGuide:
		say(ctx, appwarspace.ResearcherNPC, guideText)
	case scriptClose:
	default:
		return false
	}
	return true
}

func (h *Handler) challenge(ctx *rtmp.RPCContext, charID int64) {
	npcID, conn := appwarspace.BossNPC, ctx.Connection
	if !h.stands(ctx, npcID) {
		say(ctx, npcID, noteBossGone)
		return
	}
	inGroup, leader, afk, chars, err := h.Battles.ResolveStageRoster(ctx.Context, charID, appwarspace.BossMap)
	if err != nil {
		h.Logger.Error("ma chien roster not read", zap.Int64("char_id", charID), zap.Error(err))
		say(ctx, npcID, noteFailed)
		return
	}
	if inGroup && !leader && !afk {
		say(ctx, npcID, "Chỉ nhóm trưởng mới có thể khiêu chiến.")
		return
	}
	var roster []int64
	for _, c := range chars {
		roster = append(roster, c.ID)
		if c.ID == charID && c.CurrentHP <= 0 {
			roster = nil
			break
		}
	}
	if len(roster) == 0 {
		say(ctx, npcID, "Bạn đã hết máu, hãy hồi phục trước.")
		return
	}
	enemies, boss, err := h.Enemies.BuildNPCTemplatesForCharacter(ctx.Context, charID, npcID)
	if err == nil && boss != nil {
		_, err = h.Battles.StartStageBattle(ctx.Context, roster, appwarspace.BossMap, conn.GetChannelID(), enemies, conn.IsPlayerInFront(), boss)
	}
	if err != nil || boss == nil {
		h.Logger.Error("ma chien battle not started", zap.Int64s("roster", roster), zap.Error(err))
		say(ctx, npcID, noteFailed)
	}
}

func (h *Handler) assemble(ctx *rtmp.RPCContext, charID int64) {
	npcID := appwarspace.ResearcherNPC
	if !onMap(ctx, appwarspace.ResearcherMap) {
		return
	}
	pet, ledger, err := h.Workshop.Assemble(ctx.Context, charID)
	if ledger != nil {
		rtmputils.SendLedger(ctx.Connection, ledger, h.Workshop.Items.BuildClientItemDTO)
	}
	if err != nil {
		h.Logger.Info("de con not assembled", zap.Int64("char_id", charID), zap.Error(err))
		say(ctx, npcID, appitem.RefusalText(err, noteFailed))
		return
	}
	_ = rtmp.SendOnAddPet(ctx.Connection, pet.ToDTO(), 0, "", 400*time.Millisecond)
	say(ctx, npcID, "Cái… cái gì đây o(╯□╰)o Bạn nhận được "+pet.Name+"!")
}
