// Đại Tiệc Pháp Thuật requests (AnniversaryPanel, FarmMaster, StoneMaster, CubeMaster). The panels redraw from the answer and the cube even
// moves before it asks, so a refused action answers with the untouched game and a note. The score is sent only when the game is over.
package magicparty

import (
	"context"
	"math"

	appitem "mcgame-server/internal/application/item"
	appmagicparty "mcgame-server/internal/application/magicparty"
	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	domain "mcgame-server/internal/domain/magicparty"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

const noteFailed = "Không thể xử lý yêu cầu, vui lòng thử lại."

type GameData interface {
	GetNPC(id int) *models.NpcTemplate
}

type Bag interface {
	BuildClientItemDTO(it *domainitem.Item) map[string]interface{}
}

type Deps struct {
	Party  *appmagicparty.Service
	Bag    Bag
	Data   GameData
	Logger *zap.Logger
}

type Handler struct{ Deps }

type (
	object = map[string]interface{}
	farm   = appmagicparty.Table[domain.FarmGame]
	scale  = appmagicparty.Table[domain.ScaleGame]
	cube   = appmagicparty.Table[domain.CubeGame]
)

func NewHandler(deps Deps) *Handler {
	if deps.Logger == nil {
		deps.Logger = zap.NewNop()
	}
	return &Handler{Deps: deps}
}

func (h *Handler) RegisterHandlers(d *rtmp.RPCDispatcher) {
	s := h.Party
	d.Register("getFarmMasterData", answer(0, func(c context.Context, id int64, _ []int) (*farm, error) { return s.OpenFarm(c, id) }, farmView))
	d.Register("openUpWasteland", answer(2, func(c context.Context, id int64, a []int) (*farm, error) { return s.Jump(c, id, a[0], a[1]) }, farmView))
	d.Register("clearRock", answer(2, func(c context.Context, id int64, a []int) (*farm, error) { return s.Blast(c, id, a[0], a[1]) }, farmView))
	d.Register("addFarmMasterTimes", answer(0, func(c context.Context, id int64, _ []int) (*farm, error) { return s.BuyDynamite(c, id) }, dynamiteView))
	d.Register("endFarmMaster", answer(0, func(c context.Context, id int64, _ []int) (*farm, error) { return s.EndFarm(c, id) }, score[domain.FarmGame]))

	d.Register("getWeightMasterData", answer(0, func(c context.Context, id int64, _ []int) (*scale, error) { return s.OpenScale(c, id) }, scaleView))
	d.Register("addStoneToSteelyard", answer(1, func(c context.Context, id int64, a []int) (*scale, error) { return s.PutStone(c, id, a[0]) }, scaleView))
	d.Register("removeStoneFromSteelyard", answer(2, func(c context.Context, id int64, a []int) (*scale, error) { return s.DigStone(c, id, a[0], a[1]) }, scaleView))
	d.Register("addWeightMasterTimes", answer(0, func(c context.Context, id int64, _ []int) (*scale, error) { return s.BuyShovel(c, id) }, scaleView))
	d.Register("seeTheTrueWeight", answer(0, func(c context.Context, id int64, _ []int) (*scale, error) { return s.Peek(c, id) }, scaleView))
	d.Register("endWeightMasterGame", answer(0, func(c context.Context, id int64, _ []int) (*scale, error) { return s.EndScale(c, id) }, scaleView))

	d.Register("getMagicCubeData", answer(0, func(c context.Context, id int64, _ []int) (*cube, error) { return s.OpenCube(c, id) }, cubeView))
	d.Register("moveMagicCubeByClient", answer(3, func(c context.Context, id int64, a []int) (*cube, error) { return s.MoveCube(c, id, a[0], a[1], a[2]) }, cubeView))
	d.Register("addmoveMagicCubeTimes", answer(0, func(c context.Context, id int64, _ []int) (*cube, error) { return s.BuyMove(c, id) }, cubeView))
	d.Register("changeMagicCube", answer(0, func(c context.Context, id int64, _ []int) (*cube, error) { return s.Recolour(c, id) }, cubeView))
	d.Register("replaceMagicCube", answer(2, func(c context.Context, id int64, a []int) (*cube, error) { return s.SwapCube(c, id, a[0], a[1]) }, cubeView))
	d.Register("endMagicCubeGame", answer(0, func(c context.Context, id int64, _ []int) (*cube, error) { return s.EndCube(c, id) }, score[domain.CubeGame]))

	d.Register("updateAnniversaryRank", h.ownRank)
	d.Register("updateAnniPerRank", emptyRank(2))
	d.Register("updateAnniversaryCrossRank", emptyRank(3))
	d.Register("getAnniversaryAward", h.award(s.ClaimDay))
	d.Register("getAnniversaryAwardFinal", h.award(s.ClaimWeek))
}

func player(ctx *rtmp.RPCContext) int64 {
	if ctx == nil || ctx.Connection == nil {
		return 0
	}
	return ctx.Connection.GetCharacterID()
}

func note(conn *rtmp.Connection, text string) { _ = conn.SendCallback("onSystemMidMsgOrNote", text) }

func whole(raw interface{}) (int, bool) {
	switch v := raw.(type) {
	case float64:
		return int(v), v == math.Trunc(v) && math.Abs(v) < 1<<30
	case int:
		return v, true
	}
	return 0, false
}

func numbers(args []interface{}, count int) ([]int, bool) {
	if len(args) < count {
		return nil, false
	}
	out := make([]int, count)
	for i := range out {
		n, ok := whole(args[i])
		if !ok {
			return nil, false
		}
		out[i] = n
	}
	return out, true
}

func answer[G any](count int, act func(context.Context, int64, []int) (*appmagicparty.Table[G], error), view func(*appmagicparty.Table[G]) interface{}) rtmp.HandlerFunc {
	return func(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
		charID := player(ctx)
		list, ok := numbers(args, count)
		if charID <= 0 || !ok {
			return nil, nil
		}
		t, err := act(ctx.Context, charID, list)
		if err != nil {
			note(ctx.Connection, appitem.RefusalText(err, noteFailed))
		}
		if t == nil {
			return nil, nil
		}
		if err == nil && t.Char != nil {
			tellWallet(ctx.Connection, charID, t.Char, t.Paid, t.Over, t.Earned)
		}
		return view(t), nil
	}
}

func tellWallet(conn *rtmp.Connection, charID int64, char *domainchar.Character, paid, over bool, earned int) {
	if paid {
		_ = conn.SendCallback("onUPP", object{"gold": char.Gold})
	}
	if !over {
		return
	}
	if earned > 0 {
		_ = conn.SendCallback("onAddMoney", float64(charID), pointKey(), float64(earned), float64(char.AnniversaryPoint))
	}
	note(conn, endNote(earned))
}
