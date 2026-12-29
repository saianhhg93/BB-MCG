// The contest hour as the server drives it: schools and chests appear and vanish on the map, the ranking is closed after 15:00,
// the first three are paid when online, and nobody stays on the contest map while the contest is closed.
package fishing

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	appfishing "mcgame-server/internal/application/fishing"
	domain "mcgame-server/internal/domain/fishing"
	"mcgame-server/internal/infrastructure/rtmp"
	rtmputils "mcgame-server/internal/presentation/rtmp/utils"

	"go.uber.org/zap"
)

func (h *Handler) Tick(ctx context.Context, now time.Time) {
	h.refreshSpawns()
	if h.Contest.Open() {
		if key := domain.SeasonAt(now).Key(); h.announced != key {
			h.announced = key
			h.Server.BroadcastToAll("onSystemMidMsg", "Cuộc thi câu cá đã bắt đầu! Hãy đến kênh 1, gặp Sứ Giả Thi Câu Cá tại Đông Huyền Thành để tham gia.")
		}
		return
	}
	h.sendHome()
	if key := domain.SeasonAt(now).Key(); h.closed != key {
		h.close(ctx)
	}
}

func (h *Handler) close(ctx context.Context) {
	season, top, err := h.Contest.CloseLast(ctx)
	if err != nil {
		h.Logger.Error("fishing contest not closed", zap.Error(err))
		return
	}
	h.closed = season
	if len(top) == 0 {
		return
	}
	names := make([]string, 0, len(top))
	for _, r := range top {
		names = append(names, fmt.Sprintf("hạng %d %s (%d điểm)", r.Place, r.Name, r.Score))
	}
	h.Server.BroadcastToAll("onSystemMidMsg", "Cuộc thi câu cá đã kết thúc! Chúc mừng "+strings.Join(names, ", ")+".")
	for _, r := range top {
		if conn := h.conn(r.CharacterID); conn != nil && !conn.IsInBattle() {
			if text := h.payPrize(ctx, conn, r.CharacterID); text != "" {
				note(conn, text)
			}
		}
	}
}

func (h *Handler) payPrize(ctx context.Context, conn *rtmp.Connection, charID int64) string {
	res, err := h.Contest.ClaimPrize(ctx, charID)
	if err != nil {
		return reason(err)
	}
	if res == nil {
		return ""
	}
	rtmputils.SendTitleGrantedCallback(conn, res.Title.TitleID, res.Title.Titles, res.Title.SpecialTitles, res.Title.IsSpecial)
	_ = conn.SendCallback("onAddMoney", float64(charID), "moneyBind", float64(res.Silver), float64(res.Char.MoneyBind))
	h.Items.ApplyCharacterElementState(ctx, res.Char)
	h.Items.ApplyCharacterMakerSetState(ctx, res.Char)
	bonuses := h.Items.AggregateEquipmentStats(ctx, charID)
	rtmputils.SendExpAndLevelUpCallbacksWithEquipment(conn, res.Char, res.Exp, res.LeveledUp, &bonuses)
	if res.LeveledUp && h.Levels != nil {
		h.Levels.EmitLevelUp(ctx, charID, res.OldLevel, res.Char.Level)
	}
	return fmt.Sprintf("Chúc mừng bạn đạt hạng %d cuộc thi câu cá! Nhận %d kinh nghiệm, %d bạc khóa và danh hiệu 7 ngày.", res.Place, res.Exp, res.Silver)
}

func (h *Handler) sendHome() {
	for _, id := range h.Server.GetOnlineCharacterIDs() {
		charID, err := strconv.ParseInt(id, 10, 64)
		if err != nil {
			continue
		}
		if conn := h.conn(charID); conn != nil && h.onContestMap(conn) && !conn.IsInBattle() {
			h.Cancel(conn)
			h.move(charID, domain.HomeMapID)
		}
	}
}

func (h *Handler) payload(sp appfishing.Spawn) map[string]interface{} {
	entry := map[string]interface{}{"nid": sp.NPCID, "x": sp.X, "y": sp.Y, "name": h.name(sp.NPCID), "resCode": int64(0), "type": 1}
	if tpl := h.Data.GetNPC(sp.NPCID); tpl != nil {
		entry["resCode"], entry["type"] = int64(tpl.ResCode), int(tpl.Type)
	}
	return entry
}

func (h *Handler) AddTo(list map[string]interface{}, mapID, channelID int) {
	if mapID != domain.MapID || channelID != domain.ChannelID {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	for id, sp := range h.shown {
		list[strconv.Itoa(id)] = h.payload(sp)
	}
}

func (h *Handler) refreshSpawns() {
	want := map[int]appfishing.Spawn{}
	for _, sp := range h.Contest.Spawns() {
		want[sp.ID] = sp
	}
	var gone []int
	var fresh []appfishing.Spawn
	h.mu.Lock()
	for id := range h.shown {
		if _, stays := want[id]; !stays {
			delete(h.shown, id)
			gone = append(gone, id)
		}
	}
	for id, sp := range want {
		if _, known := h.shown[id]; !known {
			h.shown[id] = sp
			fresh = append(fresh, sp)
		}
	}
	h.mu.Unlock()
	h.showChange(gone, fresh)
}

func (h *Handler) showChange(gone []int, fresh []appfishing.Spawn) {
	for _, id := range gone {
		h.toContest("onNpcOff", id)
	}
	news := map[int]string{}
	for _, sp := range fresh {
		on := h.payload(sp)
		on["id"], on["map"] = sp.ID, strconv.Itoa(domain.MapID)
		h.toContest("onNpcOn", on)
		if sp.NPCID == domain.GoldenNPC || sp.NPCID == domain.ChestNPC {
			news[sp.NPCID] = h.name(sp.NPCID) + " đã xuất hiện ở nơi thi câu cá!"
		}
	}
	for _, text := range news {
		h.toContest("onSystemMidMsg", text)
	}
}

func (h *Handler) toContest(method string, arg interface{}) {
	h.Server.GetSceneManager().BroadcastToScene(domain.ChannelID, domain.MapID, 0, method, arg)
}
