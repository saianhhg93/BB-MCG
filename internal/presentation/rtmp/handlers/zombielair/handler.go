// RTMP handler for Sào Huyệt Cương Thi: gatekeeper NPC 1633, guide NPCs 1938-1940, spawns, battles, rewards and floor timer.
package zombielair

import (
	"context"
	"strconv"
	"sync"

	appchar "mcgame-server/internal/application/character"
	appcombat "mcgame-server/internal/application/combat"
	"mcgame-server/internal/application/dungeonrun"
	appgroup "mcgame-server/internal/application/group"
	appitem "mcgame-server/internal/application/item"
	appzombielair "mcgame-server/internal/application/zombielair"
	combatdomain "mcgame-server/internal/domain/combat"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

const (
	scriptPrefix = "zl_"
	noteBusy     = "Hãy kết thúc trận đấu trước."
	noteFailed   = "Không thể xử lý yêu cầu, vui lòng thử lại."
)

type Transporter interface {
	TransportPlayer(charID int64, mapID, x, y int) bool
}

type SafePoints interface {
	GetSafePoint(mapID int) (int, int)
}

type Battles interface {
	StartStageBattle(ctx context.Context, roster []int64, mapID, channelID int, enemies []appcombat.NPCTemplateData, playerInFront bool, bossCtx *combatdomain.BossContext) (*combatdomain.Battle, error)
	IsCharacterInBattle(charID int64) bool
}

type GameData interface {
	GetNPC(id int) *models.NpcTemplate
	GetItem(id int) *models.ItemTemplateTemplate
}

type Deps struct {
	Lair     *appzombielair.Service
	Runs     *dungeonrun.Service
	Groups   *appgroup.Service
	Chars    *appchar.Service
	Items    *appitem.Service
	Battles  Battles
	Scenes   Transporter
	Places   SafePoints
	Data     GameData
	Server   *rtmp.Server
	OpenShop func(ctx *rtmp.RPCContext, shopID int) error
	Logger   *zap.Logger
}

type Handler struct {
	Deps
	mu      sync.Mutex
	notices map[int64]string
	payMu   map[int64]*sync.Mutex
}

func NewHandler(deps Deps) *Handler {
	if deps.Logger == nil {
		deps.Logger = zap.NewNop()
	}
	return &Handler{
		Deps:    deps,
		notices: make(map[int64]string),
		payMu:   make(map[int64]*sync.Mutex),
	}
}

func (h *Handler) IsOpen() bool {
	return h.Lair != nil && h.Lair.IsOpen()
}

func (h *Handler) lockPay(charID int64) func() {
	h.mu.Lock()
	m := h.payMu[charID]
	if m == nil {
		m = &sync.Mutex{}
		h.payMu[charID] = m
	}
	h.mu.Unlock()
	m.Lock()
	return m.Unlock
}

func (h *Handler) conn(charID int64) *rtmp.Connection {
	if h.Server == nil || charID <= 0 {
		return nil
	}
	return h.Server.GetConnectionByCharacterID(strconv.FormatInt(charID, 10))
}

func (h *Handler) inBattle(charID int64, conn *rtmp.Connection) bool {
	return (conn != nil && conn.IsInBattle()) || (h.Battles != nil && h.Battles.IsCharacterInBattle(charID))
}

func (h *Handler) AddTo(list map[string]interface{}, mapID, _ int) {
	if !h.IsOpen() || mapID != appzombielair.EntryMapOutside || h.Data == nil {
		return
	}
	key := strconv.Itoa(appzombielair.EntryNPCID)
	if _, there := list[key]; there {
		return
	}
	npc := h.Data.GetNPC(appzombielair.EntryNPCID)
	if npc == nil {
		return
	}
	list[key] = map[string]interface{}{
		"nid":     appzombielair.EntryNPCID,
		"x":       int(npc.PosX),
		"y":       int(npc.PosY),
		"name":    npc.Name,
		"resCode": int64(npc.ResCode),
		"type":    int(npc.Type),
	}
}

func (h *Handler) Click(ctx *rtmp.RPCContext, charID int64, npcID int) bool {
	if ctx == nil || ctx.Connection == nil {
		return false
	}
	if appzombielair.IsRawSpawnTemplate(npcID) {
		midMsg(ctx.Connection, appzombielair.ErrGone.Error())
		return true
	}
	if npcID == appzombielair.EntryNPCID {
		h.clickGatekeeper(ctx, charID)
		return true
	}
	if appzombielair.IsGuideNPC(npcID) {
		h.clickGuide(ctx, charID, npcID)
		return true
	}
	return false
}

func (h *Handler) Script(ctx *rtmp.RPCContext, charID int64, funcID string) bool {
	if ctx == nil || ctx.Connection == nil {
		return false
	}
	switch funcID {
	case "zl_menu", "zl_ticket", "zl_enter", "zl_shop", "zl_rules",
		"zl_ex_char", "zl_ex_char_1", "zl_ex_char_all",
		"zl_ex_pet", "zl_ex_pet_1", "zl_ex_pet_all":
		h.execOutsideScript(ctx, charID, funcID)
		return true
	case "zl_in_guide", "zl_in_start", "zl_in_next", "zl_in_summon",
		"zl_in_leave_ask", "zl_in_leave_yes":
		h.execInsideScript(ctx, charID, funcID)
		return true
	default:
		return false
	}
}

func midMsg(conn *rtmp.Connection, text string) {
	if conn != nil && text != "" {
		_ = conn.SendCallback("onSystemMidMsg", text)
	}
}

func npcMsg(conn *rtmp.Connection, npcID int, text string) {
	if conn != nil && text != "" {
		_ = conn.SendCallback("onNpcMsg", npcID, text)
	}
}

func (h *Handler) npcName(npcID int, fallback string) string {
	if h.Data != nil {
		if tpl := h.Data.GetNPC(npcID); tpl != nil && tpl.Name != "" {
			return tpl.Name
		}
	}
	return fallback
}
