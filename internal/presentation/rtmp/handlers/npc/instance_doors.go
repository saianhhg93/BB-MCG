// Instance door NPC handlers for the 8 world-map entrance NPCs and their interior exits.
// Mê Huyễn Động is maps 2003 and 2004 (copy_flag 3). Maps 2001 and 2002 carry the same name but are ordinary maps.
package npc

import (
	"fmt"
	"strings"

	"mcgame-server/internal/application/dungeonrun"
	apptower "mcgame-server/internal/application/tower"
	"mcgame-server/internal/domain/activitytime"
	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

type instanceDoorSpec struct {
	NPCID       int
	Key         string
	Name        string
	MinLevel    int
	TicketID    int
	TicketName  string
	TargetMap   int
	RequiredMap int
	Prompt      string
}

var instanceDoorSpecs = []instanceDoorSpec{
	{
		NPCID: 1616, Key: "me_huyen_dong", Name: "Mê Huyễn Động",
		MinLevel: 50, TicketID: 3018, TicketName: "Hoa Mê Ảo", TargetMap: 2003,
		Prompt: "Mê Huyễn Động đầy rẫy cạm bẫy và yêu quái. Yêu cầu cấp 50 và mang theo [Hoa Mê Ảo].",
	},
	{
		NPCID: 198, Key: "kho_bau_dai_mac", Name: "Kho Báu Đại Mạc",
		MinLevel: 60, TicketID: 293, TicketName: "Nghi Thức Thạch Bản", TargetMap: 500,
		Prompt: "Kho Báu Đại Mạc ẩn giấu nhiều cổ vật. Yêu cầu cấp 60 và mang theo [Nghi Thức Thạch Bản].",
	},
	{
		NPCID: 969, Key: "luc_tien_canh", Name: "Lục Tiên Cảnh",
		MinLevel: 80, TicketID: 1973, TicketName: "Chìa Khóa Tiên Cảnh", TargetMap: 505,
		Prompt: "Lục Tiên Cảnh là nơi tu luyện linh khí. Yêu cầu cấp 80 và mang theo [Chìa Khóa Tiên Cảnh].",
	},
	{
		NPCID: 1559, Key: "liet_diem_tham_uyen", Name: "Liệt Diễm Thâm Uyên",
		MinLevel: 90, TicketID: 2845, TicketName: "Truyền Thuyết Thâm Uyên", TargetMap: 517,
		Prompt: "Liệt Diễm Thâm Uyên rực lửa hiểm nguy. Yêu cầu cấp 90 và mang theo [Truyền Thuyết Thâm Uyên].",
	},
	{
		NPCID: 992, Key: "lang_huyet", Name: "Trở Về Lang Huyệt",
		MinLevel: 100, TicketID: 2016, TicketName: "Răng Sói Bạch Kim", TargetMap: 510,
		Prompt: "Lang Huyệt Động là sào huyệt sói dữ. Yêu cầu cấp 100 và mang theo [Răng Sói Bạch Kim].",
	},
	{
		NPCID: dungeonrun.DigitalDoorNPCID, Key: dungeonrun.DigitalWorldKey, Name: "Thế Giới Số",
		MinLevel: dungeonrun.DigitalMinLevel, TicketID: dungeonrun.DigitalTicketID, TicketName: dungeonrun.DigitalTicketName,
		TargetMap: dungeonrun.DigitalForestMap, RequiredMap: dungeonrun.DigitalExitMap,
		Prompt: "Thế Giới Số đang bị Ác Ma Thú thống trị. Cần nhóm từ 2 người, cấp 151 trở lên, mỗi người mang theo một [Thời Không Đăng] còn hạn (nhận nhiệm vụ ở Sứ Giả Mở Phụ Bản). Mỗi ngày vào một lần, tối đa 180 phút. Trưởng nhóm lúc vào phải ở lại đến cuối, nếu rời đi thì cả phiên kết thúc.",
	},
	{
		NPCID: 2513, Key: "tham_hiem_di_tich", Name: "Thám Hiểm Di Tích",
		MinLevel: 50, TicketID: 6104, TicketName: "Bản Đồ Di Tích", TargetMap: 582,
		Prompt: "Ta phát hiện 1 đường hầm vào di tích cổ xưa. Yêu cầu cấp 50 và mang theo [Bản Đồ Di Tích].",
	},
	{
		NPCID: dungeonrun.KhongGianEntryNPCID, Key: dungeonrun.KhongGianKey, Name: "Không Gian Đa Chiều",
		MinLevel: dungeonrun.KhongGianMinLevel, TicketID: dungeonrun.KhongGianTicketID, TicketName: dungeonrun.KhongGianTicketName,
		TargetMap: dungeonrun.KhongGianFloor1MapID, RequiredMap: dungeonrun.KhongGianExitMapID,
		Prompt: "Không Gian Đa Chiều có hai tầng, mỗi chuyến 60 phút. Yêu cầu cấp 50, mỗi người mang theo một [Sách Không Gian Đa Chiều]. Tầng 1 toàn quái bay, nhớ chuẩn bị vật phẩm bay.",
	},
	{
		NPCID: dungeonrun.MatDaoEntryNPCID, Key: dungeonrun.MatDaoKey, Name: "Mật Đạo",
		MinLevel: dungeonrun.MatDaoMinLevel, TicketID: 0, TicketName: "",
		TargetMap: dungeonrun.MatDaoFloor1MapID, RequiredMap: dungeonrun.MatDaoExitMapID,
		Prompt: "Quân đoàn Hắc Lĩnh đang tràn vào Mật Đạo. Mở 21:00–22:00 mỗi ngày, cấp 30 trở lên, phí 20 vàng mỗi người, mỗi ngày vào một lần và ở tối đa 60 phút. Quái mạnh theo người cấp cao nhất trong nhóm.",
	},
	{
		NPCID: dungeonrun.WarSpacePaidNPCID, Key: dungeonrun.WarSpaceKey, Name: dungeonrun.WarSpaceName,
		MinLevel: dungeonrun.WarSpacePaidLevel, TargetMap: dungeonrun.WarSpaceMapID, RequiredMap: dungeonrun.WarSpaceExitMapID,
		Prompt: fmt.Sprintf("Ta có thể đưa ngươi vào Không Gian Ma Chiến, nơi có Quái Vật Thần Bí mang linh kiện của Dê Con. Yêu cầu cấp %d, phí %d vàng mỗi người, ở tối đa 60 phút. Người đang Thiếu Dưỡng Khí chưa thể vào.", dungeonrun.WarSpacePaidLevel, dungeonrun.WarSpacePaidGold),
	},
}

type instanceExitSpec struct {
	NPCID       int
	Name        string
	TargetMap   int
	TargetName  string
	RequiredMap int
	Prompt      string
	KeepQuests  bool
}

var instanceExitSpecs = []instanceExitSpec{
	{
		NPCID: 1742, Name: "Thợ Săn Muỗi",
		TargetMap: 67, TargetName: "Vĩnh Dạ Cảng",
		Prompt: "Bạn đang ở trong Phụ Bản Quỷ Hút Máu. Bạn có muốn quay về Vĩnh Dạ Cảng không?", KeepQuests: true,
	},
	{
		NPCID: 1743, Name: "Cổng Lạc Viên",
		TargetMap: 67, TargetName: "Vĩnh Dạ Cảng",
		Prompt: "Quân Đoàn Muỗi đã bị đánh bại. Đừng quên Bảo Rương Lạc Viên gần Thợ Săn Muỗi trước khi rời đi.",
	},
	{
		NPCID: 1745, Name: "Sứ Giả Tiếp Đón",
		TargetMap: 67, TargetName: "Vĩnh Dạ Cảng",
		Prompt: "Lạc Viên đã yên bình trở lại. Bạn có muốn rời khỏi đây không?",
	},
	{
		NPCID: dungeonrun.DigitalForestElderNPCID, Name: "Huyền Nội Lão Nhân",
		TargetMap: dungeonrun.DigitalExitMap, TargetName: "Thiên Không Thành", RequiredMap: dungeonrun.DigitalForestMap,
		Prompt: "Chào mừng đến Thế Giới Số. Hãy chia nhau đi tìm Tiểu Q. Rời khỏi đây thì không thể vào lại nếu không có Thời Không Đăng mới.", KeepQuests: true,
	},
	{
		NPCID: dungeonrun.DigitalTruthElderNPCID, Name: "Huyền Nội Lão Nhân",
		TargetMap: dungeonrun.DigitalExitMap, TargetName: "Thiên Không Thành", RequiredMap: dungeonrun.DigitalTruthMap,
		Prompt: "Nơi này là Cánh cổng chân lý, có 4 con quái thú, nhưng chỉ có 1 con nói thật. Hãy dựa vào trí thông minh của mình để tìm ra con đường đúng mà rời khỏi đây nhé.",
	},
	{
		NPCID: dungeonrun.DigitalIslandElderNPCID, Name: "Huyền Nội Lão Nhân",
		TargetMap: dungeonrun.DigitalExitMap, TargetName: "Thiên Không Thành", RequiredMap: dungeonrun.DigitalIslandMap,
		Prompt: "Thế Giới Số là nơi Ác Ma Thú thống trị, ngươi nhất định phải đánh bại hắn. Hạ Tiểu Ma Thú trên đảo sẽ làm hắn yếu đi.", KeepQuests: true,
	},
	{
		NPCID: dungeonrun.DigitalGuideNPCID, Name: "Sứ Giả Tiếp Đón",
		TargetMap: dungeonrun.DigitalExitMap, TargetName: "Thiên Không Thành", RequiredMap: dungeonrun.DigitalIslandMap,
		Prompt: "Ác Ma Thú đã bị đánh bại. Đừng quên Bảo Rương Số trước khi rời đi.",
	},
	{
		NPCID: 2486, Name: "Bậc Thầy Cơ Quan",
		TargetMap: 42, TargetName: "bên ngoài Di Tích",
		Prompt: "Di tích này đầy cạm bẫy cơ quan. Bạn có muốn rời khỏi đây không?",
	},
	{
		NPCID: 2512, Name: "Sứ Giả Tiếp Đón",
		TargetMap: 42, TargetName: "bên ngoài Di Tích",
		Prompt: "Các thủ lĩnh đã bị đánh bại. Bạn có muốn rời khỏi Di Tích không?",
	},
	{
		NPCID: 1617, Name: "Mê Huyễn Thủ Hộ Viên",
		TargetMap: 33, TargetName: "Lạp Tuyết Địa",
		Prompt: "Vong hồn đang canh giữ lối vào tầng 4 của Mê Huyễn Động.", KeepQuests: true,
	},
	{
		NPCID: 1618, Name: "Mê Huyễn Thủ Hộ Viên",
		TargetMap: 33, TargetName: "Lạp Tuyết Địa",
		Prompt: "Hãy đánh bại hai Cự Ma Chiến Tướng, Cự Ma Mê Huyễn sẽ xuất hiện ở cuối đường.", KeepQuests: true,
	},
	{
		NPCID: 1626, Name: "Sứ Giả Đón Tiếp",
		TargetMap: 33, TargetName: "Lạp Tuyết Địa",
		Prompt: "Mê Huyễn Động đã yên bình trở lại. Bạn có muốn rời khỏi đây không?",
	},
	{
		NPCID: 1056, Name: "Vân Lộc Sơn Dân",
		TargetMap: 28, TargetName: "Vân Lộc Sơn",
		Prompt: "Yêu quái khắp nơi, ngươi cần gì ở ta?", KeepQuests: true,
	},
	{
		NPCID: 1072, Name: "Sơn Thần Vân Lộc Sơn",
		TargetMap: 28, TargetName: "Vân Lộc Sơn",
		Prompt: "Sói Yêu Quái có hai hình bóng, chỉ một là thật. Ngươi cần gì ở ta?", KeepQuests: true,
	},
	{
		NPCID: 1560, Name: "Linh Hồn Công Chúa Kamera",
		TargetMap: 23, TargetName: "Phục Ma Cốc",
		Prompt: "Liệt Diễm Thâm Uyên rất nguy hiểm. Bạn cần gì ở ta?", KeepQuests: true,
	},
	{
		NPCID: 1584, Name: "Sứ Giả Đón Tiếp",
		TargetMap: 23, TargetName: "Phục Ma Cốc",
		Prompt: "Ma Đế Abate đã bị đánh bại. Bạn có muốn rời khỏi Thâm Uyên không?",
	},
	{
		NPCID: 190, Name: "Thủ Hoang Nhân Tầng 1",
		TargetMap: dungeonrun.DesertTreasureExitMap, TargetName: "phó bản",
		Prompt: "Bạn đang ở Tầng 1 Kho Báu Đại Mạc.", KeepQuests: true,
	},
	{
		NPCID: 194, Name: "Quỷ Kính",
		TargetMap: dungeonrun.DesertTreasureExitMap, TargetName: "phó bản",
		Prompt: "Bạn đang ở Tầng 5 Kho Báu Đại Mạc.", KeepQuests: true,
	},
	{
		NPCID: 966, Name: "Phù Thủy Phương Bắc",
		TargetMap: 35, TargetName: "phó bản",
		Prompt: "Bạn đang ở Tầng 1 Lục Tiên Cảnh.", KeepQuests: true,
	},
	{
		NPCID: 983, Name: "Phù Thủy Phương Nam",
		TargetMap: 35, TargetName: "phó bản",
		Prompt: "Bạn đang ở Tầng 5 Lục Tiên Cảnh.", KeepQuests: true,
	},
	{
		NPCID: dungeonrun.KhongGianExitNPCID, Name: "Vết Nứt Không Gian (Rời Khỏi)",
		TargetMap: dungeonrun.KhongGianExitMapID, TargetName: "Điêu Linh Thôn", RequiredMap: dungeonrun.KhongGianFloor1MapID,
		Prompt: "Bước qua vết nứt này sẽ rời khỏi Không Gian Đa Chiều. Muốn vào lại phải có Sách khác.",
	},
	{
		NPCID: dungeonrun.WarSpaceGateNPCID, Name: "Cổng Dịch Chuyển",
		TargetMap: dungeonrun.WarSpaceExitMapID, TargetName: "Quyến Cố Thành", RequiredMap: dungeonrun.WarSpaceMapID,
		Prompt: "Bước qua cổng này sẽ rời khỏi Không Gian Ma Chiến. Muốn vào lại phải đợi hết Thiếu Dưỡng Khí.",
	},
}

func findInstanceDoorByNPC(npcID int) *instanceDoorSpec {
	for i := range instanceDoorSpecs {
		if instanceDoorSpecs[i].NPCID == npcID {
			return &instanceDoorSpecs[i]
		}
	}
	return nil
}

func findInstanceDoorByKey(key string) *instanceDoorSpec {
	for i := range instanceDoorSpecs {
		if instanceDoorSpecs[i].Key == key {
			return &instanceDoorSpecs[i]
		}
	}
	return nil
}

func findInstanceExitByNPC(npcID int) *instanceExitSpec {
	for i := range instanceExitSpecs {
		if instanceExitSpecs[i].NPCID == npcID {
			return &instanceExitSpecs[i]
		}
	}
	return nil
}

func (h *Handler) tryHandleInstanceDoorClick(ctx *rtmp.RPCContext, npcID int) bool {
	if door := findInstanceDoorByNPC(npcID); door != nil {
		npcName := door.Name
		if h.gameData != nil {
			if npc := h.gameData.GetNPC(npcID); npc != nil && npc.Name != "" {
				npcName = npc.Name
			}
		}
		options := []map[string]interface{}{
			{"label": fmt.Sprintf("Vào phụ bản %s", door.Name), "func": "inst_door_enter_" + door.Key},
			{"label": "Rời đi", "func": fmt.Sprintf("inst_door_close_%d", npcID)},
		}
		if err := ctx.Connection.SendCallbackSync("onList", npcID, npcName, activitytime.Text(activitytime.MatDao, door.Prompt), options); err != nil {
			h.logger.Error("Failed to send instance door onList", zap.Int("npc_id", npcID), zap.Error(err))
		}
		return true
	}
	if exitSpec := findInstanceExitByNPC(npcID); exitSpec != nil {
		npcName := exitSpec.Name
		if h.gameData != nil {
			if npc := h.gameData.GetNPC(npcID); npc != nil && npc.Name != "" {
				npcName = npc.Name
			}
		}
		options := []map[string]interface{}{
			{"label": exitLabelForSpec(exitSpec), "func": fmt.Sprintf("inst_exit_%d", npcID)},
			{"label": "Ở lại", "func": fmt.Sprintf("inst_door_close_%d", npcID)},
		}
		if exitSpec.KeepQuests {
			options = append([]map[string]interface{}{{"label": "Nhiệm vụ", "func": npcInteractionFuncID(npcID)}}, options...)
		}
		if err := ctx.Connection.SendCallbackSync("onList", npcID, npcName, exitSpec.Prompt, options); err != nil {
			h.logger.Error("Failed to send instance exit onList", zap.Int("npc_id", npcID), zap.Error(err))
		}
		return true
	}
	return false
}

func (h *Handler) handleInstanceDoorScript(ctx *rtmp.RPCContext, characterID int64, funcID string) (bool, error) {
	if strings.HasPrefix(funcID, "inst_door_close_") {
		return true, nil
	}
	if strings.HasPrefix(funcID, "inst_exit_") {
		npcID := parseTrailingNPCID(funcID, "inst_exit_", 0)
		exitSpec := findInstanceExitByNPC(npcID)
		if exitSpec == nil {
			return true, nil
		}
		if exitSpec.RequiredMap > 0 && h.currentMap(ctx, characterID) != exitSpec.RequiredMap {
			return true, nil
		}
		return true, h.teleportToMap(ctx, characterID, exitSpec.TargetMap)
	}
	if !strings.HasPrefix(funcID, "inst_door_enter_") {
		return false, nil
	}
	key := strings.TrimPrefix(funcID, "inst_door_enter_")
	door := findInstanceDoorByKey(key)
	if door == nil {
		return true, nil
	}
	if door.RequiredMap > 0 && h.currentMap(ctx, characterID) != door.RequiredMap {
		return true, nil
	}
	spec := classicInstanceSpec{
		Key:        door.Key,
		Name:       door.Name,
		MinLevel:   door.MinLevel,
		TicketID:   door.TicketID,
		TicketName: door.TicketName,
		TargetMap:  door.TargetMap,
	}
	return true, h.enterClassicInstance(ctx, characterID, door.NPCID, &spec)
}

func exitLabelForSpec(spec *instanceExitSpec) string {
	if spec != nil && spec.TargetName == "phó bản" {
		return "Rời phó bản"
	}
	if spec == nil {
		return "Rời đi"
	}
	return fmt.Sprintf("Quay về %s", spec.TargetName)
}

func (h *Handler) enterClassicInstance(ctx *rtmp.RPCContext, characterID int64, npcID int, spec *classicInstanceSpec) error {
	if spec != nil && spec.Key == apptower.DungeonKey && h.towerDesk != nil {
		h.towerDesk.Enter(ctx, characterID, npcID, false)
		return nil
	}
	if spec != nil && h.dungeonRuns != nil {
		if runSpec, ok := dungeonrun.SpecByKey(spec.Key); ok {
			return h.enterDungeonAt(ctx, characterID, npcID, runSpec, spec.Difficulty, false)
		}
	}
	if spec != nil && (spec.TargetMap == 515 || spec.TargetMap == 2005) {
		_ = ctx.Connection.SendCallback("onNpcMsg", npcID, "Tính năng này chưa mở.")
		return nil
	}
	char, err := h.charService.GetByID(ctx.Context, characterID)
	if err != nil || char == nil {
		return err
	}
	if char.Level < spec.MinLevel {
		_ = ctx.Connection.SendCallback("onNpcMsg", npcID, fmt.Sprintf("Cần đạt cấp %d trở lên để vào %s.", spec.MinLevel, spec.Name))
		return nil
	}
	if h.itemService != nil && spec.TicketID > 0 {
		paid, err := h.consumeBagItem(ctx, characterID, spec.TicketID)
		if err != nil {
			return err
		}
		if !paid {
			_ = ctx.Connection.SendCallback("onNpcMsg", npcID, fmt.Sprintf("Bạn cần có [%s] để vào %s (nhận tại Sứ Giả Mở Phụ Bản).", spec.TicketName, spec.Name))
			return nil
		}
	}
	return h.teleportToMap(ctx, characterID, spec.TargetMap)
}
