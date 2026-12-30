// The actions of the three games: what each one costs and why it may be refused.
package magicparty

import (
	"context"

	appitem "mcgame-server/internal/application/item"
	domain "mcgame-server/internal/domain/magicparty"
)

const (
	noteStep    = "Thỏ Con không thể nhảy vào ô này."
	noteNoRock  = "Ô này không có Nham Thạch."
	noteNoBomb  = "Đã hết Thuốc Nổ, hãy mua thêm."
	noteNoStone = "Viên đá này không có trên Bàn Cân."
	noteNoDig   = "Đã hết Xẻng, hãy mua thêm."
	noteFull    = "Bàn Cân chỉ đặt được 10 viên đá."
	notePlain   = "Trọng lượng Bàn Cân đang hiện rõ, không cần Nhìn Trộm."
	noteNoMove  = "Không thể di chuyển, đã hết số lần di chuyển."
	noteNoSwap  = "Hãy chọn một ô có màu khác với ô Đổi ô."
)

func refuseUnless(ok bool, why string) error {
	if ok {
		return nil
	}
	return appitem.Refusal(why)
}

func (s *Service) OpenFarm(ctx context.Context, charID int64) (*Table[domain.FarmGame], error) {
	return open(ctx, s, charID, domain.Farm, domain.NewFarm)
}

func (s *Service) Jump(ctx context.Context, charID int64, row, col int) (*Table[domain.FarmGame], error) {
	return play(ctx, s, charID, domain.Farm, domain.NewFarm, 0, func(g *domain.FarmGame) error { return refuseUnless(g.Jump(row, col), noteStep) })
}

func (s *Service) Blast(ctx context.Context, charID int64, row, col int) (*Table[domain.FarmGame], error) {
	return play(ctx, s, charID, domain.Farm, domain.NewFarm, 0, func(g *domain.FarmGame) error {
		if !g.IsRock(row, col) {
			return appitem.Refusal(noteNoRock)
		}
		return refuseUnless(g.Blast(row, col), noteNoBomb)
	})
}

func (s *Service) BuyDynamite(ctx context.Context, charID int64) (*Table[domain.FarmGame], error) {
	return play(ctx, s, charID, domain.Farm, domain.NewFarm, domain.DynamitePrice, func(g *domain.FarmGame) error { g.More(); return nil })
}

func (s *Service) EndFarm(ctx context.Context, charID int64) (*Table[domain.FarmGame], error) {
	return finish(ctx, s, charID, domain.Farm, domain.NewFarm)
}

func (s *Service) OpenScale(ctx context.Context, charID int64) (*Table[domain.ScaleGame], error) {
	return open(ctx, s, charID, domain.Scale, domain.NewScale)
}

func (s *Service) PutStone(ctx context.Context, charID int64, kind int) (*Table[domain.ScaleGame], error) {
	return play(ctx, s, charID, domain.Scale, domain.NewScale, 0, func(g *domain.ScaleGame) error { return refuseUnless(g.Put(kind, s.Roll), noteFull) })
}

func (s *Service) DigStone(ctx context.Context, charID int64, kind, place int) (*Table[domain.ScaleGame], error) {
	return play(ctx, s, charID, domain.Scale, domain.NewScale, 0, func(g *domain.ScaleGame) error {
		if !g.Holds(kind, place) {
			return appitem.Refusal(noteNoStone)
		}
		return refuseUnless(g.Dig(kind, place), noteNoDig)
	})
}

func (s *Service) BuyShovel(ctx context.Context, charID int64) (*Table[domain.ScaleGame], error) {
	return play(ctx, s, charID, domain.Scale, domain.NewScale, domain.ShovelPrice, func(g *domain.ScaleGame) error { g.More(); return nil })
}

func (s *Service) Peek(ctx context.Context, charID int64) (*Table[domain.ScaleGame], error) {
	return play(ctx, s, charID, domain.Scale, domain.NewScale, domain.PeekPrice, func(g *domain.ScaleGame) error { return refuseUnless(g.Peek(), notePlain) })
}

func (s *Service) EndScale(ctx context.Context, charID int64) (*Table[domain.ScaleGame], error) {
	return finish(ctx, s, charID, domain.Scale, domain.NewScale)
}

func (s *Service) OpenCube(ctx context.Context, charID int64) (*Table[domain.CubeGame], error) {
	return open(ctx, s, charID, domain.Cube, domain.NewCube)
}

func (s *Service) MoveCube(ctx context.Context, charID int64, kind, index, direction int) (*Table[domain.CubeGame], error) {
	return play(ctx, s, charID, domain.Cube, domain.NewCube, 0, func(g *domain.CubeGame) error { return refuseUnless(g.Move(kind, index, direction), noteNoMove) })
}

func (s *Service) BuyMove(ctx context.Context, charID int64) (*Table[domain.CubeGame], error) {
	return play(ctx, s, charID, domain.Cube, domain.NewCube, domain.MovePrice, func(g *domain.CubeGame) error { g.More(); return nil })
}

func (s *Service) Recolour(ctx context.Context, charID int64) (*Table[domain.CubeGame], error) {
	return play(ctx, s, charID, domain.Cube, domain.NewCube, domain.ColourPrice, func(g *domain.CubeGame) error { g.Recolour(s.Roll); return nil })
}

func (s *Service) SwapCube(ctx context.Context, charID int64, row, col int) (*Table[domain.CubeGame], error) {
	return play(ctx, s, charID, domain.Cube, domain.NewCube, domain.ReplacePrice, func(g *domain.CubeGame) error { return refuseUnless(g.Swap(row, col), noteNoSwap) })
}

func (s *Service) EndCube(ctx context.Context, charID int64) (*Table[domain.CubeGame], error) {
	return finish(ctx, s, charID, domain.Cube, domain.NewCube)
}
