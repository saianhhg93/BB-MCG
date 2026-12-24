// FIX_45: lottoBlueMsg must always carry an object with the keys both clients read.
package lotto

import "testing"

func TestFix45BlueMsgPayloadsAreObjects(t *testing.T) {
	payloads := BlueMsgPayloads([]LottoEntry{
		{Ti: "29", Ii: "1578", N: 2, Q: "0"},
		{Ti: "19", Ii: "1676", N: 0, Q: "16"},
		{Ti: "12", Ii: "591", N: 1, Q: "16.3"},
		{Ti: "-1", Ii: "0", N: 1, Q: "0"},
		{Ti: "19", Ii: "5", N: 1, Q: "-1"},
	})
	if len(payloads) != 4 {
		t.Fatalf("payloads = %d, want 4", len(payloads))
	}
	for _, payload := range payloads {
		for _, key := range []string{"ti", "ii", "cl", "q", "n"} {
			if _, ok := payload[key]; !ok {
				t.Fatalf("payload %v misses %q", payload, key)
			}
		}
	}
	if payloads[0]["ti"] != 29 || payloads[0]["ii"] != 1578 || payloads[0]["n"] != 2 {
		t.Fatalf("item payload = %v", payloads[0])
	}
	if payloads[1]["cl"] != 4 || payloads[1]["n"] != 1 {
		t.Fatalf("equipment payload = %v", payloads[1])
	}
	if payloads[2]["q"] != 16.3 || payloads[3]["q"] != 0.0 {
		t.Fatalf("quality = %v, %v", payloads[2]["q"], payloads[3]["q"])
	}
	if BlueMsgPayloads(nil) == nil {
		t.Fatal("empty draw must return an empty list")
	}
}
