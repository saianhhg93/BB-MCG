// Shared synthetic item ID encoding for active auction listings exposed through gdc and row DTOs.
package auction

const (
	SyntheticItemIDBase  int64 = 1_000_000_000
	SyntheticItemIDMax   int64 = 2_147_483_647
	MaxAuctionIDForSynth int64 = SyntheticItemIDMax - SyntheticItemIDBase
)

func EncodeSyntheticItemID(auctionID int64) (int64, bool) {
	if auctionID <= 0 || auctionID > MaxAuctionIDForSynth {
		return 0, false
	}
	return SyntheticItemIDBase + auctionID, true
}

func DecodeSyntheticItemID(itemID int64) (int64, bool) {
	if itemID <= SyntheticItemIDBase || itemID > SyntheticItemIDMax {
		return 0, false
	}
	return itemID - SyntheticItemIDBase, true
}

func IsSyntheticItemID(itemID int64) bool {
	_, ok := DecodeSyntheticItemID(itemID)
	return ok
}
