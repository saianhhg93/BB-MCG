// Wing look: the forms unlocked by level, the normal dye and the special dye. The look is saved as curRescode in the
// flag of the wing, which every appearance payload (map, battle, login) reads.
package wing

import (
	"context"
	"errors"

	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata/models"
)

const (
	wingDyeNormalTID   = 3677
	wingDyeRMBAwardTID = 3762
	wingDyeNormalCount = 5
	wingRMBDyeResCode  = int64(2070390033003)
	specialDyeForm     = 3
)

var ErrWingNoDye = errors.New("Cánh này chỉ có một màu, không thể nhuộm thường.")

func buildWingResStages(tpl *models.EquiptTemplateTemplate) []int64 {
	if tpl == nil {
		return []int64{0, 0, 0}
	}
	base := int64(tpl.ResCode)
	level5, level10 := domainitem.WingLevelForms(base)
	if configured := int64(tpl.ResCodeMale2); configured > 0 {
		level5 = configured
	}
	if configured := int64(tpl.ResCodeFemale2); configured > 0 {
		level10 = configured
	}
	return []int64{base, level5, level10}
}

func wingFormList(tpl *models.EquiptTemplateTemplate, flag map[string]interface{}) []int64 {
	forms := buildWingResStages(tpl)
	if wingPropInt64(flag, "dyeRescode") == wingRMBDyeResCode {
		forms = append(forms, wingRMBDyeResCode)
	}
	return forms
}

func wingFormOpen(formIndex, level int) bool {
	return formIndex >= 0 && (formIndex != 1 || level >= domainitem.WingFormLevel1) && (formIndex != 2 || level >= domainitem.WingFormLevel2)
}

func unlockedWingForm(wing *domainitem.Item, tpl *models.EquiptTemplateTemplate, flag map[string]interface{}, from, to int) int64 {
	if wing.ColorCode < wingFormMinColor || wingPropInt64(flag, "curRescode") == wingRMBDyeResCode {
		return 0
	}
	stages := buildWingResStages(tpl)
	for index := 2; index >= 1; index-- {
		if wingFormOpen(index, to) && !wingFormOpen(index, from) && stages[index] != stages[0] {
			return stages[index]
		}
	}
	return 0
}

func (s *Service) saveWingLook(ctx context.Context, wing *domainitem.Item, flag map[string]interface{}, look int64) (*Outcome, error) {
	flag["curRescode"] = look
	wing.Properties["flag"] = marshalWingFlag(flag)
	if err := s.itemRepo.Update(ctx, wing); err != nil {
		return nil, err
	}
	return &Outcome{Wing: wing, LookCode: look}, nil
}

func (s *Service) ChangeWingRes(ctx context.Context, charID int64, formIndex int) (*Outcome, error) {
	defer s.lockCharacter(charID)()
	refused := map[string]interface{}{"flag": false}
	wing, tpl, err := s.findEquippedWing(ctx, charID)
	if err != nil {
		return rejected(refused, "")
	}
	if wing.ColorCode < wingFormMinColor {
		return rejected(refused, "Chỉ có cánh cam mới có thể đổi hình dạng!")
	}
	flag := parseWingFlag(wing.Properties["flag"])
	if !wingFormOpen(formIndex, wingPropInt(flag, "level")) {
		return rejected(refused, "Cánh không đủ cấp đổi hình dạng")
	}
	forms := wingFormList(tpl, flag)
	if formIndex >= len(forms) || forms[formIndex] <= 0 {
		return rejected(refused, "")
	}
	outcome, err := s.saveWingLook(ctx, wing, flag, forms[formIndex])
	if err != nil {
		return nil, err
	}
	outcome.Response = map[string]interface{}{"flag": true, "newResCode": forms[formIndex]}
	return outcome, nil
}

func (s *Service) offerDye(ctx context.Context, charID int64, wing *domainitem.Item, tid, count int, picks []WingDyePick) ([]WingDyePick, *Outcome, error) {
	op := s.begin(charID)
	if err := op.takeTemplate(ctx, tid, count, 0); err != nil {
		outcome, undoErr := op.undo(ctx, nil, err)
		return nil, outcome, undoErr
	}
	s.mu.Lock()
	s.pendingDye[charID] = pendingWingDye{WingID: wing.ID, Picks: picks}
	s.mu.Unlock()
	return picks, op.finish(nil, nil), nil
}

func (s *Service) ChangeWingColor(ctx context.Context, charID int64, _ int) ([]WingDyePick, *Outcome, error) {
	defer s.lockCharacter(charID)()
	wing, tpl, err := s.findEquippedWing(ctx, charID)
	if err != nil {
		return nil, nil, err
	}
	red, gold, ok := domainitem.WingDyeLooks(int64(tpl.ResCode))
	if !ok {
		return nil, nil, ErrWingNoDye
	}
	return s.offerDye(ctx, charID, wing, wingDyeNormalTID, wingDyeNormalCount, []WingDyePick{{Color: "red", Res: red}, {Color: "gold", Res: gold}})
}

func (s *Service) ChangeRMBWingColor(ctx context.Context, charID int64) ([]WingDyePick, *Outcome, error) {
	defer s.lockCharacter(charID)()
	wing, _, err := s.findEquippedWing(ctx, charID)
	if err != nil {
		return nil, nil, err
	}
	return s.offerDye(ctx, charID, wing, wingDyeRMBAwardTID, 1, []WingDyePick{{Color: "rmb", Res: wingRMBDyeResCode}, {Color: "", Res: 0}})
}

func (s *Service) OnSureChangeWingColor(ctx context.Context, charID int64, color string) (*Outcome, error) {
	defer s.lockCharacter(charID)()
	s.mu.Lock()
	pending := s.pendingDye[charID]
	delete(s.pendingDye, charID)
	s.mu.Unlock()
	if len(pending.Picks) == 0 {
		return &Outcome{}, nil
	}
	chosen := pending.Picks[0]
	for _, pick := range pending.Picks {
		if pick.Color == color && pick.Res > 0 {
			chosen = pick
			break
		}
	}
	wing, _, err := s.findEquippedWing(ctx, charID)
	if err != nil || wing.ID != pending.WingID {
		return &Outcome{}, err
	}
	flag := parseWingFlag(wing.Properties["flag"])
	flag["dyeRescode"], flag["wingColor"] = chosen.Res, chosen.Color
	return s.saveWingLook(ctx, wing, flag, chosen.Res)
}
