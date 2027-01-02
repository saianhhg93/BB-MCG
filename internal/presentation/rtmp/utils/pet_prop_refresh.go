// Active pet property refresh helper delegating to SendPetPropRefresh in this package.
package utils

import (
	"context"

	"mcgame-server/internal/infrastructure/rtmp"
)

func RefreshActivePetProp(ctx context.Context, conn *rtmp.Connection, pets ActivePetReader, charID int64) {
	if conn == nil || pets == nil || charID <= 0 {
		return
	}
	p, err := pets.GetActivePet(ctx, charID)
	if err != nil || p == nil {
		return
	}
	SendPetPropRefresh(conn, p)
}
