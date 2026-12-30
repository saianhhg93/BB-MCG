// Đấu Trường Tu La requests: the panel (dota... calls of the client), the two gate keepers on the field (2164, 2165) who heal and let players
// out, and the packs after the match. Shops, groups and trade are closed on the field, everybody fights alone for the camp.
package asura

import (
	"context"
	"strconv"
	"sync"
	"time"

	appasura "mcgame-server/internal/application/asura"
	appcombat "mcgame-server/internal/application/combat"
	appitem "mcgame-server/internal/application/item"
	"mcgame-server/internal/domain/activitytime"
	domain "mcgame-server/internal/domain/asura"
	domainchar "mcgame-server/internal/domain/character"
	combatdomain "mcgame-server/internal/domain/combat"
	"mcgame-server/internal/domain/eventfield"
	domaingroup "mcgame-server/internal/domain/group"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/infrastructure/rtmp"
	rtmputils "mcgame-server/internal/presentation/rtmp/utils"

	"go.uber.org/zap"
)

const (
	guideFunc = "asura_guide"
	healFunc  = "asura_heal"
	leaveFunc = "asura_leave"

	dailyTask  = "43"
	noteBusy   = "Hãy kết thúc trận đấu trước."
	noteFailed = "Không thể xử lý yêu cầu, vui lòng thử lại."
	guideText  = "1. 15:30 thứ bảy, người chơi cấp 80 trở lên bấm Bắt Đầu trong bảng Chiến Trường Tula để vào chờ, mỗi kênh tối đa 60 người. 16:00 cửa vào đóng lại, hệ thống chia Liên Quân và Ác Ma theo cấp.\n" +
		"2. Ba đường, mỗi đường mỗi phe có 2 tháp phòng ngự và một cửa thành. Ba cửa thành dùng chung máu. Phe nào mất thành trước thì thua. 18:00 thành nào còn nhiều máu hơn thì thắng.\n" +
		"3. Cứ 3 phút mỗi đường có thêm 5 binh sĩ mỗi phe. Cứ phá 2 tháp địch, binh sĩ phe mình tăng 1 cấp, cao nhất cấp 2.\n" +
		"4. Bấm nút PK rồi bấm vào người chơi, binh sĩ, tháp hoặc thành của địch để tấn công. Đến gần quân địch cũng bị tấn công. Sau mỗi trận bạn được bảo hộ 15 giây.\n" +
		"5. Thắng một trận với tháp phá 1/4 tháp, với thành phá 1/20 thành. Thua thì chỉ tính phần máu đã đánh. Giao chiến gần tháp thì mỗi lượt tháp bắn đối phương của phe mình.\n" +
		"6. Hạ binh sĩ được 1 điểm, phá tháp được 20 điểm. Điểm phe là tổng điểm cá nhân cộng số người chơi địch đã hạ.\n" +
		"7. Đứng ở vùng hồi phục của phe mình để hồi máu. Bị hạ thì sống lại ở đó.\n" +
		"8. Phe thắng nhận Túi Quà Chiến Ca Khải Hoàn, phe thua nhận Túi Quà Mạt Binh Lịch Mã. 10 hạng đầu có từ 30 điểm nhận Túi Quà Vinh Quang Cường Giả. Nhận trước 16:00 thứ bảy tuần sau."
)

var campNames = [3]string{"", "Liên Quân", "Ác Ma"}

type Line struct {
	ID   int
	Name string
}

type Scenes interface {
	TransportPlayer(charID int64, mapID, x, y int) bool
}

type Places interface {
	GetSafePoint(mapID int) (int, int)
}

type Groups interface {
	GetGroupByMember(ctx context.Context, charID int64) (*domaingroup.Group, error)
}

type Characters interface {
	GetByID(ctx context.Context, id int64) (*domainchar.Character, error)
}

type Duels interface {
	StartTeamBattle(ctx context.Context, teamA, teamB []int64, mapID, channelID int) (*combatdomain.Battle, error)
}

type Battles interface {
	IsCharacterInBattle(charID int64) bool
	StartStageBattle(ctx context.Context, roster []int64, mapID, channelID int, enemies []appcombat.NPCTemplateData, playerInFront bool, boss *combatdomain.BossContext) (*combatdomain.Battle, error)
}

type Healer interface {
	HealFree(ctx context.Context, conn *rtmp.Connection, npcID int) error
}

type GameData interface {
	GetNPC(id int) *models.NpcTemplate
}

type Daily interface {
	RecordTask(ctx context.Context, charID int64, taskID string, countDelta int) error
}

type Bag interface {
	BuildClientItemDTO(it *domainitem.Item) map[string]interface{}
}

type Deps struct {
	War     *appasura.Service
	Chars   Characters
	Bag     Bag
	Groups  Groups
	Duels   Duels
	Battles Battles
	Healer  Healer
	Scenes  Scenes
	Places  Places
	Data    GameData
	Daily   Daily
	Closed  func(mapID int) bool
	Lines   func() []Line
	Server  *rtmp.Server
	Logger  *zap.Logger
}

type Handler struct {
	Deps
	gate    sync.Mutex
	said    string
	empty   map[string]bool
	seen    map[uint32]time.Time
	shown   map[uint32]bool
	bathed  map[int64]time.Time
	mu      sync.Mutex
	duels   map[string]domain.Contest
	parcels map[int64][]string
	guarded map[int64]time.Time
}

func NewHandler(deps Deps) *Handler {
	if deps.Logger == nil {
		deps.Logger = zap.NewNop()
	}
	return &Handler{Deps: deps, empty: map[string]bool{}, seen: map[uint32]time.Time{}, shown: map[uint32]bool{}, bathed: map[int64]time.Time{},
		duels: map[string]domain.Contest{}, parcels: map[int64][]string{}, guarded: map[int64]time.Time{}}
}

func (h *Handler) RegisterHandlers(dispatcher *rtmp.RPCDispatcher) {
	dispatcher.Register("dotaGotoMap", h.GotoMap)
	dispatcher.Register("dotaPlayerVSNPC", h.PlayerVSNPC)
	dispatcher.Register("dotaGetPanelData", h.GetPanelData)
	dispatcher.Register("dotaGetRankAward", h.award(appasura.ForRank))
	dispatcher.Register("dotaGetWinAward", h.award(appasura.ForWin))
	dispatcher.Register("dotaGetLossAward", h.award(appasura.ForLoss))
}

func (h *Handler) conn(charID int64) *rtmp.Connection {
	return h.Server.GetConnectionByCharacterID(strconv.FormatInt(charID, 10))
}

func (h *Handler) fighting(charID int64, conn *rtmp.Connection) bool {
	return conn != nil && conn.IsInBattle() || h.Battles.IsCharacterInBattle(charID)
}

func (h *Handler) lines() []Line {
	const first, wanted = 3, 5
	lines := h.Lines()
	if len(lines) >= wanted {
		return lines[first:wanted]
	}
	return lines[max(0, len(lines)-domain.MaxArenas):]
}

func (h *Handler) arenaOf(channelID int) int {
	for i, l := range h.lines() {
		if l.ID == channelID {
			return i
		}
	}
	return -1
}

func onField(conn *rtmp.Connection) bool {
	mapID, _ := conn.GetSceneInfo()
	return mapID == domain.MapID
}

func note(conn *rtmp.Connection, text string) {
	if conn != nil {
		_ = conn.SendCallback("onSystemMidMsgOrNote", text)
	}
}

func reason(err error) string { return appitem.RefusalText(err, noteFailed) }

func player(ctx *rtmp.RPCContext) int64 {
	if ctx == nil || ctx.Connection == nil {
		return 0
	}
	return ctx.Connection.GetCharacterID()
}

func (h *Handler) GotoMap(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if charID := player(ctx); charID > 0 {
		if refusal := h.enter(ctx, charID); refusal != "" {
			note(ctx.Connection, refusal)
		}
	}
	return nil, nil
}

func (h *Handler) PlayerVSNPC(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID := player(ctx)
	if charID <= 0 || len(args) < 1 {
		return nil, nil
	}
	id, ok := unitID(args[0])
	if !ok {
		return nil, nil
	}
	h.gate.Lock()
	defer h.gate.Unlock()
	if refusal := h.strike(ctx.Context, charID, ctx.Connection, id); refusal != "" {
		note(ctx.Connection, refusal)
	}
	return nil, nil
}

func unitID(raw interface{}) (int, bool) {
	switch v := raw.(type) {
	case float64:
		return int(v), true
	case int:
		return v, true
	}
	return 0, false
}

func (h *Handler) award(prize appasura.Prize) rtmp.HandlerFunc {
	return func(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
		charID := player(ctx)
		if charID <= 0 {
			return nil, nil
		}
		ledger, err := h.War.Claim(ctx.Context, charID, prize)
		if err != nil {
			note(ctx.Connection, reason(err))
			return nil, nil
		}
		rtmputils.SendLedger(ctx.Connection, ledger, h.Bag.BuildClientItemDTO)
		note(ctx.Connection, "Nhận thưởng Chiến Trường Tula thành công!")
		return nil, nil
	}
}

func (h *Handler) Click(ctx *rtmp.RPCContext, _ int64, npcID int) bool {
	if npcID != domain.WestGate && npcID != domain.EastGate || !onField(ctx.Connection) {
		return false
	}
	name, text := "Sứ Giả Dịch Chuyển", "Ta trị thương miễn phí và đưa ngươi về Đông Huyền Thành."
	if npc := h.Data.GetNPC(npcID); npc != nil && npc.Name != "" {
		name = npc.Name
	}
	options := []map[string]interface{}{{"label": "Trị thương", "func": healFunc}, {"label": "Rời chiến trường", "func": leaveFunc}, {"label": "Tìm hiểu Chiến Trường Tula", "func": guideFunc}}
	if err := ctx.Connection.SendCallbackSync("onList", npcID, name, text, options); err != nil {
		h.Logger.Warn("asura menu not sent", zap.Int("npc_id", npcID), zap.Error(err))
	}
	return true
}

func (h *Handler) Script(ctx *rtmp.RPCContext, charID int64, funcID string) bool {
	refusal := ""
	switch funcID {
	case guideFunc:
		_ = ctx.Connection.SendCallback("a", activitytime.Text(activitytime.Asura, guideText))
	case healFunc:
		refusal = h.heal(ctx, charID)
	case leaveFunc:
		refusal = h.leave(ctx, charID)
	default:
		return false
	}
	if refusal != "" {
		_ = ctx.Connection.SendCallback("onNpcMsg", domain.WestGate, refusal)
	}
	return true
}

func (h *Handler) Forbids(ctx *rtmp.RPCContext) bool {
	if !eventfield.ClosedToSolo(ctx.Method) || ctx.Connection == nil || !onField(ctx.Connection) {
		return false
	}
	note(ctx.Connection, "Trong Chiến Trường Tula không thể dùng Shop, lập nhóm hay giao dịch.")
	return true
}
