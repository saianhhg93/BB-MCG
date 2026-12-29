// M47 balance table of Không Gian Ma Chiến. Sourced: 60 minutes, level 80 and 175 gold at Quyến Cố Thành, level 50 and no fee through the
// gate Ma Chiến leaves behind (VPT 4106), the gate staying one hour (4399). Server choices, tune them here only: how long the thin air
// lasts, the part drop rate (out of 50000), where the free gate opens and where the way out stands.
package dungeonrun

import "time"

const (
	WarSpaceStay        = 60 * time.Minute
	WarSpacePaidLevel   = 80
	WarSpacePaidGold    = 175
	WarSpaceFreeLevel   = 50
	WarSpaceGateOpenFor = time.Hour

	WarSpaceThinAirFor = 90 * time.Minute
	WarSpacePartRate   = 20000
	WarSpaceExitX      = 840
	WarSpaceExitY      = 520
)

type WarSpacePlace struct{ MapID, X, Y int }

var WarSpaceGatePlaces = []WarSpacePlace{
	{MapID: 15, X: 1126, Y: 760}, {MapID: 26, X: 1300, Y: 1500}, {MapID: 33, X: 1300, Y: 900}, {MapID: 40, X: 1500, Y: 1200},
	{MapID: 34, X: 1150, Y: 1000}, {MapID: 41, X: 1100, Y: 680}, {MapID: 5, X: 885, Y: 753}, {MapID: 23, X: 1440, Y: 970},
}
