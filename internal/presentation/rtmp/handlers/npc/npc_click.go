// Combat NPC click handlers.
package npc

import (
	"fmt"
	"strconv"

	"mcgame-server/internal/domain/character"
	"mcgame-server/internal/domain/creature"
	"mcgame-server/internal/infrastructure/rtmp"
	rtmputils "mcgame-server/internal/presentation/rtmp/utils"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

func (h *Handler) NpcFuncClick(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if len(args) < 1 {
		return nil, pkgerrors.ErrInvalidArgs
	}

	var npcID int
	var passHash string
	foundID := false

	for _, arg := range args {
		if arg == nil {
			continue
		}
		if !foundID {
			switch v := arg.(type) {
			case float64:
				npcID = int(v)
				foundID = true
			case int:
				npcID = v
				foundID = true
			}
		} else if s, ok := arg.(string); ok {
			passHash = s
			break
		}
	}

	if npcID == 0 {
		return nil, pkgerrors.ErrInvalidArgs
	}
	if npcID == 1633 && h.zombieLair != nil && !h.zombieLair.IsOpen() {
		_ = ctx.Connection.SendCallback("onNpcMsg", npcID, "Sự kiện Sào Huyệt Cương Thi hiện chưa mở hoặc đã kết thúc.")
		return nil, nil
	}

	if charID, err := strconv.ParseInt(ctx.CharacterID, 10, 64); err == nil && npcID == skyParkGateNPC && h.skyPark != nil && h.skyPark.Click(ctx, charID, npcID) {
		return nil, nil
	}

	if h.gameData != nil {
		npc := h.gameData.GetNPC(npcID)
		if npc != nil {
			if npc.ShopID > 0 {
				shopID := int(npc.ShopID)
				h.logger.Info("NpcFuncClick opening shop", zap.Int("npc_id", npcID), zap.Int("shop_id", shopID))

				if err := sendDirectNPCShop(ctx, h.gameData, shopID); err != nil {
					h.logger.Warn("Failed to send direct npc shop callback", zap.Error(err))
				}
				return nil, nil
			}

			switch creature.NPCType(npc.Type) {
			case creature.NPCTypeBank:
				h.logger.Info("NpcFuncClick: opening Bank panel", zap.Int("npc_id", npcID))

				if passHash == "" {
					ctx.Connection.SendCallback("onNpcMsg", npcID, "Vui lòng nhập mật khẩu rương!")
					return nil, nil
				}

				if err := rtmputils.VerifySecondaryPassword(ctx.Context, h.accountRepo, ctx.AccountID, passHash); err != nil {
					h.logger.Warn("NpcFuncClick: incorrect bank password", zap.String("accountID", ctx.AccountID), zap.Error(err))
					ctx.Connection.SendCallback("onNpcMsg", npcID, "Mật khẩu rương không đúng!")
					return nil, nil
				}

				if err := rtmputils.CacheSecondaryPassword(ctx.Connection, passHash); err != nil {
					h.logger.Error("NpcFuncClick: failed to sync client password", zap.Error(err))
				}

				if err := ctx.Connection.SendCallback("initViewBankPanel"); err != nil {
					h.logger.Error("Failed to send initViewBankPanel", zap.Error(err))
				}
				return nil, nil
			case creature.NPCTypeAuction:
				h.logger.Info("NpcFuncClick: opening Auction panel", zap.Int("npc_id", npcID))
				data := map[string]interface{}{
					"flag":          true,
					"npcId":         npcID,
					"myAuctionList": h.buildMyAuctionList(ctx),
				}
				if err := h.sendCallback(ctx.Connection, "onInitViewAuctionP", data); err != nil {
					h.logger.Error("Failed to send onInitViewAuctionP", zap.Error(err))
				}
				return nil, nil
			case creature.NPCTypeCallboard:
				h.logger.Info("NpcFuncClick: CallBoard clicked", zap.Int("npc_id", npcID))
			}
		}
	}

	h.logger.Warn("NpcFuncClick called for NPC without shop or not found", zap.Int("npc_id", npcID))
	return nil, nil
}

func (h *Handler) ClickNpc(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if len(args) < 1 {
		return nil, pkgerrors.ErrInvalidArgs
	}

	var npcID int
	switch v := args[0].(type) {
	case float64:
		npcID = int(v)
	case int:
		npcID = v
	default:
		return nil, pkgerrors.ErrInvalidArgs
	}

	characterID, err := strconv.ParseInt(ctx.CharacterID, 10, 64)
	if err != nil {
		return nil, pkgerrors.ErrUnauthorized
	}

	if h.questStartGrants != nil && npcID > 0 {
		h.questStartGrants.BackfillQuestStartItemsForNPC(ctx, characterID, npcID)
	}

	if handled, err := h.tryHandleFarmNPCClick(ctx, characterID, npcID); handled || err != nil {
		return nil, err
	}
	if h.fishingContest != nil && h.fishingContest.Click(ctx, characterID, npcID) {
		return nil, nil
	}
	if h.demonHall != nil && h.demonHall.Click(ctx, characterID, npcID) {
		return nil, nil
	}
	if h.guildWar != nil && h.guildWar.Click(ctx, characterID, npcID) {
		return nil, nil
	}
	if h.treasureHunt != nil && h.treasureHunt.Click(ctx, characterID, npcID) {
		return nil, nil
	}
	if h.mirage != nil && h.mirage.Click(ctx, characterID, npcID) {
		return nil, nil
	}
	if h.achilles != nil && h.achilles.Click(ctx, characterID, npcID) {
		return nil, nil
	}
	if h.asura != nil && h.asura.Click(ctx, characterID, npcID) {
		return nil, nil
	}
	if h.warSpace != nil && h.warSpace.Click(ctx, characterID, npcID) {
		return nil, nil
	}
	if h.zombieLair != nil && h.zombieLair.Click(ctx, characterID, npcID) {
		return nil, nil
	}
	if h.skyPark != nil && h.skyPark.Click(ctx, characterID, npcID) {
		return nil, nil
	}
	npcID, spawn, valid := h.resolveDungeonSpawn(ctx, characterID, npcID)
	if !valid {
		return nil, nil
	}
	if handled, response, err := h.tryHandleDungeonClick(ctx, characterID, npcID, spawn); handled || err != nil {
		return response, err
	}
	if handled, response, err := h.tryHandleBossQuestOverrideClick(ctx, characterID, npcID); handled || err != nil {
		return response, err
	}
	if handled, response, err := h.tryHandleQuestBattleNPCClick(ctx, characterID, npcID); handled || err != nil {
		return response, err
	}
	if handled, response, err := h.tryHandleMapBossNPCClick(ctx, characterID, npcID); handled || err != nil {
		return response, err
	}
	if npcID == 199 {
		h.sendClassicInstanceMenu(ctx, npcID)
		return nil, nil
	}
	if h.tryHandleInstanceDoorClick(ctx, npcID) {
		return nil, nil
	}
	if npcID == 387 {
		h.handleWishTreeNPCClick(ctx, npcID)
		return nil, nil
	}
	if npcID == 2318 {
		if err := ctx.Connection.SendCallback("openShopById", "2"); err != nil {
			h.logger.Error("Failed to send openShopById for Shop Dũng Khí", zap.Error(err))
		}
		return nil, nil
	}
	if npcID == 1727 {
		options := []map[string]interface{}{
			{"label": "Shop Đổi Thưởng World Cup 1", "func": "event_shop_107"},
			{"label": "Shop Đổi Thưởng World Cup 2", "func": "event_shop_108"},
			{"label": "Thông tin sự kiện", "func": "event_info_1727"},
		}
		_ = ctx.Connection.SendCallbackSync("onList", npcID, "Túc Cầu Tiên Sinh", "Chào mừng đến với sự kiện Bóng Đá (World Cup)!", options)
		return nil, nil
	}
	if npcID == 2525 {
		interaction := h.buildNPCInteractionData(ctx.Context, characterID, npcID)
		if interaction.hasQuest {
			if err := ctx.Connection.SendCallbackSync("npcFuncInit", interaction.payload); err != nil {
				h.logger.Error("Failed to send npcFuncInit for Ác Linh", zap.Error(err))
			}
			return nil, nil
		}
		_ = ctx.Connection.SendCallback("onNpcMsg", npcID, "Sự kiện Tết Trùng Dương hiện chưa mở hoặc bạn đã hoàn thành hết nhiệm vụ hôm nay.")
		return nil, nil
	}
	if handled, err := h.tryHandleFishingNPCClick(ctx, characterID, npcID); handled || err != nil {
		return nil, err
	}
	if handled, err := h.tryHandleDesertTreasureChestClick(ctx, characterID, npcID); handled || err != nil {
		return nil, err
	}
	if handled, err := h.tryHandleProductNPCClick(ctx, characterID, npcID); handled || err != nil {
		return nil, err
	}
	if handled, err := h.tryHandleClassHerbNPCClick(ctx, characterID, npcID); handled || err != nil {
		return nil, err
	}
	if handled, err := h.tryHandleHerbNPCClick(ctx, characterID, npcID); handled || err != nil {
		return nil, err
	}
	if handled, err := h.tryHandleGuildBuildingNPCClick(ctx, characterID, npcID); handled || err != nil {
		return nil, err
	}
	if handled, err := h.tryHandleMarriageNPCClick(ctx, characterID, npcID); handled || err != nil {
		return nil, err
	}

	if npcID == 1287 {
		oldRoomID, _ := ctx.Connection.GetSceneInfo()
		channelID := ctx.Connection.GetChannelID()
		safeX, safeY := h.sceneService.GetSafePoint(3)

		if oldRoomID != 0 && oldRoomID != 3 {
			h.sceneManager.BroadcastToScene(channelID, oldRoomID, ctx.ConnID, "onCharLeaveScene", characterID)
			ctx.Connection.SetSceneInfo(3, characterID)
			h.sceneManager.MoveToScene(channelID, oldRoomID, 3, ctx.Connection)
		} else if oldRoomID == 0 {
			ctx.Connection.SetSceneInfo(3, characterID)
			h.sceneManager.AddToScene(channelID, 3, ctx.Connection)
		}

		if err := h.charService.UpdatePosition(ctx.Context, characterID, character.Position{MapID: 3, X: safeX, Y: safeY}); err != nil {
			return rtmp.ErrorToResponse(err), nil
		}
		if err := h.sendSceneResetCallbacks(ctx.Connection); err != nil {
			h.logger.Error("Failed to send scene reset callbacks", zap.Error(err))
		}
		if err := ctx.Connection.SendCallback("onSceneEnter", 3, safeX, safeY, -1); err != nil {
			h.logger.Error("Failed to send onSceneEnter callback", zap.Error(err))
		}

		if oldRoomID != 0 && oldRoomID != 3 {
			char, err := h.charService.GetByID(ctx.Context, characterID)
			if err == nil {
				char.MapID = 3
				char.PosX = safeX
				char.PosY = safeY
				playerData := h.sceneService.GetCharacterForClient(char)
				h.sceneManager.BroadcastToScene(channelID, 3, ctx.ConnID, "onScenePlayerEntered", playerData)
			}
		}
		return nil, nil
	}

	if npcID == 434 {
		npcName := "Tu Hành"
		if h.gameData != nil {
			if npc := h.gameData.GetNPC(npcID); npc != nil {
				npcName = npc.Name
			}
		}

		content := "Ngươi muốn gì?"
		options := []map[string]interface{}{
			{"label": "Nhiệm vụ và trị liệu", "func": npcInteractionFuncID(npcID)},
			{"label": "Tự động tu hành", "func": "auto_cultivation"},
		}

		if err := ctx.Connection.SendCallbackSync("onList", npcID, npcName, content, options); err != nil {
			h.logger.Error("Failed to send onList callback", zap.Error(err))
		}
		return nil, nil
	}

	if npcID == 949 {
		hasGuild, err := h.hasGuildMembership(ctx.Context, characterID)
		if err != nil {
			return nil, err
		}
		if !hasGuild {
			ctx.Connection.SendCallback("a", "Bạn chưa gia nhập bang hội.")
			return nil, nil
		}
		if err := h.teleportToPosition(ctx, characterID, 49, 1800, 1360); err != nil {
			return nil, err
		}
		return nil, nil
	}

	if npcID == 186 {
		npcName := "Phần Thưởng Hoạt Động"
		if h.gameData != nil {
			if npc := h.gameData.GetNPC(npcID); npc != nil {
				npcName = npc.Name
			}
		}

		content := "Mỗi ngày hoàn thành hoạt động sẽ nhận điểm năng nổ. Ngươi muốn xem gì?"
		options := []map[string]interface{}{
			{"label": "Xem tổng điểm năng nổ", "func": "view_activity_points"},
		}

		if err := ctx.Connection.SendCallbackSync("onList", npcID, npcName, content, options); err != nil {
			h.logger.Error("Failed to send onList callback", zap.Error(err))
		}
		return nil, nil
	}

	if npcID == 2351 {
		npcName := "Thám Hiểm Bí Cảnh"
		if h.gameData != nil {
			if npc := h.gameData.GetNPC(npcID); npc != nil {
				npcName = npc.Name
			}
		}

		content := "Ngươi muốn gì?"
		options := []map[string]interface{}{
			{"label": "Vào thám hiểm bí cảnh", "func": "enter_secret_realm"},
			{"label": "Hướng dẫn", "func": "secret_realm_guide"},
		}

		if err := ctx.Connection.SendCallbackSync("onList", npcID, npcName, content, options); err != nil {
			h.logger.Error("Failed to send onList callback", zap.Error(err))
		}
		return nil, nil
	}

	if h.tryHandleQuestQuizClick(ctx, characterID, npcID) {
		return nil, nil
	}

	if h.tryHandleClassMasterClick(ctx, characterID, npcID) {
		return nil, nil
	}

	if h.tryHandleNPC1637(ctx, characterID, npcID) {
		return nil, nil
	}

	if npcID >= 1681 && npcID <= 1686 {
		ctx.Connection.SendCallback("onSystemSay", "Bạn chưa nhận nhiệm vụ")
		return nil, nil
	}

	if npcID == 1666 {
		npcName := "Thuốc Tiềm Năng"
		if h.gameData != nil {
			if npc := h.gameData.GetNPC(npcID); npc != nil {
				npcName = npc.Name
			}
		}

		content := "Thuốc tiềm năng giúp nhân vật tăng thêm điểm thuộc tính."
		options := []map[string]interface{}{
			{"label": "Thuốc tiềm năng là gì ?", "func": "potential_drug_info"},
		}

		if err := ctx.Connection.SendCallbackSync("onList", npcID, npcName, content, options); err != nil {
			h.logger.Error("Failed to send onList callback", zap.Error(err))
		}
		return nil, nil
	}

	if npcID == 1860 {
		npcName := "Bàng Bối Tế Tự"
		if h.gameData != nil {
			if npc := h.gameData.GetNPC(npcID); npc != nil {
				npcName = npc.Name
			}
		}

		content := "Nơi này đã từng là 1 chiến trường khốc liệt, chỉ có những dũng sĩ tài năng mới trở thành truyền nhân chân chính"
		options := []map[string]interface{}{
			{"label": "Xem Huy Chương Dũng Sĩ", "func": "battlefield_view_rewards"},
			{"label": "Phần thưởng bổ sung", "func": "battlefield_extra_reward"},
			{"label": "Dũng sĩ chiến trường", "func": "battlefield_guide"},
		}

		if err := ctx.Connection.SendCallbackSync("onList", npcID, npcName, content, options); err != nil {
			h.logger.Error("Failed to send onList callback", zap.Error(err))
		}
		return nil, nil
	}

	if npcID == 1502 {
		npcName := "NPC 1502"
		if h.gameData != nil {
			if npc := h.gameData.GetNPC(npcID); npc != nil {
				npcName = npc.Name
			}
		}

		content := "Có muốn thay đổi hình dáng không? Hay thay đổi cánh trở thành độc nhất vô nhị? Ta có thể giúp ngươi thay đổi!"
		options := []map[string]interface{}{
			{"label": "Ta muốn nhuộm màu cho bản thân", "func": "dye_self"},
			{"label": "Ta muốn nhuộm cánh", "func": "dye_wings_orange"},
			{"label": "Cánh Chiến Thần Hoàng Kim", "func": "dye_wings_war_god"},
			{"label": "Đổi hình dạng cánh Khổng Tước", "func": "change_wing_peacock"},
			{"label": "Tìm hiểu cách nhuộm", "func": "dye_how_to"},
		}

		if err := ctx.Connection.SendCallbackSync("onList", npcID, npcName, content, options); err != nil {
			h.logger.Error("Failed to send onList callback", zap.Error(err))
		}
		return nil, nil
	}

	if npcID == 1700 {
		npcName := "Thành Chủ Đông Huyền"
		if h.gameData != nil {
			if npc := h.gameData.GetNPC(npcID); npc != nil {
				npcName = npc.Name
			}
		}

		content := "Ta có thể đưa ngươi đến Tinh Cung khiêu chiến với Thủ Hộ Tinh Cung(đề nghị lập nhóm khiêu chiến)."
		options := []map[string]interface{}{
			{"label": "Vào thập nhi tinh cung", "func": "enter_zodiac_palace"},
			{"label": "Tìm hiểu thập nhị tinh cung", "func": "zodiac_info"},
			{"label": "Hướng dẫn đổi danh hiệu tinh cung.", "func": "zodiac_title_guide"},
		}

		if err := ctx.Connection.SendCallbackSync("onList", npcID, npcName, content, options); err != nil {
			h.logger.Error("Failed to send onList callback", zap.Error(err))
		}
		return nil, nil
	}

	if npcID == 938 {
		npcName := "Thương Nhân Thao Thiết"
		if h.gameData != nil {
			if npc := h.gameData.GetNPC(npcID); npc != nil {
				npcName = npc.Name
			}
		}

		content := "Đại Lục Vô Ưu một lần nữa lại bị xâm lược, BOSS Xà Thần Hydra đang dẫn quân tiến vào kênh 3 của Đăng Vân Địa, các dũng sĩ hãy mau chóng đến đó phong ấn chúng!"
		options := []map[string]interface{}{
			{"label": "Phần thưởng bỗ sung", "func": "boss_extra_reward"},
			{"label": "Sự kiện BOSS Thế Giới", "func": "boss_world_info"},
		}

		if err := ctx.Connection.SendCallbackSync("onList", npcID, npcName, content, options); err != nil {
			h.logger.Error("Failed to send onList callback", zap.Error(err))
		}
		return nil, nil
	}

	if npcID == 937 {
		npcName := "NPC 937"
		if h.gameData != nil {
			if npc := h.gameData.GetNPC(npcID); npc != nil {
				npcName = npc.Name
			}
		}

		content := "Hai anh em ta có nhiệm vụ bảo vệ thành phố này. Ở đây đầy rẫy cơ quan nguy hiểm. Hãy cẩn thận! Nếu không ngươi sẽ bị lạc trong đó."
		options := []map[string]interface{}{
			{"label": "Xem nhiệm vụ", "func": "view_quest_937"},
			{"label": "Xem điểm thần tu", "func": "view_spirit_points"},
		}

		if err := ctx.Connection.SendCallbackSync("onList", npcID, npcName, content, options); err != nil {
			h.logger.Error("Failed to send onList callback", zap.Error(err))
		}
		return nil, nil
	}

	if npcID == 929 {
		npcName := "NPC 929"
		if h.gameData != nil {
			if npc := h.gameData.GetNPC(npcID); npc != nil {
				npcName = npc.Name
			}
		}

		content := "Chào mừng người lữ khách phương xa, nơi đây là Quyến Cố Thành xinh đẹp!"
		options := []map[string]interface{}{
			{"label": "Nhiệm vụ và thần tu", "func": "quest_spirit_929"},
			{"label": "Tự động thần tu", "func": "auto_spirit_929"},
		}

		if err := ctx.Connection.SendCallbackSync("onList", npcID, npcName, content, options); err != nil {
			h.logger.Error("Failed to send onList callback", zap.Error(err))
		}
		return nil, nil
	}

	if h.tryHandleTrialsTrainerClick(ctx, characterID, npcID) {
		return nil, nil
	}
	if h.tryHandleCorridorNPCClick(ctx, characterID, npcID) {
		return nil, nil
	}

	if npcID == 1227 {
		npcName := "NPC 1227"
		if h.gameData != nil {
			if npc := h.gameData.GetNPC(npcID); npc != nil {
				npcName = npc.Name
			}
		}

		content := "Cày đồng đang buổi ban trưa, mồ hồi thánh thót như mưa ruộng cày ... Việc đồng áng thật vất vả nhưng thành quả của nó thật to lớn, chính vì thế mà ta đã làm nghề này hơn 22 năm rồi, giờ ngươi muốn đến nông trường nào?"
		options := []map[string]interface{}{
			{"label": "Nông trường số 1", "func": fmt.Sprintf("farm_map_1_%d", npcID)},
			{"label": "Nông trường số 2", "func": fmt.Sprintf("farm_map_2_%d", npcID)},
			{"label": "Xem nhiệm vụ", "func": fmt.Sprintf("farm_quests_%d", npcID)},
		}

		if err := ctx.Connection.SendCallbackSync("onList", npcID, npcName, content, options); err != nil {
			h.logger.Error("Failed to send onList callback", zap.Error(err))
		}
		return nil, nil
	}

	if (npcID >= 1707 && npcID <= 1725) || npcID == 1228 {
		npcName := "NPC"
		if h.gameData != nil {
			if npc := h.gameData.GetNPC(npcID); npc != nil {
				npcName = npc.Name
			}
		}

		content := "Việc trồng trọt sẽ giúp ta thu hoạch được các nông sản phong phú! Nông sản có 2 loại là dài ngày và ngắn ngày, thời gian trưởng thành của loại ngắn ngày là 5 phút, loại dài ngày là 40 phút, 1 lần thu hoạch khá nhiều. Ngươi muốn trồng loại nào?"
		options := []map[string]interface{}{
			{"label": "Trồng cây ngắn ngày", "func": fmt.Sprintf("plant_short_term_%d", npcID)},
			{"label": "Trồng cây dài ngày", "func": fmt.Sprintf("plant_long_term_%d", npcID)},
			{"label": "Trồng nông sản đặc biệt", "func": fmt.Sprintf("plant_special_%d", npcID)},
			{"label": "Thao tác nông trường", "func": fmt.Sprintf("farm_operation_%d", npcID)},
			{"label": "Ta muốn xem cách trồng cây", "func": "view_planting_guide"},
		}

		if err := ctx.Connection.SendCallbackSync("onList", npcID, npcName, content, options); err != nil {
			h.logger.Error("Failed to send onList callback", zap.Error(err))
		}
		return nil, nil
	}

	if npcID == 1776 {
		npcName := "NPC 1776"
		if h.gameData != nil {
			if npc := h.gameData.GetNPC(npcID); npc != nil {
				npcName = npc.Name
			}
		}

		content := "Ma Vương lam le xâm chiếm Đại Lục Vô Ưu, các dũng sĩ cấp độ 120 trở lên hãy nhanh chóng chuẩn bị đánh đuổi bọn ma quái này."
		options := []map[string]interface{}{
			{"label": "Vào Chu Ma Điện", "func": fmt.Sprintf("chu_ma_dien_enter_%d", npcID)},
			{"label": "Chu Ma Điện", "func": fmt.Sprintf("chu_ma_dien_guide_%d", npcID)},
		}

		if err := ctx.Connection.SendCallbackSync("onList", npcID, npcName, content, options); err != nil {
			h.logger.Error("Failed to send onList callback", zap.Error(err))
		}
		return nil, nil
	}

	if npcID == 421 {
		npcName := "NPC 421"
		if h.gameData != nil {
			if npc := h.gameData.GetNPC(npcID); npc != nil {
				npcName = npc.Name
			}
		}

		content, choices := h.skyParkMenu()
		options := h.prependQuestOptionIfAvailable(ctx, characterID, npcID, choices)

		if err := ctx.Connection.SendCallbackSync("onList", npcID, npcName, content, options); err != nil {
			h.logger.Error("Failed to send onList callback", zap.Error(err))
		}
		return nil, nil
	}

	if npcID == 1893 {
		npcName := "NPC 1893"
		if h.gameData != nil {
			if npc := h.gameData.GetNPC(npcID); npc != nil {
				npcName = npc.Name
			}
		}

		content := "Từ lúc thành lập Quân Đoàn đến nay, bọn ác ma đã không ngừng hủy hoại đến thành tựu cống hiến của chúng ta. Sau khi chuyển sinh, phải gia nhậm Quân Đoàn đấy!"
		options := []map[string]interface{}{
			{"label": "Nhận danh hiệu Quân Hàm", "func": fmt.Sprintf("army_get_title_%d", npcID)},
		}

		if err := ctx.Connection.SendCallbackSync("onList", npcID, npcName, content, options); err != nil {
			h.logger.Error("Failed to send onList callback", zap.Error(err))
		}
		return nil, nil
	}

	if npcID == 1759 {
		npcName := "NPC 1759"
		if h.gameData != nil {
			if npc := h.gameData.GetNPC(npcID); npc != nil {
				npcName = npc.Name
			}
		}

		content := "Đề nghị nhóm ít nhất 2 người, trong nhóm mỗi người đều phải có [Thư Cầu Cứu Kỳ Quái], [Thư Cầu Cứu Kỳ Quái] có thể nhận tại Sứ Giả Mở Phụ Bản ở Tinh Linh Thành (309,169)."
		options := []map[string]interface{}{
			{"label": "Phụ Bản Quỷ Hút Máu (Dễ)", "func": fmt.Sprintf("quy_hut_mau_1_%d", npcID)},
			{"label": "Phụ Bản Quỷ Hút Máu (Thường)", "func": fmt.Sprintf("quy_hut_mau_2_%d", npcID)},
			{"label": "Phụ Bản Quỷ Hút Máu (Khó)", "func": fmt.Sprintf("quy_hut_mau_3_%d", npcID)},
			{"label": "Hướng dẫn phụ bản", "func": fmt.Sprintf("quy_hut_mau_guide_%d", npcID)},
		}

		if err := ctx.Connection.SendCallbackSync("onList", npcID, npcName, content, options); err != nil {
			h.logger.Error("Failed to send onList callback", zap.Error(err))
		}
		return nil, nil
	}

	if h.towerDesk != nil && h.towerDesk.ClickNPC(ctx, npcID) {
		return nil, nil
	}

	if npcID == wingEnvoyNPCID {
		h.sendWingEnvoyMenu(ctx)
		return nil, nil
	}

	if npcID == 280 {
		npcName := "Thương Buôn"
		if h.gameData != nil {
			if npc := h.gameData.GetNPC(npcID); npc != nil {
				npcName = npc.Name
			}
		}

		content := "Khách quan muốn mua gì?"
		options := []map[string]interface{}{
			{"label": "Mở cửa hàng", "func": "open_shop_45"},
			{"label": "Đổi trang bị pet", "func": "exchange_pet_equip"},
			{"label": "Nhiệm vụ liên quan", "func": "related_quests_280"},
		}

		if err := ctx.Connection.SendCallbackSync("onList", npcID, npcName, content, options); err != nil {
			h.logger.Error("Failed to send onList callback", zap.Error(err))
		}
		return nil, nil
	}

	if h.tryHandleTetEnvoyClick(ctx, characterID, npcID) {
		return nil, nil
	}

	interaction := h.buildNPCInteractionData(ctx.Context, characterID, npcID)

	if interaction.directShopID > 0 && !interaction.hasQuest {
		h.logger.Info("Directly opening shop for player",
			zap.Int64("character_id", characterID),
			zap.Int("npc_id", npcID),
			zap.Int("shop_id", interaction.directShopID))

		if err := sendDirectNPCShop(ctx, h.gameData, interaction.directShopID); err != nil {
			h.logger.Error("Failed to send direct npc shop callback", zap.Error(err))
		}
		return nil, nil
	}

	if err := ctx.Connection.SendCallbackSync("npcFuncInit", interaction.payload); err != nil {
		h.logger.Error("Failed to send npcFuncInit callback", zap.Error(err))
	}

	h.logger.Debug("NPC interaction initiated",
		zap.Int64("character_id", characterID),
		zap.Int("npc_id", npcID),
		zap.Int("state", interaction.npcState),
		zap.Bool("has_quest", interaction.hasQuest))

	return nil, nil
}
