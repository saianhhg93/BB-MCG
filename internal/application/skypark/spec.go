// Registration of Công Viên Trên Không as a dungeon run led by whoever opened it, and the fixed ids of its maps, hosts and chests.
//
// The group may split and form again inside the park, which stage 4 needs on Flash: a grouped member cannot click there.
package skypark

import (
	"time"

	"mcgame-server/internal/application/dungeonrun"
	domain "mcgame-server/internal/domain/skypark"
)

const (
	DungeonKey = "cong_vien_tren_khong"
	StageKey   = "dungeon_cong_vien_tren_khong"

	FirstMapID = 150001
	TownMapID  = 10

	GateNPC  = 2571
	SageNPC  = 421
	BoxNPC   = 2601
	ChestNPC = 2607

	MinLevel   = 50
	TeamMax    = 5
	RunMinutes = 180
	StageCount = domain.StageCount

	EasyItemID = 7223
	ShopID     = 9

	AchievementFirstBox = 6438
	AchievementLastBox  = 6439

	WeekResetDay  = time.Thursday
	WeekResetHour = 6
)

const (
	StageSpeed = iota + 1
	StageQuiz
	StageBalance
	StageBoxes
	StageSniper
	StagePower
)

type stageRule struct {
	Name  string
	Hosts []int
	Host  dungeonrun.Point
	Easy  bool
}

var stageRules = [StageCount]stageRule{
	{Name: "Thách Đấu Tốc Độ", Hosts: []int{2603}, Host: dungeonrun.Point{X: 880, Y: 690}, Easy: true},
	{Name: "Trả Lời Ăn Ý", Hosts: []int{2604}, Host: dungeonrun.Point{X: 880, Y: 690}, Easy: true},
	{Name: "Huấn Luyện Cân Bằng", Hosts: []int{2598, 2599}, Host: dungeonrun.Point{X: 990, Y: 620}, Easy: true},
	{Name: "Hộp Quà Bí Ẩn", Hosts: []int{2606}, Host: dungeonrun.Point{X: 510, Y: 540}, Easy: true},
	{Name: "Bắn Tỉa Chuẩn Xác", Hosts: []int{2602}, Host: dungeonrun.Point{X: 880, Y: 690}},
	{Name: "Kiểm Tra Chiến Lực", Hosts: []int{2605}, Host: dungeonrun.Point{X: 1020, Y: 620}},
}

func MapOf(stage int) int {
	return FirstMapID + stage - 1
}

func StageName(stage int) string {
	if stage < 1 || stage > StageCount {
		return ""
	}
	return stageRules[stage-1].Name
}

func IsHost(npcID int) bool {
	for _, rule := range stageRules {
		for _, host := range rule.Hosts {
			if host == npcID {
				return true
			}
		}
	}
	return false
}

func Spec() dungeonrun.DungeonSpec {
	maps := make([]int, 0, StageCount)
	for stage := 1; stage <= StageCount; stage++ {
		maps = append(maps, MapOf(stage))
	}
	return dungeonrun.DungeonSpec{
		Key:         DungeonKey,
		Name:        "Công Viên Trên Không",
		StageKey:    StageKey,
		Maps:        maps,
		EntryMap:    FirstMapID,
		ExitMap:     TownMapID,
		MinLevel:    MinLevel,
		MinPlayers:  1,
		Duration:    RunMinutes * time.Minute,
		FixedLeader: true,
	}
}

func init() {
	dungeonrun.RegisterSpec(Spec())
}
