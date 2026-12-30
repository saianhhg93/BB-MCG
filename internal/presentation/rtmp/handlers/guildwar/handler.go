// Bang Hội Chiến conversations: the registrar in Đông Huyền Thành (211) signs guilds up, shows the pairs, lets fighters in and pays
// what is left to claim; the healer on the field (388) heals for free and lets people walk out; chests stand there after a win.
package guildwar

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"

	appguildwar "mcgame-server/internal/application/guildwar"
	appitem "mcgame-server/internal/application/item"
	"mcgame-server/internal/domain/activitytime"
	combatdomain "mcgame-server/internal/domain/combat"
	domaingroup "mcgame-server/internal/domain/group"
	domainguild "mcgame-server/internal/domain/guild"
	domain "mcgame-server/internal/domain/guildwar"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

const (
	registerFunc = "guild_war_register"
	registerYes  = "guild_war_register_yes"
	pairsFunc    = "guild_war_pairs"
	enterFunc    = "guild_war_enter"
	claimFunc    = "guild_war_claim"
	titleFunc    = "guild_war_title"
	guideFunc    = "guild_war_guide"
	healFunc     = "guild_war_heal"
	leaveFunc    = "guild_war_leave"
	leaveYes     = "guild_war_leave_yes"
	closeFunc    = "guild_war_close"

	noteBusy   = "Hãy kết thúc trận đấu trước."
	noteFailed = "Không thể xử lý yêu cầu, vui lòng thử lại."
	guideText  = "1. Từ 0:00 thứ tư đến 23:59 thứ năm, bang chủ của bang cấp 2 trở lên có ngân sách trên 20.000.000 có thể báo danh, phí báo danh 3.000.000.\n" +
		"2. 0:00 thứ sáu hệ thống ghép cặp theo cấp bang. Bang không được ghép cặp sẽ được hoàn phí. Mỗi cặp giao chiến ở một kênh riêng.\n" +
		"3. 19:45-20:00 thứ sáu, thành viên hai bang gặp Quản Lý Bang Hội Chiến ở đúng kênh để vào Chiến Trường Bang Hội. Sau 20:00 không thể vào.\n" +
		"4. 20:00-20:50 giao chiến. Mỗi người có 100 điểm hành động: mỗi trận hai nhóm trưởng tốn 5 điểm, mỗi lần gục ngã mất 20 điểm. Hết điểm sẽ bị đưa ra khỏi chiến trường.\n" +
		"5. Người gục ngã trở về căn cứ, được hồi phục và bảo vệ 60 giây. Nhóm trưởng thấp hơn đối phương từ 30 cấp không thể khiêu chiến.\n" +
		"6. 20:55 bang còn nhiều người hơn sẽ thắng, bằng nhau thì xét tổng điểm hành động. Bang thắng mở bảo rương trước 21:00, mỗi người 2 lần.\n" +
		"7. Rớt mạng quá 3 phút sẽ mất tư cách tham chiến. Người tự ý rời đi không có thưởng, những người còn lại nhận thưởng an ủi tại đây trong 3 ngày.\n" +
		"8. Bang thắng nhiều nhất tháng được nhận danh hiệu trong 3 ngày sau trận cuối tháng."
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

type Guilds interface {
	GetGuild(ctx context.Context, guildID int64) (*domainguild.Guild, error)
	GetGuildByMember(ctx context.Context, charID int64) (*domainguild.Guild, error)
}

type Fights interface {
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
	GetItem(id int) *models.ItemTemplateTemplate
}

type LevelUps interface {
	EmitLevelUp(ctx context.Context, charID int64, oldLevel, newLevel int)
}

type Deps struct {
	War     *appguildwar.Service
	Chars   appguildwar.Characters
	Items   *appitem.Service
	Groups  Groups
	Guilds  Guilds
	Fights  Fights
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
	away    map[int64]time.Time
	done    string
	said    map[string]bool
	mu      sync.Mutex
	fights  map[string]map[int64]int
	parcels map[int64]parcel
	guarded map[int64]time.Time
	chests  map[int]bool
}

func NewHandler(deps Deps) *Handler {
	if deps.Logger == nil {
		deps.Logger = zap.NewNop()
	}
	return &Handler{Deps: deps, away: map[int64]time.Time{}, said: map[string]bool{}, fights: map[string]map[int64]int{},
		parcels: map[int64]parcel{}, guarded: map[int64]time.Time{}, chests: map[int]bool{}}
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
	return "Bang Hội Chiến"
}

func (h *Handler) itemName(id int) string {
	if tpl := h.Data.GetItem(id); tpl != nil && tpl.Name != "" {
		return tpl.Name
	}
	return fmt.Sprintf("vật phẩm %d", id)
}

func (h *Handler) lineName(channelID int) string {
	for _, line := range h.Lines() {
		if line.ID == channelID {
			return "kênh " + line.Name
		}
	}
	return fmt.Sprintf("kênh %d", channelID)
}

func (h *Handler) menu(ctx *rtmp.RPCContext, npcID int, text string, choices ...string) {
	options := make([]map[string]interface{}, 0, len(choices)/2)
	for i := 0; i+1 < len(choices); i += 2 {
		options = append(options, map[string]interface{}{"label": choices[i], "func": choices[i+1]})
	}
	if err := ctx.Connection.SendCallbackSync("onList", npcID, h.npcName(npcID), text, options); err != nil {
		h.Logger.Warn("guild war menu not sent", zap.Int("npc_id", npcID), zap.Error(err))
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
	case npcID == domain.RegistrarNPC:
		h.menu(ctx, npcID, activitytime.Text(activitytime.GuildWar, "Bang Hội Chiến diễn ra 20:00 thứ sáu hàng tuần, báo danh vào thứ tư và thứ năm. Ngươi cần gì?"),
			"Báo danh Bang Hội Chiến", registerFunc, "Xem danh sách ghép cặp", pairsFunc, "Vào Chiến Trường Bang Hội", enterFunc,
			"Nhận thưởng Bang Hội Chiến", claimFunc, "Nhận danh hiệu bang mạnh nhất tháng", titleFunc, "Tìm hiểu Bang Hội Chiến", guideFunc)
	case npcID == domain.HealerNPC:
		h.menu(ctx, npcID, "Ta trị thương miễn phí cho mọi chiến sĩ của hai bang.", "Trị thương", healFunc, "Rời chiến trường", leaveFunc, "Tìm hiểu Bang Hội Chiến", guideFunc)
	case appguildwar.IsChest(npcID):
		h.openChest(ctx, charID)
	default:
		return false
	}
	return true
}

func (h *Handler) Script(ctx *rtmp.RPCContext, charID int64, funcID string) bool {
	switch funcID {
	case registerFunc:
		h.menu(ctx, domain.RegistrarNPC, "Báo danh cần bang cấp 2 trở lên, ngân sách trên 20.000.000 và trừ 3.000.000 ngân sách bang. Ngươi chắc chắn chứ?", "Báo danh", registerYes, "Để sau", closeFunc)
	case registerYes:
		h.register(ctx, charID)
	case pairsFunc:
		say(ctx, domain.RegistrarNPC, h.pairs(ctx.Context))
	case enterFunc:
		if refusal := h.enter(ctx, charID); refusal != "" {
			say(ctx, domain.RegistrarNPC, refusal)
		}
	case claimFunc:
		h.claim(ctx, charID)
	case titleFunc:
		h.claimTitle(ctx, charID)
	case guideFunc:
		_ = ctx.Connection.SendCallback("a", activitytime.Text(activitytime.GuildWar, guideText))
	case healFunc:
		h.heal(ctx, charID)
	case leaveFunc:
		h.menu(ctx, domain.HealerNPC, "Tự ý rời đi trong lúc giao chiến sẽ mất tư cách tham chiến và không có thưởng. Ngươi chắc chắn chứ?", "Rời đi", leaveYes, "Ở lại", closeFunc)
	case leaveYes:
		h.leave(ctx, charID)
	case closeFunc:
	default:
		return false
	}
	return true
}

func (h *Handler) register(ctx *rtmp.RPCContext, charID int64) {
	if err := h.War.Register(ctx.Context, charID); err != nil {
		say(ctx, domain.RegistrarNPC, reason(err))
		return
	}
	say(ctx, domain.RegistrarNPC, "Báo danh thành công! Danh sách ghép cặp sẽ có vào 0:00 thứ sáu.")
	if guild, err := h.Guilds.GetGuildByMember(ctx.Context, charID); err == nil && guild != nil {
		h.Logger.Info("guild signed up for guild war", zap.Int64("guild_id", guild.ID), zap.Int64("char_id", charID))
		h.tellGuild(ctx.Context, guild.ID, "Bang chủ đã báo danh Bang Hội Chiến tuần này. Danh sách ghép cặp sẽ có vào 0:00 thứ sáu.")
	}
}

func (h *Handler) pairs(ctx context.Context) string {
	war := h.War.War()
	matches, err := h.War.Matches(ctx, war)
	if err != nil {
		h.Logger.Error("guild war matches not read", zap.Error(err))
		return noteFailed
	}
	if len(matches) > 0 {
		var lines []string
		for _, m := range matches {
			lines = append(lines, fmt.Sprintf("%s đấu với %s (%s)%s", m.Names[0], m.Names[1], h.lineName(m.ChannelID), outcome(m)))
		}
		return "Bang Hội Chiến tuần này:\n" + strings.Join(lines, "\n")
	}
	regs, err := h.War.Registrations(ctx, war)
	switch {
	case err != nil:
		h.Logger.Error("guild war sign-ups not read", zap.Error(err))
		return noteFailed
	case len(regs) == 0:
		return "Tuần này chưa có bang nào báo danh Bang Hội Chiến."
	case war.Drawn(h.War.Now()):
		return "Tuần này không đủ bang để ghép cặp, phí báo danh đã được hoàn lại."
	}
	var names []string
	for _, r := range regs {
		names = append(names, fmt.Sprintf("%s (cấp %d)", r.Name, r.Level))
	}
	return "Bang đã báo danh: " + strings.Join(names, ", ") + ". Danh sách ghép cặp sẽ có vào 0:00 thứ sáu."
}

func outcome(m appguildwar.Match) string {
	switch side := m.Side(m.Winner); {
	case m.State == appguildwar.MatchWon && side >= 0:
		return ", " + m.Names[side] + " thắng"
	case m.State == appguildwar.MatchCancelled:
		return ", trận đấu bị hủy"
	}
	return ""
}

func (h *Handler) tellGuild(ctx context.Context, guildID int64, text string) {
	guild, err := h.Guilds.GetGuild(ctx, guildID)
	if err != nil || guild == nil {
		h.Logger.Warn("guild war notice not sent", zap.Int64("guild_id", guildID), zap.Error(err))
		return
	}
	for _, m := range guild.Members {
		if m != nil {
			note(h.conn(m.CharacterID), text)
		}
	}
}
