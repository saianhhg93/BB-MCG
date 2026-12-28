// Ảo Ma Tháp conversations: the keeper outside, the transporter inside, the guardian of the floor, and what each choice does.
package tower

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"sync"

	appchar "mcgame-server/internal/application/character"
	appcombat "mcgame-server/internal/application/combat"
	"mcgame-server/internal/application/dungeonrun"
	appgroup "mcgame-server/internal/application/group"
	appitem "mcgame-server/internal/application/item"
	apptower "mcgame-server/internal/application/tower"
	combatdomain "mcgame-server/internal/domain/combat"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

const (
	noteOutside = "Bạn không ở trong Ảo Ma Tháp."
	noteBusy    = "Hãy kết thúc trận đấu trước."
	noteFailed  = "Không thể lưu tiến độ, vui lòng thử lại."
	noteTop     = "Bạn đã lên tới tầng cao nhất. Hãy tái thiết lập tiến độ để khiêu chiến lại từ tầng 1."
)

type Transporter interface {
	TransportPlayer(charID int64, mapID, x, y int) bool
}

type SafePoints interface {
	GetSafePoint(mapID int) (int, int)
}

type BattleStarter interface {
	StartStageBattle(ctx context.Context, roster []int64, mapID, channelID int, enemies []appcombat.NPCTemplateData, playerInFront bool, bossCtx *combatdomain.BossContext) (*combatdomain.Battle, error)
	IsCharacterInBattle(charID int64) bool
}

type Resetter interface {
	ResetTower(ctx *rtmp.RPCContext) string
}

type GameData interface {
	GetNPC(id int) *models.NpcTemplate
	GetItem(id int) *models.ItemTemplateTemplate
}

type Deps struct {
	Tower   *apptower.Service
	Runs    *dungeonrun.Service
	Groups  *appgroup.Service
	Chars   *appchar.Service
	Items   *appitem.Service
	Battles BattleStarter
	Scenes  Transporter
	Places  SafePoints
	Reset   Resetter
	Data    GameData
	Server  *rtmp.Server
	Logger  *zap.Logger
}

type Handler struct {
	Deps
	mu      sync.Mutex
	parcels map[int64]parcel
	busy    map[int64]bool
}

func NewHandler(deps Deps) *Handler {
	if deps.Logger == nil {
		deps.Logger = zap.NewNop()
	}
	return &Handler{Deps: deps, parcels: make(map[int64]parcel), busy: make(map[int64]bool)}
}

func (h *Handler) conn(charID int64) *rtmp.Connection {
	if h.Server == nil || charID <= 0 {
		return nil
	}
	return h.Server.GetConnectionByCharacterID(strconv.FormatInt(charID, 10))
}

func (h *Handler) hold(charID int64) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.busy[charID] {
		return false
	}
	h.busy[charID] = true
	return true
}

func (h *Handler) release(charID int64) {
	h.mu.Lock()
	delete(h.busy, charID)
	h.mu.Unlock()
}

func (h *Handler) name(npcID int) string {
	if h.Data != nil {
		if npc := h.Data.GetNPC(npcID); npc != nil && npc.Name != "" {
			return npc.Name
		}
	}
	return apptower.Name
}

func option(label, script string, npcID int) map[string]interface{} {
	return map[string]interface{}{"label": label, "func": fmt.Sprintf("hmt_%s_%d", script, npcID)}
}

func (h *Handler) list(ctx *rtmp.RPCContext, npcID int, title, content string, options ...map[string]interface{}) {
	if err := ctx.Connection.SendCallbackSync("onList", npcID, title, content, options); err != nil {
		h.Logger.Error("tower menu not sent", zap.Int("npc_id", npcID), zap.Error(err))
	}
}

func say(ctx *rtmp.RPCContext, npcID int, text string) {
	if text != "" {
		_ = ctx.Connection.SendCallback("onNpcMsg", npcID, text)
	}
}

func (h *Handler) ClickNPC(ctx *rtmp.RPCContext, npcID int) bool {
	switch npcID {
	case apptower.KeeperNPC:
		h.list(ctx, npcID, h.name(npcID), "Ảo Ma Tháp dẫn đến ma giới, kẻ có năng lực có thể đến đây tu luyện. Cấp 60 trở lên có thể vào Tháp khiêu chiến.\nMỗi tuần có 1 lượt dùng 999 vàng tái thiết lập tiến độ khiêu chiến ở tầng 1 (cần nhận thưởng và thoát phòng tu luyện). 0 giờ thứ 2 hàng tuần sẽ bắt đầu lại tuần mới",
			option("Khiêu chiến Ảo Ma Tháp", "challenge_start", npcID),
			option("Khiêu chiến dạng thử thách (EXP gấp đôi)", "challenge_goal", npcID),
			option("Bảng xếp hạng tuần này", "rank", npcID),
			option("Tái thiết lập tiến độ Ảo Ma Tháp", "reset_confirm", npcID),
			option("Hướng dẫn Ảo Ma Tháp", "guide", npcID))
	case apptower.TransportNPC:
		h.list(ctx, npcID, h.name(npcID), "Theo lệnh của Ma Vương, ta phụ trách dịch chuyển trong Ảo Ma Tháp, chỉ có người đánh bại Ma Ảnh ở tầng này mới có thể lên tầng cao hơn",
			option("Lên tầng tiếp theo", "tele_generic", npcID),
			option("Vào Ảo Ma Tháp tầng 252", "trans_252", npcID),
			option("Xem thông tin vượt tháp", "tower_info", npcID),
			option("Lưu và thoát tháp", "exit", npcID))
	default:
		return false
	}
	return true
}

func (h *Handler) ClickSpawn(ctx *rtmp.RPCContext, _ int64, spawn dungeonrun.Spawn) interface{} {
	h.list(ctx, spawn.ID, h.name(spawn.NPCID), fmt.Sprintf("Ta phụng lệnh Ma Vương canh giữ tầng %d, nhận lời khiêu chiến của ngươi", spawn.Slot),
		option("Xin chỉ giáo", "guardian_fight", spawn.ID),
		option("Ta cần chuẩn bị đã", "cancel", spawn.ID))
	return nil
}

func cut(funcID string) (string, int) {
	rest := strings.TrimPrefix(funcID, "hmt_")
	at := strings.LastIndex(rest, "_")
	if at < 0 {
		return rest, 0
	}
	id, err := strconv.Atoi(rest[at+1:])
	if err != nil {
		return rest, 0
	}
	return rest[:at], id
}

func (h *Handler) RunScript(ctx *rtmp.RPCContext, charID int64, funcID string) bool {
	if !strings.HasPrefix(funcID, "hmt_") {
		return false
	}
	if !h.hold(charID) {
		return true
	}
	defer h.release(charID)
	script, npcID := cut(funcID)
	switch script {
	case "challenge_start":
		h.Enter(ctx, charID, npcID, false)
	case "challenge_goal":
		h.offerGoal(ctx, charID, npcID)
	case "challenge_yes":
		h.Enter(ctx, charID, npcID, true)
	case "rank":
		h.showRanks(ctx)
	case "reset_confirm":
		h.list(ctx, npcID, h.name(npcID), "Tái thiết lập tốn 999 vàng, mỗi tuần 1 lần. Tầng đang khiêu chiến quay về tầng 1, tầng cao nhất từng đạt vẫn được giữ để tu luyện. Đồng ý chứ?",
			option("Đồng ý", "reset_yes", npcID), option("Để sau", "cancel", npcID))
	case "reset_yes":
		if h.Reset != nil {
			say(ctx, npcID, h.Reset.ResetTower(ctx))
		}
	case "guide":
		_ = ctx.Connection.SendCallback("a", guide)
	case "guardian_fight":
		h.fight(ctx, charID, npcID)
	case "tele_generic":
		h.ascend(ctx, charID, npcID)
	case "trans_252":
		h.jump(ctx, charID, npcID)
	case "tower_info":
		h.showInfo(ctx, charID)
	case "exit":
		h.leave(ctx, charID, npcID, false)
	case "exit_yes":
		h.leave(ctx, charID, npcID, true)
	}
	return true
}

func (h *Handler) offerGoal(ctx *rtmp.RPCContext, charID int64, npcID int) {
	char, err := h.Chars.GetByID(ctx.Context, charID)
	if err != nil || char == nil {
		say(ctx, npcID, noteFailed)
		return
	}
	if char.Level < apptower.MinLevel {
		say(ctx, npcID, fmt.Sprintf("Cần đạt cấp %d trở lên để vào %s.", apptower.MinLevel, apptower.Name))
		return
	}
	goal := apptower.GoalFor(char.Level)
	h.list(ctx, npcID, h.name(npcID), fmt.Sprintf("Dạng thử thách: hạ %d Ma Ảnh trong %d phút thì nhận EXP gấp đôi của cả %d tầng. Rời tháp hoặc hết giờ trước đó thì không có EXP tầng. Tầng đã vượt vẫn được lưu.", goal, apptower.RunMinutes, goal),
		option("Bắt đầu thử thách", "challenge_yes", npcID), option("Để sau", "cancel", npcID))
}

func (h *Handler) showRanks(ctx *rtmp.RPCContext) {
	ranks, err := h.Tower.Ranks(ctx.Context)
	if err != nil {
		h.Logger.Error("tower ranking not read", zap.Error(err))
		_ = ctx.Connection.SendCallback("a", "Không đọc được bảng xếp hạng, vui lòng thử lại.")
		return
	}
	lines := []string{"Tầng cao nhất đạt được trong tuần này (làm mới lúc 0 giờ thứ 2):"}
	for i, rank := range ranks {
		lines = append(lines, fmt.Sprintf("%d. %s (cấp %d): tầng %d", i+1, rank.Name, rank.Level, rank.Floor))
	}
	if len(ranks) == 0 {
		lines = append(lines, "Chưa có ai vượt tầng nào.")
	}
	_ = ctx.Connection.SendCallback("a", strings.Join(lines, "\n"))
}

func (h *Handler) showInfo(ctx *rtmp.RPCContext, charID int64) {
	rec, err := h.Tower.Record(ctx.Context, charID)
	if err != nil {
		h.Logger.Error("tower record not read", zap.Int64("char_id", charID), zap.Error(err))
		_ = ctx.Connection.SendCallback("a", "Không đọc được tiến độ, vui lòng thử lại.")
		return
	}
	week := 0
	if rec.WeekKey == h.Tower.WeekKey() {
		week = rec.WeekBest
	}
	lines := []string{fmt.Sprintf("Số tầng đã khiêu chiến: %d", rec.Cleared), fmt.Sprintf("Tầng cao nhất từng đạt: %d", rec.Best), fmt.Sprintf("Tầng cao nhất tuần này: %d", week)}
	if run, c, ok := h.Tower.ClimbFor(charID); ok {
		lines = append(lines, fmt.Sprintf("Đang ở tầng %d, còn %d phút", c.Floor, int(run.EndAt.Sub(h.Runs.Now()).Minutes())))
		if c.Goal > 0 {
			lines = append(lines, fmt.Sprintf("Thử thách: %d/%d tầng", min(c.Wins, c.Goal), c.Goal))
		}
	}
	_ = ctx.Connection.SendCallback("a", strings.Join(lines, "\n"))
}
