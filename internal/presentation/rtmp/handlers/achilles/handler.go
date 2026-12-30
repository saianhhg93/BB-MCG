// Trận Chiến Achilles conversations: Quản Lý Liên Đấu Server (1522) in Quyến Cố Thành takes the fee and lets players in, Dịch Chuyển Chiến
// Trường (1523) in the arena heals for free and lets them out. Shops, groups and trade are closed inside.
package achilles

import (
	"context"
	"math/rand"
	"strconv"
	"sync"
	"time"

	appachilles "mcgame-server/internal/application/achilles"
	appbuff "mcgame-server/internal/application/buff"
	appitem "mcgame-server/internal/application/item"
	domain "mcgame-server/internal/domain/achilles"
	combatdomain "mcgame-server/internal/domain/combat"
	domaingroup "mcgame-server/internal/domain/group"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

const (
	enterFunc = "achilles_enter"
	guideFunc = "achilles_guide"
	healFunc  = "achilles_heal"
	leaveFunc = "achilles_leave"

	noteBusy   = "Hãy kết thúc trận đấu trước."
	noteFailed = "Không thể xử lý yêu cầu, vui lòng thử lại."
	noteClosed = "Chiến Trường Achilles chỉ mở từ 19:00 đến 22:00 thứ bảy."
	guideText  = "1. 19:00-22:00 thứ bảy, người chơi cấp 50 trở lên ở kênh đầu tiên gặp Quản Lý Liên Đấu Server ở Quyến Cố Thành để vào Chiến Trường Achilles. Mỗi lần vào tốn 10.000 Bạc.\n" +
		"2. Đấu cặp: cứ 2 phút hệ thống ghép những người chơi có cấp gần nhau để đấu 1 chọi 1. Sau trận bạn bị Mệt Mỏi 1 phút và không bị ghép cặp. Thắng được (cấp đối thủ / 10) Điểm Đấu Trường và 1 Huy chương Achilles, thua được 2 điểm.\n" +
		"3. Truy sát: bấm nút PK vào người chơi khác để tấn công ngay. Mỗi lần tốn 1 Gai Achilles dù thắng hay thua, tối đa 5 lần với cùng một người. Người thắng được thưởng như đấu cặp, người thua không được gì.\n" +
		"4. Sau mọi trận đấu bạn được Bảo Hộ Tấn Công 20 giây, không ai truy sát được.\n" +
		"5. Anh Hùng Bảng xếp hạng theo tổng số trận thắng. Từ trận truy sát thắng thứ 51 trở đi không được tính thêm.\n" +
		"6. Trong chiến trường không thể dùng Shop, lập nhóm hay giao dịch. Hãy mua sẵn Gai Achilles ở Shop Điểm Thưởng Giác Đấu."
)

var closedInside = map[string]bool{
	"buyItemClient": true, "buyAmountItemClient": true, "buySystemItemClient": true, "buySystemItemMulti": true, "buyVipShopItem": true,
	"buyLimitTimeItem": true, "openShopDirect": true, "clickShop": true, "newTrade": true, "pkInvite": true,
	"groupInvite": true, "groupJoin": true, "groupAdd": true, "groupRequest": true, "reqAddGroup": true,
}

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

type Duels interface {
	StartTeamBattle(ctx context.Context, teamA, teamB []int64, mapID, channelID int) (*combatdomain.Battle, error)
}

type Battles interface {
	IsCharacterInBattle(charID int64) bool
}

type Healer interface {
	HealFree(ctx context.Context, conn *rtmp.Connection, npcID int) error
}

type GameData interface {
	GetNPC(id int) *models.NpcTemplate
}

type Deps struct {
	Arena   *appachilles.Service
	Chars   appachilles.Characters
	Items   *appitem.Service
	Buffs   *appbuff.Service
	Groups  Groups
	Duels   Duels
	Battles Battles
	Healer  Healer
	Scenes  Scenes
	Places  Places
	Data    GameData
	Lines   func() []Line
	Shuffle func(n int, swap func(i, j int))
	Server  *rtmp.Server
	Logger  *zap.Logger
}

type Handler struct {
	Deps
	gate    sync.Mutex
	round   int
	said    string
	boarded map[uint32]bool
	mu      sync.Mutex
	duels   map[string]duel
	parcels map[int64][]parcel
	tired   map[int64]time.Time
	guarded map[int64]time.Time
}

func NewHandler(deps Deps) *Handler {
	if deps.Logger == nil {
		deps.Logger = zap.NewNop()
	}
	if deps.Shuffle == nil {
		deps.Shuffle = rand.Shuffle
	}
	return &Handler{Deps: deps, boarded: map[uint32]bool{}, duels: map[string]duel{}, parcels: map[int64][]parcel{},
		tired: map[int64]time.Time{}, guarded: map[int64]time.Time{}}
}

func (h *Handler) conn(charID int64) *rtmp.Connection {
	return h.Server.GetConnectionByCharacterID(strconv.FormatInt(charID, 10))
}

func (h *Handler) fighting(charID int64, conn *rtmp.Connection) bool {
	return conn != nil && conn.IsInBattle() || h.Battles.IsCharacterInBattle(charID)
}

func (h *Handler) line() (Line, bool) {
	lines := h.Lines()
	if len(lines) == 0 {
		return Line{}, false
	}
	return lines[0], true
}

func inside(conn *rtmp.Connection) bool {
	mapID, _ := conn.GetSceneInfo()
	return mapID == domain.MapID
}

func (h *Handler) inArena(conn *rtmp.Connection) bool {
	line, ok := h.line()
	return ok && conn != nil && inside(conn) && conn.GetChannelID() == line.ID
}

func note(conn *rtmp.Connection, text string) {
	if conn != nil {
		_ = conn.SendCallback("onSystemMidMsgOrNote", text)
	}
}

func reason(err error) string { return appitem.RefusalText(err, noteFailed) }

func (h *Handler) menu(ctx *rtmp.RPCContext, npcID int, text string, choices ...string) {
	options := make([]map[string]interface{}, 0, len(choices)/2)
	for i := 0; i+1 < len(choices); i += 2 {
		options = append(options, map[string]interface{}{"label": choices[i], "func": choices[i+1]})
	}
	name := "Trận Chiến Achilles"
	if npc := h.Data.GetNPC(npcID); npc != nil && npc.Name != "" {
		name = npc.Name
	}
	if err := ctx.Connection.SendCallbackSync("onList", npcID, name, text, options); err != nil {
		h.Logger.Warn("achilles menu not sent", zap.Int("npc_id", npcID), zap.Error(err))
	}
}

func (h *Handler) Click(ctx *rtmp.RPCContext, _ int64, npcID int) bool {
	switch npcID {
	case domain.MasterNPC:
		h.menu(ctx, npcID, "Chiến Trường Achilles mở 19:00-22:00 thứ bảy hàng tuần cho dũng sĩ từ cấp 50. Mỗi lần vào tốn 10.000 Bạc.",
			"Vào Chiến Trường Achilles", enterFunc, "Tìm hiểu Trận Chiến Achilles", guideFunc)
	case domain.GateNPC:
		h.menu(ctx, npcID, "Ta trị thương miễn phí cho mọi dũng sĩ. Nếu rời chiến trường, muốn vào lại phải trả phí lần nữa.",
			"Trị thương", healFunc, "Rời chiến trường", leaveFunc, "Tìm hiểu Trận Chiến Achilles", guideFunc)
	default:
		return false
	}
	return true
}

func (h *Handler) Script(ctx *rtmp.RPCContext, charID int64, funcID string) bool {
	refusal, speaker := "", domain.MasterNPC
	if inside(ctx.Connection) {
		speaker = domain.GateNPC
	}
	switch funcID {
	case enterFunc:
		refusal = h.enter(ctx, charID)
	case guideFunc:
		_ = ctx.Connection.SendCallback("a", guideText)
	case healFunc:
		refusal = h.heal(ctx, charID)
	case leaveFunc:
		refusal = h.leave(ctx, charID)
	default:
		return false
	}
	if refusal != "" {
		_ = ctx.Connection.SendCallback("onNpcMsg", speaker, refusal)
	}
	return true
}

func (h *Handler) Forbids(ctx *rtmp.RPCContext) bool {
	if !closedInside[ctx.Method] || ctx.Connection == nil || !inside(ctx.Connection) {
		return false
	}
	note(ctx.Connection, "Trong Chiến Trường Achilles không thể dùng Shop, lập nhóm hay giao dịch.")
	return true
}
