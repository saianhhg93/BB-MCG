// Unit tests for voice room tokens (voiceJoin/voiceLeave) and async 32-hex audio message uploads (voiceMsgUpload/GetMessage).
package voice

import (
	"context"
	"encoding/base64"
	"strings"
	"testing"
	"time"

	domaingroup "mcgame-server/internal/domain/group"

	"go.uber.org/zap"
)

type memVoiceStore struct {
	clips map[string][]byte
	mimes map[string]string
	cnt   int64
}

func (s *memVoiceStore) SaveVoiceMessage(_ context.Context, id string, _ int64, mime string, _ int, _ int, data []byte, _ time.Time) error {
	s.clips[id] = data
	s.mimes[id] = mime
	s.cnt++
	return nil
}
func (s *memVoiceStore) GetVoiceMessage(_ context.Context, id string) ([]byte, string, bool, error) {
	b, ok := s.clips[id]
	if !ok {
		return nil, "", false, nil
	}
	return b, s.mimes[id], true, nil
}
func (s *memVoiceStore) CountRecentVoiceMessages(context.Context, int64) (int64, *time.Time, error) {
	return s.cnt, nil, nil
}

type stubGroupLookup struct {
	grp *domaingroup.Group
}

func (g *stubGroupLookup) GetGroupByMember(_ context.Context, cid int64) (*domaingroup.Group, error) {
	if g.grp == nil {
		return nil, nil
	}
	for _, m := range g.grp.Members {
		if m.CharID == cid {
			return g.grp, nil
		}
	}
	return nil, nil
}

func TestVoiceJoinLeaveAndUpload(t *testing.T) {
	ctx := context.Background()
	store := &memVoiceStore{clips: make(map[string][]byte), mimes: make(map[string]string)}
	grpLookup := &stubGroupLookup{grp: &domaingroup.Group{
		ID:      77,
		Members: []domaingroup.Member{{CharID: 101}, {CharID: 102}},
	}}
	svc := NewService(store, grpLookup, zap.NewNop())

	noTeam, _, _ := svc.Join(ctx, 999)
	if noTeam["err"] != 1 {
		t.Fatalf("expected err=1 for no team, got %+v", noTeam)
	}
	disabled, _, _ := svc.Join(ctx, 101)
	if disabled["err"] != 2 {
		t.Fatalf("expected err=2 when livekit unconfigured, got %+v", disabled)
	}

	svc.SetLiveKitConfig("wss://lk.example.com", "devkey", "devsecret")
	okJoin, recipients, members := svc.Join(ctx, 101)
	if okJoin["url"] != "wss://lk.example.com" || okJoin["token"] == "" || len(recipients) != 2 || len(members) != 1 {
		t.Fatalf("unexpected join result: %+v rec=%v mem=%v", okJoin, recipients, members)
	}
	_, leftMembers := svc.Leave(ctx, 101)
	if len(leftMembers) != 0 {
		t.Fatalf("expected empty voice room after leave, got %v", leftMembers)
	}

	b64 := base64.StdEncoding.EncodeToString([]byte("opus-audio-bytes"))
	badMime := svc.UploadMessage(ctx, 101, b64, "audio/wav", 2500)
	if badMime["err"] != 2 {
		t.Fatalf("expected err=2 on bad mime, got %+v", badMime)
	}
	tooBig := base64.StdEncoding.EncodeToString([]byte(strings.Repeat("a", voiceMaxBytes+10)))
	bigResp := svc.UploadMessage(ctx, 101, tooBig, "audio/webm", 2500)
	if bigResp["err"] != 5 {
		t.Fatalf("expected err=5 on oversized audio, got %+v", bigResp)
	}

	upOK := svc.UploadMessage(ctx, 101, b64, "audio/webm;codecs=opus", 3400)
	idStr, _ := upOK["id"].(string)
	if !IsValidVoiceID(idStr) || upOK["sec"] != 3 {
		t.Fatalf("unexpected upload response: %+v", upOK)
	}
	rateResp := svc.UploadMessage(ctx, 101, b64, "audio/webm", 2000)
	if rateResp["err"] != 3 {
		t.Fatalf("expected err=3 rate limit on immediate retry, got %+v", rateResp)
	}
	data, mime, found, err := svc.GetMessage(ctx, idStr)
	if err != nil || !found || mime != "audio/webm;codecs=opus" || len(data) == 0 {
		t.Fatalf("GetMessage failed: found=%v mime=%q err=%v", found, mime, err)
	}
}
