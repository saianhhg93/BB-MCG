// EXP and silver every fighter gets for one dungeon win, and the words told when a run ends early.
package instance

import (
	"context"
	"errors"
	"fmt"

	"mcgame-server/internal/application/dungeonrun"
	domainchar "mcgame-server/internal/domain/character"
	"mcgame-server/internal/infrastructure/rtmp"
	rtmputils "mcgame-server/internal/presentation/rtmp/utils"
)

func endReason(run *dungeonrun.Run) string {
	if run.Progress.Abandoned {
		return "Trưởng nhóm mở phiên đã rời đi, phiên phó bản kết thúc và bạn được đưa ra ngoài."
	}
	if run.FixedLeader() {
		return "Đã hết thời gian phiên phó bản, bạn được đưa ra ngoài."
	}
	return "Đã hết thời gian phiên phó bản, bạn được đưa về Đông Huyền Thành."
}

func (s *DungeonRewardService) giveWinShare(ctx context.Context, conn *rtmp.Connection, char *domainchar.Character, share dungeonrun.WinShare) error {
	unlock := s.itemSvc.LockCharacter(char.ID)
	fresh, err := s.charSvc.GetByID(ctx, char.ID)
	if err != nil || fresh == nil {
		unlock()
		return errors.Join(errors.New("character not loaded"), err)
	}
	fresh = fresh.Clone()
	exp, money := share.Amounts(fresh.Level)
	fresh.MoneyBind += money
	leveledUp := fresh.GainExperience(exp)
	err = s.charSvc.Update(ctx, fresh)
	unlock()
	if err != nil {
		return err
	}
	*char = *fresh
	if conn != nil {
		_ = conn.SendCallback("onAddMoney", float64(char.ID), "moneyBind", float64(money), fresh.MoneyBind)
		rtmputils.SendExpAndLevelUpWithRefresh(ctx, conn, s.itemSvc, fresh, exp, leveledUp)
		_ = conn.SendCallback("onSystemMidMsg", fmt.Sprintf("Thắng trận: %d EXP, %d bạc khoá.", exp, money))
	}
	return nil
}
