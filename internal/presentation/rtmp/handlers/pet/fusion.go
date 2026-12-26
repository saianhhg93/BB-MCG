// Open-sourced by BaoLT

// petJoin sends five pet ids as arguments; seniorPetJoin sends one array [main, sub1, ...], which Flash encodes as an
// AMF0 ECMA array and H5 as a strict array. A refused seniorPetJoin answers null: both panels print "Dung hợp thất bại"
// for flag=false, which would tell the player that the material pets were lost.

package pet

import (
	"errors"
	"fmt"

	apppet "mcgame-server/internal/application/pet"
	"mcgame-server/internal/infrastructure/rtmp"
	rtmputils "mcgame-server/internal/presentation/rtmp/utils"

	"go.uber.org/zap"
)

func (h *Handler) PetJoin(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	characterID, err := currentCharacterID(ctx)
	if err != nil {
		return nil, err
	}
	mainPetID, subPetIDs, err := parsePetJoinArgs(args)
	if err != nil {
		return nil, err
	}

	result, err := h.petService.FusePetsBatch(ctx.Context, characterID, mainPetID, subPetIDs, false)
	if err != nil {
		rtmputils.SendPetOperationFailure(ctx.Connection, err, "Không thể dung hợp pet!")
		return map[string]interface{}{
			"flag": false,
			"pid":  mainPetID,
			"msg":  err.Error(),
		}, nil
	}

	h.pushPetFusionCallbacks(ctx, result)

	return map[string]interface{}{
		"flag": result.Success,
		"pid":  result.MainPet.ID,
		"grow": result.MainPet.GrowRate,
	}, nil
}

func (h *Handler) SeniorPetJoin(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	characterID, err := currentCharacterID(ctx)
	if err != nil {
		return nil, err
	}
	mainPetID, subPetIDs, err := parsePetJoinArgs(args)
	if err != nil {
		h.logger.Warn("Senior pet fusion arguments rejected", zap.Int64("character_id", characterID), zap.Any("args", args), zap.Error(err))
		rtmputils.SendPetOperationFailure(ctx.Connection, err, "Danh sách pet dung hợp không hợp lệ!")
		return nil, nil
	}

	result, err := h.petService.FusePetsBatch(ctx.Context, characterID, mainPetID, subPetIDs, true)
	if err != nil {
		h.logger.Info("Senior pet fusion rejected", zap.Int64("character_id", characterID), zap.Int64("main_pet_id", mainPetID), zap.Error(err))
		h.pushFusionLedger(ctx, result)
		rtmputils.SendPetOperationFailure(ctx.Connection, err, "Không thể dung hợp pet!")
		return nil, nil
	}

	h.pushPetFusionCallbacks(ctx, result)

	return map[string]interface{}{
		"flag": result.Success,
		"pid":  result.MainPet.ID,
		"grow": result.MainPet.GrowRate,
	}, nil
}

func parsePetJoinArgs(args []interface{}) (int64, []int64, error) {
	if len(args) == 0 {
		return 0, nil, errors.New("missing pet fusion arguments")
	}
	if len(args) == 1 {
		ids, err := parsePetIDList(args[0])
		if err != nil || len(ids) < 2 {
			return 0, nil, errors.New("invalid pet fusion id list")
		}
		return ids[0], ids[1:], nil
	}
	mainPetID, err := parseInt64Arg(args[0])
	if err != nil {
		return 0, nil, err
	}
	if len(args) == 2 {
		if slice := parseInt64SliceArg(args[1]); len(slice) > 0 {
			return mainPetID, slice, nil
		}
	}
	subPetIDs := make([]int64, 0, len(args)-1)
	for i := 1; i < len(args); i++ {
		subID, subErr := parseInt64Arg(args[i])
		if subErr != nil {
			return 0, nil, subErr
		}
		subPetIDs = append(subPetIDs, subID)
	}
	return mainPetID, subPetIDs, nil
}

func petColorLabel(color int) string {
	switch color {
	case 0:
		return "Trắng"
	case 1:
		return "Xanh Lục"
	case 2:
		return "Xanh Lam"
	case 3:
		return "Tím"
	case 4:
		return "Cam"
	default:
		return fmt.Sprintf("Bậc %d", color)
	}
}

func (h *Handler) pushPetFusionCallbacks(ctx *rtmp.RPCContext, result *apppet.PetFusionResult) {
	if ctx == nil || ctx.Connection == nil || result == nil {
		return
	}
	for _, subID := range result.DeletedSubPetIDs {
		_ = ctx.Connection.SendCallback("onDelPet", float64(subID))
	}
	h.pushFusionLedger(ctx, result)
	petName := "Pet"
	if result.MainPet != nil && result.MainPet.Name != "" {
		petName = result.MainPet.Name
	}
	if result.Success && result.MainPet != nil {
		_ = ctx.Connection.SendCallback("onUpdatePet", float64(result.MainPet.ID), "growRate", fmt.Sprintf("%.2f", result.MainPet.GrowRate))
		if result.BindChanged {
			_ = ctx.Connection.SendCallback("onUpdatePet", float64(result.MainPet.ID), "binded", "1")
		}
		sendPetPropRefresh(ctx, result.MainPet)
		msg := fmt.Sprintf("Dung hợp thành công! [%s] đã thăng phẩm chất từ %s lên %s (hệ số %.2f).",
			petName, petColorLabel(result.OldColor), petColorLabel(result.NewColor), result.MainPet.GrowRate)
		_ = ctx.Connection.SendCallback("onBlueMsg", msg)
		_ = ctx.Connection.SendCallback("onSystemMidMsgOrNote", msg)
	} else {
		msg := fmt.Sprintf("Dung hợp thất bại! Đã mất %d pet phụ, giữ nguyên pet chính [%s].",
			len(result.DeletedSubPetIDs), petName)
		_ = ctx.Connection.SendCallback("onBlueMsg", msg)
		_ = ctx.Connection.SendCallback("onSystemMidMsgOrNote", msg)
	}
}

func (h *Handler) pushFusionLedger(ctx *rtmp.RPCContext, result *apppet.PetFusionResult) {
	if result == nil || result.Ledger == nil {
		return
	}
	rtmputils.SendLedger(ctx.Connection, result.Ledger, h.petService.ClientItemDTO)
}

func (h *Handler) PetBook(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if err := requireArgs(args, 2); err != nil {
		return map[string]interface{}{"f": apppet.PetSkillBookFailureInput}, nil
	}

	characterID, err := currentCharacterID(ctx)
	if err != nil {
		return nil, err
	}
	petID, err := parseInt64Arg(args[0])
	if err != nil {
		return map[string]interface{}{"f": apppet.PetSkillBookFailureInput}, nil
	}
	skillBookItemID, err := parseInt64Arg(args[1])
	if err != nil {
		return map[string]interface{}{"f": apppet.PetSkillBookFailureInput}, nil
	}

	result, err := h.petService.LearnSkillFromBook(ctx.Context, characterID, petID, skillBookItemID)
	if err != nil {
		var bookErr *apppet.PetSkillBookError
		if errors.As(err, &bookErr) {
			if bookErr.Message != "" && ctx.Connection != nil {
				_ = ctx.Connection.SendCallback("onSystemMidMsgOrNote", bookErr.Message)
			}
			response := map[string]interface{}{
				"f": bookErr.Failure,
			}
			if bookErr.Failure == apppet.PetSkillBookFailureLearn {
				response["rf"] = false
			}
			if bookErr.Remaining >= 0 {
				response["n"] = bookErr.Remaining
			}
			return response, nil
		}
		return rtmp.ErrorToResponse(err), nil
	}

	if len(result.UpdatedSlots) > 0 {
		for _, upd := range result.UpdatedSlots {
			wireSkillID := rtmputils.PetSkillWireID(ctx.Connection, result.Pet, upd.SkillID)
			_ = ctx.Connection.SendCallback("onUpdatePet", float64(result.Pet.ID), upd.Key, float64(wireSkillID))
		}
	} else {
		wireSkillID := rtmputils.PetSkillWireID(ctx.Connection, result.Pet, result.SkillID)
		_ = ctx.Connection.SendCallback("onUpdatePet", float64(result.Pet.ID), result.SlotKey, float64(wireSkillID))
	}
	sendPetPropRefresh(ctx, result.Pet)
	if result.RemainingStack <= 0 && result.BookSlotSID > 0 {
		_ = ctx.Connection.SendCallback("onDelCharactorSlot", float64(skillBookItemID), float64(result.BookSlotSID))
	}

	h.logger.Info("Pet learned skill from book",
		zap.Int64("character_id", characterID),
		zap.Int64("pet_id", petID),
		zap.Int64("skill_book_item_id", skillBookItemID),
		zap.Int("skill_id", result.SkillID),
		zap.String("slot", result.SlotKey))

	return map[string]interface{}{
		"f":  1,
		"rf": true,
		"n":  result.RemainingStack,
	}, nil
}
