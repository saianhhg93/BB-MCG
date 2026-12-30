// FIX_87 Part C tests: NPC 2351 (Sứ Giả Bí Cảnh) enter_secret_realm routing for H5 and Flash.
package npc_test

import (
	"testing"
)

const (
	secretRealmNPCID   = 2351
	secretRealmGuide   = "Hãy bấm biểu tượng [Thám Hiểm Bí Cảnh] ở khu hoạt động để tham gia."
)

func TestSecretRealmEnvoy_H5AndFlash(t *testing.T) {
	t.Run("H5 enter_secret_realm sends only onSTHShowPanel", func(t *testing.T) {
		d, _ := newKhongGianTrip(t, 9, 1)
		d.conns[1].SetProtocol("ws")
		d.click(1, secretRealmNPCID)
		_, opts := d.menu(1)
		if len(opts) != 2 {
			t.Fatalf("expected 2 options for NPC 2351, got %v", opts)
		}
		d.script(1, "enter_secret_realm")
		if got := d.all(1, "onSTHShowPanel"); len(got) != 1 || len(got[0]) != 0 {
			t.Fatalf("H5 expected 1 empty onSTHShowPanel, got %+v", got)
		}
		if got := d.all(1, "onNpcMsg"); len(got) != 0 {
			t.Fatalf("H5 must not receive onNpcMsg for enter_secret_realm, got %+v", got)
		}
	})

	t.Run("Flash enter_secret_realm sends guide onNpcMsg", func(t *testing.T) {
		d, _ := newKhongGianTrip(t, 9, 1)
		d.conns[1].SetProtocol("rtmp")
		d.script(1, "enter_secret_realm")
		if got := d.all(1, "onSTHShowPanel"); len(got) != 0 {
			t.Fatalf("Flash must not receive onSTHShowPanel, got %+v", got)
		}
		msgs := d.all(1, "onNpcMsg")
		if len(msgs) != 1 || len(msgs[0]) != 2 || msgs[0][0] != secretRealmNPCID || msgs[0][1] != secretRealmGuide {
			t.Fatalf("Flash expected onNpcMsg(2351, guide), got %+v", msgs)
		}
	})

	for _, proto := range []string{"ws", "rtmp"} {
		t.Run("guide is shown and unlisted rewards stay silent on "+proto, func(t *testing.T) {
			d, _ := newKhongGianTrip(t, 9, 1)
			d.conns[1].SetProtocol(proto)
			for _, fn := range []string{"receive_ranking_reward", "receive_speed_ranking_reward", "secret_realm_guide"} {
				d.script(1, fn)
			}
			if got := d.all(1, "onNpcMsg"); len(got) != 0 {
				t.Fatalf("no placeholder may be sent, got %+v", got)
			}
			if got := d.all(1, "a"); len(got) != 1 {
				t.Fatalf("expected one guide text, got %+v", got)
			}
		})
	}
}
