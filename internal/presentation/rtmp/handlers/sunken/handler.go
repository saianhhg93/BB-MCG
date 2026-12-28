// Sunken City RTMP handlers: the panel, entering or rejoining a run, stepping out, and last week's rank gift.
package sunken

import (
	"context"
	"strconv"
	"sync"

	appchar "mcgame-server/internal/application/character"
	appcombat "mcgame-server/internal/application/combat"
	"mcgame-server/internal/application/dungeonrun"
	appgroup "mcgame-server/internal/application/group"
	appitem "mcgame-server/internal/application/item"
	appsunken "mcgame-server/internal/application/sunken"
	apptitle "mcgame-server/internal/application/title"
	combatdomain "mcgame-server/internal/domain/combat"
	"mcgame-server/internal/infrastructure/rtmp"
	rtmputils "mcgame-server/internal/presentation/rtmp/utils"

	"go.uber.org/zap"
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

type TitleGranter interface {
	GrantTitle(ctx context.Context, characterID int64, titleID int) (apptitle.GrantResult, error)
}

type ItemGranter interface {
	GrantItem(ctx context.Context, charID int64, templateID, qty int) error
}

type Deps struct {
	City    *appsunken.Service
	Runs    *dungeonrun.Service
	Groups  *appgroup.Service
	Chars   *appchar.Service
	Items   *appitem.Service
	Gifts   ItemGranter
	Titles  TitleGranter
	Battles BattleStarter
	Scenes  Transporter
	Places  SafePoints
	Server  *rtmp.Server
	Logger  *zap.Logger
}

type Handler struct {
	Deps
	mu      sync.Mutex
	busy    map[int64]bool
	parcels map[int64]parcel
}

func NewHandler(deps Deps) *Handler {
	if deps.Logger == nil {
		deps.Logger = zap.NewNop()
	}
	return &Handler{Deps: deps, busy: make(map[int64]bool), parcels: make(map[int64]parcel)}
}

func (h *Handler) RegisterHandlers(dispatcher *rtmp.RPCDispatcher) {
	dispatcher.Register("sunkenGetData", h.SunkenGetData)
	dispatcher.Register("sunkenEnter", h.SunkenEnter)
	dispatcher.Register("sunkenLeave", h.SunkenLeave)
	dispatcher.Register("sunkenTopAwardTake", h.SunkenTopAwardTake)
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

func (h *Handler) afk(ctx context.Context, charID int64) map[int64]bool {
	out := map[int64]bool{}
	if h.Groups == nil {
		return out
	}
	if g, err := h.Groups.GetGroupByMember(ctx, charID); err == nil && g != nil {
		for _, m := range g.Members {
			out[m.CharID] = m.AFK
		}
	}
	return out
}

func (h *Handler) team(ctx context.Context, charID int64) (team []appsunken.TeamMate, leader bool) {
	add := func(id int64, afk bool) {
		mate := appsunken.TeamMate{ID: id, Away: true}
		own, conn := h.conn(charID), h.conn(id)
		if own != nil && conn != nil && !afk && !h.inBattle(id, conn) {
			mapID, _ := conn.GetSceneInfo()
			mate.Away = mapID != appsunken.PortMapID || conn.GetChannelID() != own.GetChannelID()
		}
		team = append(team, mate)
	}
	if h.Groups != nil {
		if g, err := h.Groups.GetGroupByMember(ctx, charID); err == nil && g != nil {
			for _, first := range []bool{true, false} {
				for _, m := range g.Members {
					if (m.CharID == g.LeaderID) == first {
						add(m.CharID, m.AFK)
					}
				}
			}
			return team, g.LeaderID == charID
		}
	}
	add(charID, false)
	return team, false
}

func (h *Handler) SunkenGetData(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil {
		return map[string]interface{}{}, nil
	}
	charID := ctx.Connection.GetCharacterID()
	team, _ := h.team(ctx.Context, charID)
	panel, err := h.City.Panel(ctx.Context, charID, team)
	if err != nil {
		h.Logger.Error("sunken panel not built", zap.Int64("char_id", charID), zap.Error(err))
		return map[string]interface{}{}, nil
	}
	return panel, nil
}

func refusal(key string) map[string]interface{} {
	return map[string]interface{}{"f": false, "e": key}
}

func (h *Handler) SunkenEnter(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil {
		return refusal(appsunken.ErrKeyClosed), nil
	}
	charID := ctx.Connection.GetCharacterID()
	mapID, _ := ctx.Connection.GetSceneInfo()
	if mapID != appsunken.PortMapID || h.inBattle(charID, ctx.Connection) {
		return refusal(appsunken.ErrKeyAway), nil
	}
	if run, city, ok := h.City.RunOf(charID); ok {
		if run.ChannelID != ctx.Connection.GetChannelID() || !h.bringIn(run, city, charID) {
			return refusal(appsunken.ErrKeyAway), nil
		}
		return map[string]interface{}{"f": true}, nil
	}
	if key := h.openRun(ctx, charID); key != "" {
		return refusal(key), nil
	}
	return map[string]interface{}{"f": true}, nil
}

func (h *Handler) openRun(ctx *rtmp.RPCContext, charID int64) string {
	team, leader := h.team(ctx.Context, charID)
	if !leader || len(team) < appsunken.TeamMin || len(team) > appsunken.TeamMax {
		return appsunken.ErrKeyAway
	}
	ids := make([]int64, 0, len(team))
	for _, mate := range team {
		ids = append(ids, mate.ID)
	}
	if !h.Runs.TryBeginEntry(ids) {
		return appsunken.ErrKeyAway
	}
	defer h.Runs.EndEntry(ids)
	refused, level, err := h.City.Refusals(ctx.Context, team)
	if err != nil {
		h.Logger.Error("sunken team not checked", zap.Int64("char_id", charID), zap.Error(err))
		return appsunken.ErrKeyClosed
	}
	for _, id := range ids {
		if key := refused[id]; key != "" {
			return key
		}
	}
	run, key, err := h.City.Start(ctx.Context, charID, ctx.Connection.GetChannelID(), ids, level)
	if err != nil {
		h.Logger.Error("sunken run not opened", zap.Int64("char_id", charID), zap.Error(err))
	}
	if run == nil {
		return key
	}
	city := appsunken.CityOf(&run.Progress)
	for _, id := range ids {
		h.bringIn(run, city, id)
	}
	return ""
}

func (h *Handler) bringIn(run *dungeonrun.Run, city *appsunken.City, charID int64) bool {
	conn := h.conn(charID)
	if conn == nil || city == nil {
		return false
	}
	conn.SetInstanceRunID(run.ID)
	x, y := h.Places.GetSafePoint(city.MapID())
	if !h.Scenes.TransportPlayer(charID, city.MapID(), x, y) {
		conn.SetInstanceRunID(0)
		return false
	}
	_ = conn.SendCallback("onSunkenState", h.City.HUD(run))
	return true
}

func (h *Handler) sendToPort(charID int64) {
	conn := h.conn(charID)
	if conn == nil {
		return
	}
	conn.SetInstanceRunID(0)
	x, y := h.Places.GetSafePoint(appsunken.PortMapID)
	h.Scenes.TransportPlayer(charID, appsunken.PortMapID, x, y)
}

func (h *Handler) SunkenLeave(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil {
		return true, nil
	}
	charID := ctx.Connection.GetCharacterID()
	mapID, _ := ctx.Connection.GetSceneInfo()
	if !dungeonrun.IsDungeonMap(mapID) || h.inBattle(charID, ctx.Connection) {
		return false, nil
	}
	if run, city, ok := h.City.RunOf(charID); ok && city.Finished() {
		h.payBeans(ctx.Context, run.ID, city.Stage, charID)
		if _, err := h.Runs.MarkLeft(ctx.Context, run.ID, charID); err != nil {
			h.Logger.Error("sunken member not released", zap.Int64("char_id", charID), zap.Error(err))
		}
	}
	h.sendToPort(charID)
	h.OnStepOut(charID)
	return true, nil
}

func (h *Handler) OnStepOut(charID int64) {
	if conn := h.conn(charID); conn != nil {
		_ = conn.SendCallback("onSunkenState", nil)
	}
}

func (h *Handler) SunkenTopAwardTake(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil {
		return false, nil
	}
	charID := ctx.Connection.GetCharacterID()
	count, rank, week, err := h.City.ClaimTopGift(ctx.Context, charID)
	if err != nil {
		h.Logger.Error("sunken rank gift not claimed", zap.Int64("char_id", charID), zap.Error(err))
	}
	if err != nil || count == 0 {
		return false, nil
	}
	if err := h.Gifts.GrantItem(ctx.Context, charID, appsunken.TopGiftItemID, count); err != nil {
		h.City.ReturnTopGift(ctx.Context, week, charID)
		_ = ctx.Connection.SendCallback("onSystemMidMsg", "Không nhận được quà, hãy dọn túi đồ rồi thử lại.")
		return false, nil
	}
	if rank == 1 {
		h.giveTitle(ctx.Context, charID, appsunken.TitleChampion)
	}
	return true, nil
}

func (h *Handler) giveTitle(ctx context.Context, charID int64, titleID int) {
	if h.Titles == nil {
		return
	}
	res, err := h.Titles.GrantTitle(ctx, charID, titleID)
	if err != nil {
		h.Logger.Error("sunken title not granted", zap.Int64("char_id", charID), zap.Int("title_id", titleID), zap.Error(err))
		return
	}
	if conn := h.conn(charID); conn != nil && res.Added {
		rtmputils.SendTitleGrantedCallback(conn, res.TitleID, res.Titles, res.SpecialTitles, res.IsSpecial)
	}
}
