// Boundary tests for auction synthetic item ID encoding and decoding.
package auction

import "testing"

func TestSyntheticItemIDBounds(t *testing.T) {
	if _, ok := EncodeSyntheticItemID(0); ok {
		t.Fatalf("expected auctionID 0 rejected")
	}
	if _, ok := EncodeSyntheticItemID(-5); ok {
		t.Fatalf("expected negative auctionID rejected")
	}
	if _, ok := EncodeSyntheticItemID(MaxAuctionIDForSynth + 1); ok {
		t.Fatalf("expected auctionID overflowing int32 rejected")
	}

	minID, ok := EncodeSyntheticItemID(1)
	if !ok || minID != SyntheticItemIDBase+1 {
		t.Fatalf("min encode = (%d, %v), want (%d, true)", minID, ok, SyntheticItemIDBase+1)
	}
	if decoded, ok := DecodeSyntheticItemID(minID); !ok || decoded != 1 {
		t.Fatalf("min decode = (%d, %v), want (1, true)", decoded, ok)
	}

	maxID, ok := EncodeSyntheticItemID(MaxAuctionIDForSynth)
	if !ok || maxID != SyntheticItemIDMax {
		t.Fatalf("max encode = (%d, %v), want (%d, true)", maxID, ok, SyntheticItemIDMax)
	}
	if decoded, ok := DecodeSyntheticItemID(maxID); !ok || decoded != MaxAuctionIDForSynth {
		t.Fatalf("max decode = (%d, %v), want (%d, true)", decoded, ok, MaxAuctionIDForSynth)
	}

	for _, out := range []int64{-1, 0, 372, SyntheticItemIDBase, SyntheticItemIDMax + 1} {
		if _, ok := DecodeSyntheticItemID(out); ok {
			t.Fatalf("expected itemID %d outside synthetic range", out)
		}
		if IsSyntheticItemID(out) {
			t.Fatalf("IsSyntheticItemID(%d) = true, want false", out)
		}
	}
}
