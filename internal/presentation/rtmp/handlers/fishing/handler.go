// Thi Câu Cá conversations: the registrar outside (1572), the desk inside (1595), the fish schools and the magic chests.
package fishing

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"sync"

	appfishing "mcgame-server/internal/application/fishing"
	appitem "mcgame-server/internal/application/item"
	"mcgame-server/internal/domain/activitytime"
	domain "mcgame-server/internal/domain/fishing"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/infrastructure/rtmp"
	rtmputils "mcgame-server/internal/presentation/rtmp/utils"

	"go.uber.org/zap"
)

const (
	boardSize = 10
	noteBusy  = "Hãy kết thúc trận đấu trước."
	rulesText = "1. Mở 14:00-15:00 Chủ nhật hàng tuần tại kênh 1, cần cấp 50 trở lên và đã học kỹ năng Câu Cá.\n" +
		"2. Nhận Cần Câu Thi Câu Cá và Mồi Cấp 1 miễn phí ở Cửa Hàng Thi Câu Cá trong khu thi, trang bị cần câu rồi mới câu được.\n" +
		"3. Dùng mồi đúng với cấp của đàn cá. Mồi cấp 2-5 mua bằng điểm câu cá: 30, 80, 160, 200 điểm. Mỗi lần dùng mồi có hiệu lực 5 phút.\n" +
		"4. Đổi cá thi đấu cấp 1-5 lấy 1, 5, 10, 18, 28 điểm mỗi con. Cá chỉ giữ được 1 giờ và phải đổi trước khi cuộc thi kết thúc.\n" +
		"5. Xếp hạng theo tổng điểm đã đổi, mua mồi không làm giảm tổng điểm. Bằng điểm thì ai đạt trước xếp trên.\n" +
		"6. Bảo Rương Thần Kỳ mở tốn 10 điểm. Đàn Cá Hoàng Kim không cần mồi nhưng cần tổng điểm trên 150 và có số lượng giới hạn.\n" +
		"7. Ba người đứng đầu nhận kinh nghiệm, bạc khóa, thành tựu và danh hiệu 7 ngày. Ai chưa nhận được có thể nhận bù trong 7 ngày."
)

type Scenes interface {
	TransportPlayer(charID int64, mapID, x, y int) bool
}

type Places interface {
	GetSafePoint(mapID int) (int, int)
}

type GameData interface {
	GetNPC(id int) *models.NpcTemplate
	GetItem(id int) *models.ItemTemplateTemplate
}

type LevelUps interface {
	EmitLevelUp(ctx context.Context, charID int64, oldLevel, newLevel int)
}

type Deps struct {
	Contest  *appfishing.Service
	Items    *appitem.Service
	Scenes   Scenes
	Places   Places
	Data     GameData
	Levels   LevelUps
	Server   *rtmp.Server
	OpenShop func(ctx *rtmp.RPCContext, shopID int) error
	Logger   *zap.Logger
}

type Handler struct {
	Deps
	mu        sync.Mutex
	casts     map[uint32]chan struct{}
	shown     map[int]appfishing.Spawn
	announced string
	closed    string
}

func NewHandler(deps Deps) *Handler {
	if deps.Logger == nil {
		deps.Logger = zap.NewNop()
	}
	h := &Handler{Deps: deps, casts: map[uint32]chan struct{}{}, shown: map[int]appfishing.Spawn{}}
	deps.Contest.SetPresence(h.present)
	return h
}

func (h *Handler) conn(charID int64) *rtmp.Connection {
	return h.Server.GetConnectionByCharacterID(strconv.FormatInt(charID, 10))
}

func (h *Handler) present(charID int64) bool {
	conn := h.conn(charID)
	if conn == nil || conn.GetChannelID() != domain.ChannelID {
		return false
	}
	mapID, _ := conn.GetSceneInfo()
	return mapID == domain.MapID
}

func (h *Handler) name(npcID int) string {
	if npc := h.Data.GetNPC(npcID); npc != nil && npc.Name != "" {
		return npc.Name
	}
	return "Thi Câu Cá"
}

func (h *Handler) Click(ctx *rtmp.RPCContext, charID int64, npcID int) bool {
	switch {
	case npcID == domain.RegisterNPC:
		h.menu(ctx, npcID, activitytime.Text(activitytime.Fishing, "Chào mừng các bạn đến Cuộc thi câu cá !! Người thắng cuộc không chỉ nhận được những danh hiệu quý giá mà còn có thể nhận được các phần thưởng giá trị!\n\n<font color=\"#FF0000\">Thời gian: 14:00~15:00 Chủ nhật hàng tuần</font>"),
			"Vào nơi thi câu cá", "fishing_enter", "Quy định cuộc thi", "fishing_rules", "Xem bảng xếp hạng", "fishing_ranking", "Nhận thưởng bù", "fishing_reward")
	case npcID == domain.DeskNPC:
		h.menu(ctx, npcID, "Nơi nhận cần câu, mua mồi và đổi cá thi đấu lấy điểm.",
			"Cửa hàng", "fishing_shop", "Đổi cá lấy điểm", "fishing_exchange", "Điểm và thứ hạng của tôi", "fishing_standing",
			"Xem bảng xếp hạng", "fishing_board", "Rời nơi thi câu cá", "fishing_leave")
	case domain.PoolLevel(npcID) > 0:
		h.startCast(ctx, charID, npcID)
	case appfishing.IsChest(npcID):
		h.openChest(ctx, charID, npcID)
	default:
		return false
	}
	return true
}

func (h *Handler) menu(ctx *rtmp.RPCContext, npcID int, text string, choices ...string) {
	options := make([]map[string]interface{}, 0, len(choices)/2)
	for i := 0; i+1 < len(choices); i += 2 {
		options = append(options, map[string]interface{}{"label": choices[i], "func": choices[i+1]})
	}
	if err := ctx.Connection.SendCallbackSync("onList", npcID, h.name(npcID), text, options); err != nil {
		h.Logger.Warn("fishing menu not sent", zap.Error(err))
	}
}

func say(ctx *rtmp.RPCContext, npcID int, text string) {
	_ = ctx.Connection.SendCallback("onNpcMsg", npcID, text)
}

func note(conn *rtmp.Connection, text string) {
	_ = conn.SendCallback("onSystemMidMsgOrNote", text)
}

func reason(err error) string {
	return appitem.RefusalText(err, "Không thể xử lý yêu cầu, vui lòng thử lại.")
}

func (h *Handler) Script(ctx *rtmp.RPCContext, charID int64, funcID string) bool {
	switch funcID {
	case "fishing_enter":
		h.enter(ctx, charID)
	case "fishing_rules":
		say(ctx, domain.RegisterNPC, activitytime.Text(activitytime.Fishing, rulesText))
	case "fishing_ranking":
		h.board(ctx, domain.RegisterNPC)
	case "fishing_board":
		h.board(ctx, domain.DeskNPC)
	case "fishing_reward":
		if res := h.payPrize(ctx.Context, ctx.Connection, charID); res == "" {
			say(ctx, domain.RegisterNPC, "Bạn không có phần thưởng thi câu cá nào đang chờ nhận.")
		} else {
			say(ctx, domain.RegisterNPC, res)
		}
	case "fishing_shop":
		if !h.Contest.Open() || !h.present(charID) {
			say(ctx, domain.DeskNPC, activitytime.Text(activitytime.Fishing, appfishing.NoteClosed))
		} else if err := h.OpenShop(ctx, domain.ShopID); err != nil {
			h.Logger.Warn("fishing shop not opened", zap.Error(err))
		}
	case "fishing_exchange":
		h.exchange(ctx, charID)
	case "fishing_standing":
		h.standing(ctx, charID)
	case "fishing_leave":
		if h.onContestMap(ctx.Connection) {
			h.Cancel(ctx.Connection)
			h.move(charID, domain.HomeMapID)
		}
	default:
		return false
	}
	return true
}

func (h *Handler) onContestMap(conn *rtmp.Connection) bool {
	mapID, _ := conn.GetSceneInfo()
	return mapID == domain.MapID
}

func (h *Handler) move(charID int64, mapID int) bool {
	x, y := h.Places.GetSafePoint(mapID)
	return h.Scenes.TransportPlayer(charID, mapID, x, y)
}

func (h *Handler) enter(ctx *rtmp.RPCContext, charID int64) {
	conn := ctx.Connection
	mapID, _ := conn.GetSceneInfo()
	switch {
	case conn.IsInBattle():
		say(ctx, domain.RegisterNPC, noteBusy)
		return
	case conn.GetChannelID() != domain.ChannelID:
		say(ctx, domain.RegisterNPC, "Cuộc thi câu cá chỉ diễn ra ở kênh 1, hãy chuyển sang kênh 1.")
		return
	case mapID != domain.HomeMapID:
		return
	}
	out, err := h.Contest.Join(ctx.Context, charID)
	h.push(conn, out)
	if err != nil {
		say(ctx, domain.RegisterNPC, reason(err))
		return
	}
	if !h.move(charID, domain.MapID) {
		say(ctx, domain.RegisterNPC, "Không thể vào nơi thi câu cá, vui lòng thử lại.")
		return
	}
	note(conn, "Đã đăng ký thi câu cá. Hãy đến Cửa Hàng Thi Câu Cá nhận cần câu và mồi miễn phí.")
}

func (h *Handler) push(conn *rtmp.Connection, out *appfishing.Outcome) {
	if out != nil && out.Ledger != nil {
		rtmputils.SendLedger(conn, out.Ledger, h.Items.BuildClientItemDTO)
	}
	if out != nil && out.Char != nil && out.Points != 0 {
		_ = conn.SendCallback("onUPP", map[string]interface{}{"fishPnt": out.Char.FishingPoint})
	}
}

func (h *Handler) exchange(ctx *rtmp.RPCContext, charID int64) {
	out, err := h.Contest.Exchange(ctx.Context, charID)
	h.push(ctx.Connection, out)
	if err != nil {
		say(ctx, domain.DeskNPC, reason(err))
		return
	}
	say(ctx, domain.DeskNPC, fmt.Sprintf("Đổi cá thành công, nhận %d điểm.\nTổng điểm thi: %d. Điểm câu cá đang có: %d.", out.Points, out.Score, out.Char.FishingPoint))
}

func (h *Handler) standing(ctx *rtmp.RPCContext, charID int64) {
	st, err := h.Contest.Standing(ctx.Context, charID)
	switch {
	case err != nil:
		h.Logger.Error("fishing standing not read", zap.Error(err))
		say(ctx, domain.DeskNPC, reason(err))
	case !st.Joined || st.Place == 0:
		say(ctx, domain.DeskNPC, "Bạn chưa có điểm trong cuộc thi này.")
	default:
		say(ctx, domain.DeskNPC, fmt.Sprintf("Tổng điểm thi: %d. Thứ hạng hiện tại: %d.", st.Score, st.Place))
	}
}

func (h *Handler) board(ctx *rtmp.RPCContext, npcID int) {
	season, ranks, err := h.Contest.Board(ctx.Context, boardSize)
	if err != nil {
		h.Logger.Error("fishing ranking not read", zap.Error(err))
		say(ctx, npcID, reason(err))
		return
	}
	if len(ranks) == 0 {
		say(ctx, npcID, "Bảng xếp hạng hiện tại đang trống")
		return
	}
	lines := []string{"Bảng xếp hạng thi câu cá ngày " + season}
	for _, r := range ranks {
		lines = append(lines, fmt.Sprintf("%d. %s: %d điểm", r.Place, r.Name, r.Score))
	}
	say(ctx, npcID, strings.Join(lines, "\n"))
}
