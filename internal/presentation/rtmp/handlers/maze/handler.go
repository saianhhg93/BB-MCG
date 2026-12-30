// Mê Trận handlers: the maze RPCs of both clients, the guide in the maze, and the menus the server shows.
//
// The H5 client has a panel for every event and opens it when the server pushes the event. The Flash client never listens
// for those pushes, so it gets the same choices as an NPC menu. Questions always use a menu, because the question panel of
// the clients reports its own score and that score cannot be trusted.
package maze

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"

	appchar "mcgame-server/internal/application/character"
	appcombat "mcgame-server/internal/application/combat"
	"mcgame-server/internal/application/dungeonrun"
	appgroup "mcgame-server/internal/application/group"
	appitem "mcgame-server/internal/application/item"
	appmaze "mcgame-server/internal/application/maze"
	domainchar "mcgame-server/internal/domain/character"
	combatdomain "mcgame-server/internal/domain/combat"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/infrastructure/rtmp"
	combathandler "mcgame-server/internal/presentation/rtmp/handlers/combat"
	"mcgame-server/pkg/guard"

	"go.uber.org/zap"
)

const (
	scriptPrefix = "me_tran_"
	luckBuff     = 3372
	settleDelay  = 300 * time.Millisecond
	loginDelay   = 3 * time.Second

	noteOutside = "Bạn không ở trong Mê Trận."
	noteBusy    = "Hãy kết thúc trận đấu trước."
	noteFailed  = "Không thể lưu tiến độ, vui lòng thử lại."
)

type Transporter interface {
	TransportPlayer(charID int64, mapID, x, y int) bool
}

type SafePoints interface {
	GetSafePoint(mapID int) (int, int)
}

type Battles interface {
	StartStageBattle(ctx context.Context, roster []int64, mapID, channelID int, enemies []appcombat.NPCTemplateData, playerInFront bool, bossCtx *combatdomain.BossContext) (*combatdomain.Battle, error)
	IsCharacterInBattle(charID int64) bool
	ChangeVitals(ctx context.Context, charID int64, change combathandler.VitalsChange) error
}

type RewardPayer interface {
	FlushPendingForChar(ctx context.Context, conn *rtmp.Connection, char *domainchar.Character, sendCallbacks bool) (bagFull bool, notice string)
}

type MedalGiver interface {
	AddMedalToBag(ctx context.Context, charID int64, tid, count int) (int, int, error)
}

type TaskRecorder interface {
	RecordTask(ctx context.Context, charID int64, taskID string, countDelta int) error
}

type GameData interface {
	GetItem(id int) *models.ItemTemplateTemplate
	ListAnswers() []*models.AnswerTemplate
}

type Deps struct {
	Maze    *appmaze.Service
	Runs    *dungeonrun.Service
	Groups  *appgroup.Service
	Chars   *appchar.Service
	Items   *appitem.Service
	Battles Battles
	Scenes  Transporter
	Places  SafePoints
	Rewards RewardPayer
	Medals  MedalGiver
	Daily   TaskRecorder
	Data    GameData
	Server  *rtmp.Server
	Logger  *zap.Logger
	Later   func(wait time.Duration, fn func())
}

type Handler struct {
	Deps
	mu        sync.Mutex
	parcels   map[int64]parcel
	questions map[int64]question
	busy      map[int64]bool
}

func NewHandler(deps Deps) *Handler {
	if deps.Logger == nil {
		deps.Logger = zap.NewNop()
	}
	if deps.Later == nil {
		deps.Later = func(wait time.Duration, fn func()) {
			time.AfterFunc(wait, func() { guard.Do(deps.Logger, "maze follow-up", fn) })
		}
	}
	return &Handler{Deps: deps, parcels: make(map[int64]parcel), questions: make(map[int64]question), busy: make(map[int64]bool)}
}

func (h *Handler) RegisterHandlers(dispatcher *rtmp.RPCDispatcher) {
	for method, fn := range map[string]func(v *visit, args []interface{}) interface{}{
		"getMazePreDate":     h.preData,
		"refreshMaze":        h.refresh,
		"enterMaze":          h.enter,
		"getMazeData":        h.mazeData,
		"mazeLeave":          h.leaveNow,
		"mazeBuyRecoverNum":  func(v *visit, _ []interface{}) interface{} { return h.buyCharges(v, 0, 1) },
		"mazeBuySkipNum":     func(v *visit, _ []interface{}) interface{} { return h.buyCharges(v, 1, 0) },
		"mazeConfirm":        func(v *visit, _ []interface{}) interface{} { return h.confirm(v) },
		"mazeSkip":           func(v *visit, _ []interface{}) interface{} { return h.skip(v) },
		"answerMazeQuestion": func(*visit, []interface{}) interface{} { return nil },
		"getMazeShopItem":    func(*visit, []interface{}) interface{} { return offersWire() },
		"buyMazeShopItem":    func(v *visit, args []interface{}) interface{} { return h.buyOffer(v, field(args, "index")) },
		"getMazeLottery":     func(v *visit, _ []interface{}) interface{} { return map[string]interface{}{"index": h.draw(v)} },
		"mazeDrop":           func(v *visit, args []interface{}) interface{} { return h.drop(v, field(args, "index")) },
		"mazeRecover":        h.recoverCall,
	} {
		dispatcher.Register(method, func(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
			return h.serve(ctx, fn, args), nil
		})
	}
}

type visit struct {
	*rtmp.RPCContext
	charID int64
	run    *dungeonrun.Run
	walk   *appmaze.Walk
}

func (h *Handler) serve(ctx *rtmp.RPCContext, fn func(v *visit, args []interface{}) interface{}, args []interface{}) interface{} {
	if ctx == nil || ctx.Connection == nil {
		return nil
	}
	charID := ctx.Connection.GetCharacterID()
	if charID <= 0 || !h.hold(charID) {
		return nil
	}
	defer h.release(charID)
	return fn(&visit{RPCContext: ctx, charID: charID}, args)
}

func (h *Handler) enterable(v *visit) string {
	run, walk, ok := h.Maze.WalkFor(v.charID)
	mapID, _ := v.Connection.GetSceneInfo()
	if !ok || mapID != appmaze.MapID || v.Connection.GetInstanceRunID() != run.ID {
		return noteOutside
	}
	v.run, v.walk = run, walk
	if v.Connection.IsInBattle() || h.Battles.IsCharacterInBattle(v.charID) {
		return noteBusy
	}
	return ""
}

func (h *Handler) ready(v *visit) bool {
	if refused := h.enterable(v); refused != "" {
		note(v.Connection, refused)
		return false
	}
	return true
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

func (h *Handler) failed(v *visit, what string, err error) {
	h.Logger.Error("maze: "+what, zap.Int64("char_id", v.charID), zap.Error(err))
	note(v.Connection, noteFailed)
}

func (h *Handler) itemName(id int) string {
	if h.Data != nil {
		if tpl := h.Data.GetItem(id); tpl != nil && tpl.Name != "" {
			return tpl.Name
		}
	}
	return fmt.Sprintf("Vật phẩm %d", id)
}

func note(conn *rtmp.Connection, text string) {
	if conn != nil && text != "" {
		_ = conn.SendCallback("onSystemMidMsg", text)
	}
}

func field(args []interface{}, name string) int {
	if len(args) == 0 {
		return 0
	}
	req, _ := args[0].(map[string]interface{})
	switch n := req[name].(type) {
	case int:
		return n
	case int64:
		return int(n)
	case float64:
		return int(n)
	}
	return 0
}

func (h *Handler) ClickSpawn(ctx *rtmp.RPCContext, charID int64, _ dungeonrun.Spawn) interface{} {
	return h.serve(ctx, func(v *visit, _ []interface{}) interface{} {
		if h.ready(v) && !h.over(v) {
			h.menu(v.Connection, v.run, v.walk)
		}
		return nil
	}, nil)
}

func (h *Handler) RunScript(ctx *rtmp.RPCContext, charID int64, funcID string) bool {
	rest, ok := strings.CutPrefix(funcID, scriptPrefix)
	if !ok {
		return false
	}
	parts := strings.Split(rest, "_")
	step, arg := number(parts, 1), number(parts, 2)
	h.serve(ctx, func(v *visit, _ []interface{}) interface{} {
		if !h.ready(v) || h.over(v) {
			return nil
		}
		if step != v.walk.Step {
			h.present(v.Connection, v.run, v.walk)
			return nil
		}
		h.choose(v, parts[0], arg)
		return nil
	}, nil)
	return true
}

func number(parts []string, at int) int {
	if at >= len(parts) {
		return 0
	}
	n, _ := strconv.Atoi(parts[at])
	return n
}

func (h *Handler) choose(v *visit, what string, arg int) {
	switch what {
	case "confirm":
		h.confirm(v)
	case "skip":
		h.skip(v)
	case "buy":
		if h.buyOffer(v, arg) == arg && v.walk.Phase == appmaze.PhaseShop {
			h.menu(v.Connection, v.run, v.walk)
		}
	case "pass":
		h.passShop(v)
	case "draw":
		h.draw(v)
	case "drops":
		h.dropMenu(v)
	case "drop":
		h.drop(v, arg)
		h.dropMenu(v)
	case "ask":
		h.ask(v)
	case "answer":
		h.answer(v, arg)
	case "kit":
		h.kitMenu(v)
	case "heal":
		h.heal(v)
	case "moreskip":
		h.buyCharges(v, 1, 0)
		h.kitMenu(v)
	case "moreheal":
		h.buyCharges(v, 0, 1)
		h.kitMenu(v)
	case "back":
		h.menu(v.Connection, v.run, v.walk)
	case "exit":
		h.list(v.Connection, v.run, v.walk, "Rời Mê Trận bây giờ sẽ mất lượt hôm nay và không nhận được rương cuối. Vẫn rời chứ?",
			choice{"Vẫn rời", "exityes", 0}, choice{"Ở lại", "back", 0})
	case "exityes":
		h.exit(v, v.run)
	}
}
