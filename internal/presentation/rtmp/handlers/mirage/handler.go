// Ảo Cảnh Tầm Bảo conversations: Sứ Giả Ảo Cảnh in the city (2071), the envoys of the waiting rooms (2068-2070), the two envoys of every
// floor and the one on top (2075). Monsters and chests are clicked on the floors themselves.
package mirage

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"

	appbuff "mcgame-server/internal/application/buff"
	appcombat "mcgame-server/internal/application/combat"
	appitem "mcgame-server/internal/application/item"
	appmirage "mcgame-server/internal/application/mirage"
	"mcgame-server/internal/domain/activitytime"
	combatdomain "mcgame-server/internal/domain/combat"
	domaingroup "mcgame-server/internal/domain/group"
	domain "mcgame-server/internal/domain/mirage"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

const (
	roomPrefix = "enter_waiting_room_"
	prizeFunc  = "receive_room_ranking_reward"
	guideFunc  = "waiting_room_guide"
	startFunc  = "mirage_start"
	upFunc     = "mirage_up"
	downFunc   = "mirage_down"
	leaveFunc  = "mirage_leave"
	leaveYes   = "mirage_leave_yes"
	closeFunc  = "mirage_close"
	lurePrefix = "mirage_lure_"

	noteBusy    = "Hãy kết thúc trận đấu trước."
	noteFailed  = "Không thể xử lý yêu cầu, vui lòng thử lại."
	noteLeader  = "Chỉ nhóm trưởng mới có thể làm việc này."
	noteOutside = "Bạn không tham gia Ảo Cảnh Tầm Bảo."
	noteNotYet  = "Ảo Cảnh mở từ 15:30 đến 17:00, hãy đợi thêm."
	guideText   = "1. 15:00-15:30 chủ nhật, cách tuần một lần, người chơi cấp 50 trở lên gặp Sứ Giả Ảo Cảnh ở Đông Huyền Thành để vào phòng chờ. Có 3 phòng chờ, có thể lập nhóm trong phòng.\n" +
		"2. 15:30-17:00 nói chuyện với sứ giả trong phòng chờ để vào tầng 1. Ảo Cảnh có 20 tầng, thắng ít nhất một trận ở tầng hiện tại thì mới được đưa lên tầng trên. Sứ giả đôi khi đưa nhầm bạn xuống một tầng.\n" +
		"3. Quái vật cho kinh nghiệm, bạc khóa, chìa khóa và bùa phép. Chìa khóa và bùa phép vào túi nhóm trưởng, chỉ nhóm trưởng dùng được, chỉ dùng trong Ảo Cảnh và hết hạn sau 90 phút.\n" +
		"4. Bảo rương xuất hiện từ 15:35 và được thay mới mỗi 10 phút, tầng càng cao rương càng quý. Chìa Khóa Đồng mở Rương Đồng, Chìa Khóa Bạc mở Rương Bạc và Đồng, Chìa Khóa Vàng mở mọi rương. Mọi người trong nhóm ở cùng tầng đều nhận được vật phẩm giống nhau.\n" +
		"5. Thứ hạng tính theo thời gian lên tới tầng 20. Sau 17:00 hãy gặp Sứ Giả Ảo Cảnh để nhận phần thưởng, hạn đến lần Ảo Cảnh kế tiếp.\n" +
		"6. Đổi kênh sẽ bị đưa ra ngoài. Sau 15:30 rời đi thì không thể quay lại."
)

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

type Battles interface {
	IsCharacterInBattle(charID int64) bool
	StartStageBattle(ctx context.Context, roster []int64, mapID, channelID int, enemies []appcombat.NPCTemplateData, playerInFront bool, boss *combatdomain.BossContext) (*combatdomain.Battle, error)
}

type Healer interface {
	HealFree(ctx context.Context, conn *rtmp.Connection, npcID int) error
}

type GameData interface {
	GetNPC(id int) *models.NpcTemplate
	GetItem(id int) *models.ItemTemplateTemplate
}

type LevelUps interface {
	EmitLevelUp(ctx context.Context, charID int64, oldLevel, newLevel int)
}

type Deps struct {
	Maze    *appmirage.Service
	Chars   appmirage.Characters
	Items   *appitem.Service
	Buffs   *appbuff.Service
	Groups  Groups
	Battles Battles
	Healer  Healer
	Scenes  Scenes
	Places  Places
	Data    GameData
	Levels  LevelUps
	Lines   func() []Line
	Server  *rtmp.Server
	Logger  *zap.Logger
}

type Handler struct {
	Deps
	gate    sync.Mutex
	said    map[string]bool
	lured   map[int64]time.Time
	mu      sync.Mutex
	parcels map[int64]parcel
	shown   map[int]map[int]appmirage.Spawn
}

func NewHandler(deps Deps) *Handler {
	if deps.Logger == nil {
		deps.Logger = zap.NewNop()
	}
	return &Handler{Deps: deps, said: map[string]bool{}, lured: map[int64]time.Time{}, parcels: map[int64]parcel{}, shown: map[int]map[int]appmirage.Spawn{}}
}

func (h *Handler) conn(charID int64) *rtmp.Connection {
	return h.Server.GetConnectionByCharacterID(strconv.FormatInt(charID, 10))
}

func (h *Handler) fighting(charID int64, conn *rtmp.Connection) bool {
	return conn != nil && conn.IsInBattle() || h.Battles.IsCharacterInBattle(charID)
}

func (h *Handler) line() Line {
	const wanted = 5
	lines := h.Lines()
	if len(lines) == 0 {
		return Line{ID: -1}
	}
	return lines[min(wanted, len(lines)-1)]
}

func placeOf(conn *rtmp.Connection) int {
	mapID, _ := conn.GetSceneInfo()
	return mapID
}

func (h *Handler) npcName(npcID int) string {
	if npc := h.Data.GetNPC(npcID); npc != nil && npc.Name != "" {
		return npc.Name
	}
	return "Ảo Cảnh Tầm Bảo"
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
	if err := ctx.Connection.SendCallbackSync("onList", npcID, h.npcName(domain.CityEnvoy), text, options); err != nil {
		h.Logger.Warn("mirage menu not sent", zap.Int("npc_id", npcID), zap.Error(err))
	}
}

func note(conn *rtmp.Connection, text string) {
	if conn != nil && text != "" {
		_ = conn.SendCallback("onSystemMidMsgOrNote", text)
	}
}

func reason(err error) string { return appitem.RefusalText(err, noteFailed) }

func (h *Handler) Reception(ctx *rtmp.RPCContext) {
	h.menu(ctx, domain.CityEnvoy, activitytime.Text(activitytime.Mirage, "Ảo Cảnh Tầm Bảo mở phòng chờ 15:00-15:30 chủ nhật, cách tuần một lần, lần kế tiếp là ")+h.nextDay()+". Ngươi muốn gì?",
		"Vào phòng chờ 1", roomPrefix+"1", "Vào phòng chờ 2", roomPrefix+"2", "Vào phòng chờ 3", roomPrefix+"3",
		"Nhận phần thưởng xếp hạng", prizeFunc, "Hướng dẫn", guideFunc)
}

func (h *Handler) nextDay() string {
	event := h.Maze.Event()
	if event.Closed(h.Maze.Now()) {
		return event.Next().Format("02/01/2006")
	}
	return "hôm nay"
}

func (h *Handler) Click(ctx *rtmp.RPCContext, charID int64, npcID int) bool {
	floor := domain.FloorOf(placeOf(ctx.Connection))
	switch {
	case npcID == domain.CityEnvoy:
		h.Reception(ctx)
	case npcID <= domain.RoomEnvoy && npcID > domain.RoomEnvoy-domain.Rooms:
		h.menu(ctx, npcID, activitytime.Text(activitytime.Mirage, "15:30 lối vào tầng 1 sẽ mở. Hãy lập nhóm trước khi lên đường."), "Vào Ảo Cảnh", startFunc, "Rời phòng chờ", leaveFunc, "Hướng dẫn", guideFunc)
	case npcID == domain.TopEnvoy:
		h.menu(ctx, npcID, "Chúc mừng ngươi đã lên tới tầng cao nhất!", "Xuống tầng dưới", downFunc, "Rời Ảo Cảnh", leaveFunc, "Hướng dẫn", guideFunc)
	case appmirage.IsEnvoy(npcID) && appmirage.GoesDown(npcID):
		h.menu(ctx, npcID, fmt.Sprintf("Đây là tầng %d. Ngươi muốn đi xuống sao?", floor), "Xuống tầng dưới", downFunc, "Rời Ảo Cảnh", leaveFunc, "Hướng dẫn", guideFunc)
	case appmirage.IsEnvoy(npcID):
		h.menu(ctx, npcID, fmt.Sprintf("Đây là tầng %d. Hãy đánh bại quái vật ở đây rồi ta sẽ đưa ngươi lên, nhưng đôi khi ta cũng nhầm đường.", floor), "Lên tầng trên", upFunc, "Hướng dẫn", guideFunc)
	case appmirage.IsMonster(npcID):
		note(ctx.Connection, h.attack(ctx, charID, npcID))
	case appmirage.IsChest(npcID):
		note(ctx.Connection, h.open(ctx, charID, npcID))
	default:
		return false
	}
	return true
}

func (h *Handler) Script(ctx *rtmp.RPCContext, charID int64, funcID string) bool {
	refusal := ""
	switch {
	case strings.HasPrefix(funcID, roomPrefix):
		room, _ := strconv.Atoi(funcID[len(roomPrefix):])
		refusal = h.enter(ctx, charID, room)
	case strings.HasPrefix(funcID, lurePrefix):
		refusal = h.lure(ctx, charID, funcID[len(lurePrefix):])
	case funcID == prizeFunc:
		refusal = h.prize(ctx, charID)
	case funcID == guideFunc:
		_ = ctx.Connection.SendCallback("a", activitytime.Text(activitytime.Mirage, guideText))
	case funcID == startFunc:
		refusal = h.start(ctx, charID)
	case funcID == upFunc:
		refusal = h.up(ctx, charID)
	case funcID == downFunc:
		refusal = h.down(ctx, charID)
	case funcID == leaveFunc:
		h.menu(ctx, domain.CityEnvoy, activitytime.Text(activitytime.Mirage, "Sau 15:30 rời đi sẽ không thể quay lại Ảo Cảnh. Ngươi chắc chắn chứ?"), "Rời đi", leaveYes, "Ở lại", closeFunc)
	case funcID == leaveYes:
		refusal = h.leave(ctx, charID)
	case funcID == closeFunc:
	default:
		return false
	}
	if refusal != "" {
		_ = ctx.Connection.SendCallback("onNpcMsg", domain.CityEnvoy, refusal)
	}
	return true
}

func (h *Handler) Ranking(ctx context.Context) []map[string]interface{} {
	rows, err := h.Maze.Ranking(ctx)
	if err != nil {
		h.Logger.Error("mirage ranking not read", zap.Error(err))
	}
	out := make([]map[string]interface{}, 0, len(rows))
	for _, r := range rows {
		out = append(out, map[string]interface{}{"rank": r.Rank, "id": r.CharacterID, "name": r.Name, "time": float64(r.At.UnixMilli())})
	}
	return out
}
