// Teacher/student & tutor logic (acceptStudent, acceptTeacher, delTeacher, upTeacher, confirmTutor).
package social

import (
	"context"
	"fmt"

	domainsocial "mcgame-server/internal/domain/social"
	domainfeature "mcgame-server/internal/domain/statfeature"
	pkgerrors "mcgame-server/pkg/errors"
)

var (
	tsMaxStudents   = []int{0, 5, 10, 15, 20, 25, 30}
	tsUpgradeCostTP = map[int]int64{1: 200000, 2: 800000, 3: 20000000, 4: 200000000, 5: 1000000000}
)

type TeacherStudentOutcome struct {
	TeacherID   int64
	TeacherName string
	TeacherLv   int
	StudentID   int64
	StudentName string
	StudentLv   int
}

func (s *Service) loadSocialFeatureMap(ctx context.Context, charID int64, featureKey string) (map[string]interface{}, error) {
	out := make(map[string]interface{})
	if s.featureRepo == nil {
		return out, nil
	}
	states, err := s.featureRepo.ListCharacterFeatureStates(ctx, charID)
	if err != nil {
		return nil, err
	}
	for _, st := range states {
		if st != nil && st.FeatureKey == featureKey && st.State != nil {
			for k, v := range st.State {
				out[k] = v
			}
			break
		}
	}
	return out, nil
}

func (s *Service) saveSocialFeatureMap(ctx context.Context, charID int64, featureKey string, state map[string]interface{}) error {
	if s.featureRepo == nil {
		return pkgerrors.ErrSystemError
	}
	return s.featureRepo.UpsertCharacterFeatureState(ctx, &domainfeature.CharacterFeatureState{
		CharacterID: charID,
		FeatureKey:  featureKey,
		State:       state,
	})
}

func anyInt64(v interface{}) int64 {
	switch x := v.(type) {
	case int:
		return int64(x)
	case int32:
		return int64(x)
	case int64:
		return x
	case float64:
		return int64(x)
	default:
		return 0
	}
}

func defaultTSState(st map[string]interface{}) map[string]interface{} {
	if st == nil {
		st = make(map[string]interface{})
	}
	if _, ok := st["ti"]; !ok {
		st["ti"] = int64(-1)
	}
	if _, ok := st["tn"]; !ok {
		st["tn"] = ""
	}
	if anyInt64(st["tl"]) <= 0 {
		st["tl"] = 1
	}
	if _, ok := st["tp"]; !ok {
		st["tp"] = int64(0)
	}
	return st
}

func (s *Service) linkTeacherStudent(ctx context.Context, teacherID, studentID int64) (*TeacherStudentOutcome, error) {
	if teacherID <= 0 || studentID <= 0 || teacherID == studentID {
		return nil, pkgerrors.ErrInvalidInput
	}
	if s.charRepo == nil || s.repo == nil {
		return nil, pkgerrors.ErrSystemError
	}
	teacher, err := s.charRepo.FindByID(ctx, teacherID)
	if err != nil || teacher == nil {
		return nil, pkgerrors.ErrCharacterNotFound
	}
	student, err := s.charRepo.FindByID(ctx, studentID)
	if err != nil || student == nil {
		return nil, pkgerrors.ErrCharacterNotFound
	}

	tStateRaw, err := s.loadSocialFeatureMap(ctx, teacherID, domainfeature.FeatureTeacherStudent)
	if err != nil {
		return nil, err
	}
	tState := defaultTSState(tStateRaw)
	tl := int(anyInt64(tState["tl"]))
	if tl < 1 || tl >= len(tsMaxStudents) {
		tl = 1
	}
	existingStudents, _ := s.repo.FindByCharacterAndType(ctx, teacherID, domainsocial.RelationshipTypeTutor)
	if len(existingStudents) >= tsMaxStudents[tl] {
		return nil, pkgerrors.ErrInvalidInput
	}

	sStateRaw, err := s.loadSocialFeatureMap(ctx, studentID, domainfeature.FeatureTeacherStudent)
	if err != nil {
		return nil, err
	}
	sState := defaultTSState(sStateRaw)
	if anyInt64(sState["ti"]) > 0 {
		return nil, pkgerrors.ErrInvalidInput
	}

	if exists, _ := s.repo.Exists(ctx, teacherID, studentID, domainsocial.RelationshipTypeTutor); !exists {
		if err := s.repo.Create(ctx, &domainsocial.Relationship{
			CharacterID: teacherID,
			OtherID:     studentID,
			OtherName:   student.Name,
			Type:        domainsocial.RelationshipTypeTutor,
		}); err != nil {
			return nil, err
		}
	}
	sState["ti"] = teacherID
	sState["tn"] = teacher.Name
	sState["ll"] = fmt.Sprintf("%d|0", student.Level)
	if err := s.saveSocialFeatureMap(ctx, studentID, domainfeature.FeatureTeacherStudent, sState); err != nil {
		return nil, err
	}
	_ = s.saveSocialFeatureMap(ctx, teacherID, domainfeature.FeatureTeacherStudent, tState)

	return &TeacherStudentOutcome{
		TeacherID:   teacher.ID,
		TeacherName: teacher.Name,
		TeacherLv:   teacher.Level,
		StudentID:   student.ID,
		StudentName: student.Name,
		StudentLv:   student.Level,
	}, nil
}

func (s *Service) AcceptStudent(ctx context.Context, teacherID, studentID int64) (*TeacherStudentOutcome, error) {
	return s.linkTeacherStudent(ctx, teacherID, studentID)
}

func (s *Service) AcceptTeacher(ctx context.Context, studentID, teacherID int64) (*TeacherStudentOutcome, error) {
	return s.linkTeacherStudent(ctx, teacherID, studentID)
}

func (s *Service) DelTeacher(ctx context.Context, studentID int64) (*TeacherStudentOutcome, error) {
	if s.charRepo == nil || s.repo == nil {
		return nil, pkgerrors.ErrSystemError
	}
	student, err := s.charRepo.FindByID(ctx, studentID)
	if err != nil || student == nil {
		return nil, pkgerrors.ErrCharacterNotFound
	}
	sStateRaw, err := s.loadSocialFeatureMap(ctx, studentID, domainfeature.FeatureTeacherStudent)
	if err != nil {
		return nil, err
	}
	sState := defaultTSState(sStateRaw)
	teacherID := anyInt64(sState["ti"])
	teacherName, _ := sState["tn"].(string)
	if teacherID <= 0 {
		return nil, pkgerrors.ErrNotFound
	}
	_ = s.repo.Delete(ctx, teacherID, studentID, domainsocial.RelationshipTypeTutor)
	_ = s.repo.Delete(ctx, studentID, teacherID, domainsocial.RelationshipTypeTutor)
	sState["ti"] = int64(-1)
	sState["tn"] = ""
	if err := s.saveSocialFeatureMap(ctx, studentID, domainfeature.FeatureTeacherStudent, sState); err != nil {
		return nil, err
	}
	return &TeacherStudentOutcome{
		TeacherID:   teacherID,
		TeacherName: teacherName,
		StudentID:   student.ID,
		StudentName: student.Name,
	}, nil
}

func (s *Service) UpTeacher(ctx context.Context, teacherID int64) (int, int64, error) {
	stateRaw, err := s.loadSocialFeatureMap(ctx, teacherID, domainfeature.FeatureTeacherStudent)
	if err != nil {
		return 0, 0, err
	}
	state := defaultTSState(stateRaw)
	tl := int(anyInt64(state["tl"]))
	tp := anyInt64(state["tp"])
	cost, ok := tsUpgradeCostTP[tl]
	if !ok || tp < cost {
		return tl, tp, pkgerrors.ErrInsufficientFunds
	}
	tp -= cost
	tl++
	state["tl"] = tl
	state["tp"] = tp
	if err := s.saveSocialFeatureMap(ctx, teacherID, domainfeature.FeatureTeacherStudent, state); err != nil {
		return 0, 0, err
	}
	return tl, tp, nil
}

func (s *Service) ConfirmTutor(ctx context.Context, recruitID int64) (int64, string, error) {
	if s.groupSvc == nil || s.charRepo == nil {
		return 0, "", pkgerrors.ErrSystemError
	}
	grp, err := s.groupSvc.GetGroupByMember(ctx, recruitID)
	if err != nil || grp == nil || grp.LeaderID <= 0 || grp.LeaderID == recruitID {
		return 0, "", pkgerrors.ErrInvalidInput
	}
	recruit, err := s.charRepo.FindByID(ctx, recruitID)
	if err != nil || recruit == nil || recruit.Level > 20 {
		return 0, "", pkgerrors.ErrInvalidInput
	}
	leader, err := s.charRepo.FindByID(ctx, grp.LeaderID)
	if err != nil || leader == nil || leader.Level < 30 {
		return 0, "", pkgerrors.ErrInvalidInput
	}
	stateRaw, err := s.loadSocialFeatureMap(ctx, recruitID, domainfeature.FeatureTeacherStudent)
	if err != nil {
		return 0, "", err
	}
	state := defaultTSState(stateRaw)
	state["tutorId"] = leader.ID
	if err := s.saveSocialFeatureMap(ctx, recruitID, domainfeature.FeatureTeacherStudent, state); err != nil {
		return 0, "", err
	}
	return leader.ID, leader.Name, nil
}
