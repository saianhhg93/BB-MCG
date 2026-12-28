// Registration of Mê Trận as a one-player dungeon run, the 14 cell kinds, and the way from GO to END.
//
// The mini map of both clients is a board of 6 columns and 9 rows: cell 0 is GO and cell 53 is END. The walk is straight
// (M28): the server goes right and down in turns, 13 moves in all, so 25 actions leave room for detours.
package maze

import (
	"time"

	"mcgame-server/internal/application/dungeonrun"
)

const (
	DungeonKey = "me_tran"
	StageKey   = "dungeon_me_tran"
	Name       = "Mê Trận"

	MapID      = 2007
	ExitMapID  = dungeonrun.SafeReturnMapID
	MinLevel   = 120
	RunMinutes = 60
	ActivityID = "36"

	GuideNPC  = 2573
	GuideName = "Người Dẫn Đường Mê Trận"
	guideX    = 740
	guideY    = 260
	wireCells = 53

	CellHop     = 1
	CellWarp    = 2
	CellTire    = 3
	CellRest    = 4
	CellSpring  = 5
	CellTrap    = 6
	CellLuck    = 7
	CellShop    = 8
	CellLottery = 9
	CellQuiz    = 10
	CellRiot    = 11
	CellElite   = 12
	CellAmbush  = 13
	CellBoss    = 14
)

var Route = [...]int{0, 1, 7, 8, 14, 15, 21, 22, 28, 29, 35, 41, 47, 53}

const End = len(Route) - 1

type cellText struct {
	Name string
	What string
}

var cellTexts = map[int]cellText{
	CellHop:     {"Tâm Khiêu Ma Pháp", "Chuyển đến 1 vị trí ngẫu nhiên trong phạm vi từ 1 - 2 ô."},
	CellWarp:    {"Không Gian Mộng Ảo", "Chuyển đến Điểm Đầu hoặc Điểm Cuối."},
	CellTire:    {"Giảm Thiểu Hành Động", "Giảm ngẫu nhiên từ 1 - 3 Lực Hành Động."},
	CellRest:    {"Gia Tăng Hành Động", "Tăng ngẫu nhiên từ 1 - 3 Lực Hành Động."},
	CellSpring:  {"Tuyền Thủy Sinh Mệnh", "Nhân vật và pet hồi phục 20% HP."},
	CellTrap:    {"Cạm Bẫy Chí Mạng", "Nhân vật và pet mất 20% HP."},
	CellLuck:    {"Nữ Thần May Mắn", "Tăng 20% tấn công, tốc độ, phòng ngự và giới hạn HP trong các trận còn lại của lượt này."},
	CellShop:    {"Giảm Giá Tinh Phẩm", "Có cơ hội mua vật phẩm giảm giá."},
	CellLottery: {"Khai Mở Bảo Rương", "Có cơ hội rút nhận bảo vật."},
	CellQuiz:    {"Đáp Án Trí Tuệ", "Trả lời 5 câu hỏi, càng đúng nhiều càng nhận nhiều EXP."},
	CellRiot:    {"Quái Vật Làm Loạn", "Thắng thì nhận EXP, thua thì nhân vật và pet mất 20% HP."},
	CellElite:   {"Tiểu Đội Tinh Anh", "Thắng thì nhận EXP, thua thì nhân vật và pet mất 20% HP."},
	CellAmbush:  {"Mật Lâm Ngộ Tập", "Thắng thì nhận EXP, thua thì nhân vật và pet mất 20% HP."},
	CellBoss:    {"Khiêu Chiến BOSS", "Thắng thì nhận EXP, thua thì nhân vật và pet mất 20% HP."},
}

func CellName(kind int) string { return cellTexts[kind].Name }

func CellWhat(kind int) string { return cellTexts[kind].What }

func Spec() dungeonrun.DungeonSpec {
	return dungeonrun.DungeonSpec{
		Key:        DungeonKey,
		Name:       Name,
		StageKey:   StageKey,
		Maps:       []int{2007, 2008, 2009},
		EntryMap:   MapID,
		ExitMap:    ExitMapID,
		MinLevel:   MinLevel,
		MinPlayers: 1,
		Duration:   RunMinutes * time.Minute,
	}
}

func init() {
	dungeonrun.RegisterSpec(Spec())
}
