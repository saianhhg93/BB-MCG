// Chu Ma Điện conversations: the envoy at Tử Tức Đảo (1776), the envoy inside (1778), and clicks on monsters and chests.
package demonhall

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"

	appcombat "mcgame-server/internal/application/combat"
	appdemonhall "mcgame-server/internal/application/demonhall"
	appitem "mcgame-server/internal/application/item"
	"mcgame-server/internal/domain/activitytime"
	combatdomain "mcgame-server/internal/domain/combat"
	domain "mcgame-server/internal/domain/demonhall"
	domaingroup "mcgame-server/internal/domain/group"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

const (
	enterPrefix = "chu_ma_dien_enter_"
	guidePrefix = "chu_ma_dien_guide_"
	leaveMenu   = "chu_ma_dien_leave"
	leaveYes    = "chu_ma_dien_leave_yes"
	leaveNo     = "chu_ma_dien_leave_no"
	noteBusy    = "Hãy kết thúc trận đấu trước."
	noteFailed  = "Không thể xử lý yêu cầu, vui lòng thử lại."
	noteOutside = "Bạn không có tên trong Chu Ma Điện hôm nay."
	guideText   = "1. 13:00-13:05 mỗi ngày tại " + domain.ChannelName + ", nhóm từ 3 người cấp 120 trở lên có thể vào Chu Ma Điện, mỗi ngày chỉ nhận 5 nhóm (đề nghị đi đủ 5 người).\n" +
		"2. Mỗi người chỉ được vào 1 lần mỗi ngày. Đã rời đi thì không thể vào lại trong ngày hôm đó. Nếu rớt mạng, hãy đăng nhập lại và chuyển về " + domain.ChannelName + " để đi tiếp.\n" +
		"3. 13:07 yêu ma xuất hiện và có thể chủ động tập kích. 13:15 Thống Lĩnh Ma Điện xuất hiện, quái bị hạ sẽ trở lại sau 5 phút.\n" +
		"4. 13:35 Thống Lĩnh đợt một biến mất, trận chưa xong sẽ không có thưởng. Chu Ma Vương và Thống Lĩnh đợt hai xuất hiện, phải hạ Chu Ma Vương trước 14:00.\n" +
		"5. Chu Ma Vương gục ngã thì mọi yêu ma tháo chạy và bảo rương xuất hiện trong 5 phút. Mỗi người mở được 1 bảo rương rồi rời khỏi Chu Ma Điện."
)

type Scenes interface {
	TransportPlayer(charID int64, mapID, x, y int) bool
}

type Places interface {
	GetSafePoint(mapID int) (int, int)
}

type Groups interface {
	GetGroupByMember(ctx context.Context, charID int64) (*domaingroup.Group, error)
}

type Battles interface {
	StartStageBattle(ctx context.Context, roster []int64, mapID, channelID int, enemies []appcombat.NPCTemplateData, playerInFront bool, bossCtx *combatdomain.BossContext) (*combatdomain.Battle, error)
	IsCharacterInBattle(charID int64) bool
}

type GameData interface {
	GetNPC(id int) *models.NpcTemplate
	GetItem(id int) *models.ItemTemplateTemplate
}

type LevelUps interface {
	EmitLevelUp(ctx context.Context, charID int64, oldLevel, newLevel int)
}

type Deps struct {
	Hall    *appdemonhall.Service
	Chars   appdemonhall.Characters
	Items   *appitem.Service
	Groups  Groups
	Battles Battles
	Scenes  Scenes
	Places  Places
	Data    GameData
	Levels  LevelUps
	Server  *rtmp.Server
	Logger  *zap.Logger
}

type Handler struct {
	Deps
	gate       sync.Mutex
	mu         sync.Mutex
	shown      map[int]appdemonhall.Spawn
	parcels    map[int64]parcel
	astray     map[int64]time.Time
	lastAmbush time.Time
	said       map[string]bool
}

func NewHandler(deps Deps) *Handler {
	if deps.Logger == nil {
		deps.Logger = zap.NewNop()
	}
	return &Handler{Deps: deps, shown: map[int]appdemonhall.Spawn{}, parcels: map[int64]parcel{}, astray: map[int64]time.Time{}, said: map[string]bool{}}
}

func (h *Handler) conn(charID int64) *rtmp.Connection {
	return h.Server.GetConnectionByCharacterID(strconv.FormatInt(charID, 10))
}

func (h *Handler) fighting(charID int64, conn *rtmp.Connection) bool {
	return conn != nil && conn.IsInBattle() || h.Battles.IsCharacterInBattle(charID)
}

func inHall(conn *rtmp.Connection) bool {
	mapID, _ := conn.GetSceneInfo()
	return mapID == domain.MapID && conn.GetChannelID() == domain.ChannelID
}

func (h *Handler) npcName(npcID int) string {
	if npc := h.Data.GetNPC(npcID); npc != nil && npc.Name != "" {
		return npc.Name
	}
	return "Chu Ma Điện"
}

func (h *Handler) itemName(id int) string {
	if tpl := h.Data.GetItem(id); tpl != nil && tpl.Name != "" {
		return tpl.Name
	}
	return fmt.Sprintf("vật phẩm %d", id)
}

func (h *Handler) menu(ctx *rtmp.RPCContext, npcID int, text string, choices ...string) {
	options := make([]map[string]interface{}, 0, len(choices)/2)
	for i := 0; i+1 < len(choices); i += 2 {
		options = append(options, map[string]interface{}{"label": choices[i], "func": choices[i+1]})
	}
	if err := ctx.Connection.SendCallbackSync("onList", npcID, h.npcName(npcID), text, options); err != nil {
		h.Logger.Warn("demon hall menu not sent", zap.Int("npc_id", npcID), zap.Error(err))
	}
}

func say(ctx *rtmp.RPCContext, npcID int, text string) {
	_ = ctx.Connection.SendCallback("onNpcMsg", npcID, text)
}

func note(conn *rtmp.Connection, text string) {
	if conn != nil && text != "" {
		_ = conn.SendCallback("onSystemMidMsgOrNote", text)
	}
}

func reason(err error) string { return appitem.RefusalText(err, noteFailed) }

func (h *Handler) Click(ctx *rtmp.RPCContext, charID int64, npcID int) bool {
	switch {
	case npcID == domain.EnvoyNPC:
		h.menu(ctx, npcID, "Ma Vương lăm le xâm chiếm Đại Lục Vô Ưu, các dũng sĩ cấp độ 120 trở lên hãy nhanh chóng chuẩn bị đánh đuổi bọn ma quái này.",
			"Vào Chu Ma Điện", enterPrefix+strconv.Itoa(npcID), "Tìm hiểu Chu Ma Điện", guidePrefix+strconv.Itoa(npcID))
	case npcID == domain.KeeperNPC:
		h.menu(ctx, npcID, "Ta có thể đưa ngươi rời khỏi đây.", "Rời Chu Ma Điện", leaveMenu, "Tìm hiểu Chu Ma Điện", guidePrefix+strconv.Itoa(npcID))
	case appdemonhall.IsMonster(npcID):
		h.challenge(ctx, charID, npcID)
	case appdemonhall.IsChest(npcID):
		h.openChest(ctx, charID, npcID)
	default:
		return false
	}
	return true
}

func (h *Handler) Script(ctx *rtmp.RPCContext, charID int64, funcID string) bool {
	switch {
	case strings.HasPrefix(funcID, enterPrefix):
		h.enter(ctx, charID)
	case strings.HasPrefix(funcID, guidePrefix):
		_ = ctx.Connection.SendCallback("a", activitytime.Text(activitytime.DemonHall, guideText))
	case funcID == leaveMenu:
		h.menu(ctx, domain.KeeperNPC, "Đã rời đi thì hôm nay không thể vào lại Chu Ma Điện. Ngươi chắc chắn chứ?", "Rời đi", leaveYes, "Ở lại", leaveNo)
	case funcID == leaveYes:
		h.leave(ctx, charID)
	case funcID == leaveNo:
	default:
		return false
	}
	return true
}
