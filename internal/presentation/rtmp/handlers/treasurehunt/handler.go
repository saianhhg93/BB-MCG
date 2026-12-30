// Đoạt Bảo Kỳ Binh conversations: the envoy in Đông Huyền Thành (47) takes the fee and lets players in, his double on the field heals for
// free and lets them out. Guardians and treasure are clicked on the field itself.
package treasurehunt

import (
	"context"
	"fmt"
	"strconv"
	"sync"
	"time"

	appbuff "mcgame-server/internal/application/buff"
	appcombat "mcgame-server/internal/application/combat"
	appitem "mcgame-server/internal/application/item"
	apphunt "mcgame-server/internal/application/treasurehunt"
	"mcgame-server/internal/domain/activitytime"
	combatdomain "mcgame-server/internal/domain/combat"
	domaingroup "mcgame-server/internal/domain/group"
	domain "mcgame-server/internal/domain/treasurehunt"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

const (
	enterFunc = "treasure_hunt_enter"
	enterYes  = "treasure_hunt_enter_yes"
	scoreFunc = "treasure_hunt_score"
	guideFunc = "treasure_hunt_guide"
	healFunc  = "treasure_hunt_heal"
	leaveFunc = "treasure_hunt_leave"
	leaveYes  = "treasure_hunt_leave_yes"
	closeFunc = "treasure_hunt_close"

	noteBusy   = "Hãy kết thúc trận đấu trước."
	noteFailed = "Không thể xử lý yêu cầu, vui lòng thử lại."
	guideText  = "1. 19:00-19:15 thứ bảy, người chơi cấp 40 trở lên gặp Sứ Giả Đoạt Bảo Kỳ Binh để vào Đấu Trường Đoạt Bảo. Phí theo nhóm cấp: 40-59 là 100.000 Bạc, 60-79 là 200.000, 80-99 là 300.000, 100-119 là 500.000, từ 120 là 900.000.\n" +
		"2. Hệ thống chia người chơi mỗi nhóm cấp thành Đội Đỏ và Đội Xanh, không thể đổi đội. Trước 19:15 có thể ra vào tự do, sau đó không thể vào nữa. Hãy lập nhóm với đồng đội cùng màu.\n" +
		"3. 19:15-19:30 hạ Thủ Hộ Thú của đội đối phương, mỗi con được 1 điểm đội.\n" +
		"4. 19:30-20:00 hệ thống tự ghép cặp hai đội để giao chiến. Đánh bại đối phương được 3 điểm đội cho mỗi người bị đánh bại. Người thua không phải rời đấu trường.\n" +
		"5. Sau mỗi trận bạn bị Mệt Mỏi 50 giây và không bị ghép cặp, nhóm tính theo trạng thái của nhóm trưởng.\n" +
		"6. 20:00 đội nhiều điểm hơn thắng, bằng điểm thì đổ xúc xắc. Đội thua về Đông Huyền Thành, đội thắng ở lại đào kho báu xuất hiện lúc 20:00 và 20:05, mỗi người 10 lần.\n" +
		"7. 20:10 đấu trường đóng cửa. Rớt mạng quá 3 phút sẽ mất tư cách. Nhóm cấp không đủ hai đội sẽ bị hủy và hoàn phí qua thư."
)

var sideNames = [2]string{"Đội Đỏ", "Đội Xanh"}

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
	StartStageBattle(ctx context.Context, roster []int64, mapID, channelID int, enemies []appcombat.NPCTemplateData, playerInFront bool, boss *combatdomain.BossContext) (*combatdomain.Battle, error)
}

type Healer interface {
	HealFree(ctx context.Context, conn *rtmp.Connection, npcID int) error
}

type GameData interface {
	GetNPC(id int) *models.NpcTemplate
}

type Deps struct {
	Hunt    *apphunt.Service
	Chars   apphunt.Characters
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
	Server  *rtmp.Server
	Logger  *zap.Logger
}

type Handler struct {
	Deps
	gate    sync.Mutex
	away    map[int64]time.Time
	said    map[string]bool
	done    string
	mu      sync.Mutex
	duels   map[string]duel
	parcels map[int64][]string
	tired   map[int64]time.Time
	shown   map[int]map[int]apphunt.Spawn
}

func NewHandler(deps Deps) *Handler {
	if deps.Logger == nil {
		deps.Logger = zap.NewNop()
	}
	return &Handler{Deps: deps, away: map[int64]time.Time{}, said: map[string]bool{}, duels: map[string]duel{}, parcels: map[int64][]string{},
		tired: map[int64]time.Time{}, shown: map[int]map[int]apphunt.Spawn{}}
}

func (h *Handler) conn(charID int64) *rtmp.Connection {
	return h.Server.GetConnectionByCharacterID(strconv.FormatInt(charID, 10))
}

func (h *Handler) fighting(charID int64, conn *rtmp.Connection) bool {
	return conn != nil && conn.IsInBattle() || h.Battles.IsCharacterInBattle(charID)
}

func onField(conn *rtmp.Connection) bool {
	mapID, _ := conn.GetSceneInfo()
	return mapID == domain.MapID
}

func (h *Handler) npcName(npcID int) string {
	if npc := h.Data.GetNPC(npcID); npc != nil && npc.Name != "" {
		return npc.Name
	}
	return "Đoạt Bảo Kỳ Binh"
}

func levels(bracket int) string {
	b := domain.Brackets[bracket]
	if b.Max == 0 {
		return fmt.Sprintf("cấp %d trở lên", b.Min)
	}
	return fmt.Sprintf("cấp %d-%d", b.Min, b.Max)
}

func (h *Handler) line(bracket int) (Line, bool) {
	const first, wanted = 2, 7
	lines := h.Lines()
	switch {
	case len(lines) == 0:
		return Line{}, false
	case len(lines) >= wanted:
		return lines[first+bracket], true
	}
	return lines[bracket%len(lines)], true
}

func (h *Handler) menu(ctx *rtmp.RPCContext, npcID int, text string, choices ...string) {
	options := make([]map[string]interface{}, 0, len(choices)/2)
	for i := 0; i+1 < len(choices); i += 2 {
		options = append(options, map[string]interface{}{"label": choices[i], "func": choices[i+1]})
	}
	if err := ctx.Connection.SendCallbackSync("onList", npcID, h.npcName(domain.EnvoyNPC), text, options); err != nil {
		h.Logger.Warn("treasure hunt menu not sent", zap.Int("npc_id", npcID), zap.Error(err))
	}
}

func say(ctx *rtmp.RPCContext, npcID int, text string) {
	_ = ctx.Connection.SendCallback("onNpcMsg", npcID, text)
}

func note(conn *rtmp.Connection, text string) {
	if conn != nil {
		_ = conn.SendCallback("onSystemMidMsgOrNote", text)
	}
}

func reason(err error) string { return appitem.RefusalText(err, noteFailed) }

func (h *Handler) Click(ctx *rtmp.RPCContext, charID int64, npcID int) bool {
	switch {
	case npcID == domain.EnvoyNPC:
		h.menu(ctx, npcID, activitytime.Text(activitytime.TreasureHunt, "Đấu Trường Đoạt Bảo mở 19:00-20:10 thứ bảy hàng tuần. Hãy vào trong 15 phút đầu, trễ một chút là lỡ mất kho báu!"),
			"Vào Đấu Trường Đoạt Bảo", enterFunc, "Xem điểm hai đội", scoreFunc, "Tìm hiểu Đoạt Bảo Kỳ Binh", guideFunc)
	case npcID == apphunt.GateID:
		h.menu(ctx, npcID, "Ta trị thương miễn phí cho mọi người trong đấu trường.", "Trị thương", healFunc, "Xem điểm hai đội", scoreFunc,
			"Rời đấu trường", leaveFunc, "Tìm hiểu Đoạt Bảo Kỳ Binh", guideFunc)
	case apphunt.IsBeast(npcID):
		if refusal := h.hunt(ctx, charID, npcID); refusal != "" {
			note(ctx.Connection, refusal)
		}
	case apphunt.IsTreasure(npcID):
		h.dig(ctx, charID, npcID)
	default:
		return false
	}
	return true
}

func speaker(ctx *rtmp.RPCContext) int {
	if onField(ctx.Connection) {
		return apphunt.GateID
	}
	return domain.EnvoyNPC
}

func (h *Handler) Script(ctx *rtmp.RPCContext, charID int64, funcID string) bool {
	refusal := ""
	switch funcID {
	case enterFunc:
		refusal = h.offer(ctx, charID)
	case enterYes:
		refusal = h.enter(ctx, charID)
	case scoreFunc:
		refusal = h.scores(ctx.Context)
	case guideFunc:
		_ = ctx.Connection.SendCallback("a", activitytime.Text(activitytime.TreasureHunt, guideText))
	case healFunc:
		refusal = h.heal(ctx, charID)
	case leaveFunc:
		h.menu(ctx, apphunt.GateID, activitytime.Text(activitytime.TreasureHunt, "Sau 19:15 rời đi sẽ không thể quay lại và phí không được hoàn. Ngươi chắc chắn chứ?"), "Rời đi", leaveYes, "Ở lại", closeFunc)
	case leaveYes:
		refusal = h.leave(ctx, charID)
	case closeFunc:
	default:
		return false
	}
	if refusal != "" {
		say(ctx, speaker(ctx), refusal)
	}
	return true
}

func (h *Handler) scores(ctx context.Context) string {
	hunt := h.Hunt.Hunt()
	standings, err := h.Hunt.Standings(ctx, hunt)
	if err != nil {
		h.Logger.Error("treasure hunt score not read", zap.Error(err))
		return noteFailed
	}
	text := ""
	for bracket := range domain.Brackets {
		st, there := standings[bracket]
		if !there {
			continue
		}
		text += fmt.Sprintf("\nNhóm %s: %s", levels(bracket), tally(st))
		switch st.State {
		case apphunt.BracketWon:
			text += ", " + sideNames[st.Winner] + " thắng"
		case apphunt.BracketCancelled:
			text += ", đã hủy"
		}
	}
	if text == "" {
		return "Chưa có ai tham gia Đoạt Bảo Kỳ Binh."
	}
	return "Đoạt Bảo Kỳ Binh ngày " + hunt.Saturday.Format("02/01") + ":" + text + "."
}

func tally(st apphunt.Standing) string {
	return fmt.Sprintf("%s %d điểm, %s %d điểm", sideNames[domain.Red], st.Score[domain.Red], sideNames[domain.Blue], st.Score[domain.Blue])
}
