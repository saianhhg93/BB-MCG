// Voice service managing team LiveKit tokens, active room rosters, and 32-hex async voice clips.
package voice

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"sort"
	"strconv"
	"sync"
	"time"

	domaingroup "mcgame-server/internal/domain/group"

	"go.uber.org/zap"
)

const (
	voiceMaxBytes      = 262144
	voiceMinDurMs      = 1000
	voiceMaxDurMs      = 30000
	voiceUploadGap     = 3 * time.Second
	voiceMaxPerHour    = 30
	voiceMessageExpiry = 24 * time.Hour
)

var allowedVoiceMimes = map[string]bool{
	"audio/webm;codecs=opus": true,
	"audio/webm":             true,
	"audio/ogg;codecs=opus":  true,
	"audio/mp4":              true,
	"audio/aac":              true,
}

type VoiceStore interface {
	SaveVoiceMessage(ctx context.Context, id string, charID int64, mime string, durSec int, sizeBytes int, data []byte, expiresAt time.Time) error
	GetVoiceMessage(ctx context.Context, id string) ([]byte, string, bool, error)
	CountRecentVoiceMessages(ctx context.Context, charID int64) (int64, *time.Time, error)
}

type GroupLookup interface {
	GetGroupByMember(ctx context.Context, charID int64) (*domaingroup.Group, error)
}

type Service struct {
	store      VoiceStore
	groups     GroupLookup
	livekitURL string
	apiKey     string
	apiSecret  string
	log        *zap.Logger
	mu         sync.Mutex
	rooms      map[int64]map[int64]bool
	charRoom   map[int64]int64
	lastUpload map[int64]time.Time
}

func NewService(store VoiceStore, groups GroupLookup, log *zap.Logger) *Service {
	if log == nil {
		log = zap.NewNop()
	}
	return &Service{
		store:      store,
		groups:     groups,
		livekitURL: os.Getenv("LIVEKIT_URL"),
		apiKey:     os.Getenv("LIVEKIT_API_KEY"),
		apiSecret:  os.Getenv("LIVEKIT_API_SECRET"),
		log:        log,
		rooms:      make(map[int64]map[int64]bool),
		charRoom:   make(map[int64]int64),
		lastUpload: make(map[int64]time.Time),
	}
}

func (s *Service) SetLiveKitConfig(url, apiKey, apiSecret string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.livekitURL = url
	s.apiKey = apiKey
	s.apiSecret = apiSecret
}

func IsValidVoiceID(id string) bool {
	if len(id) != 32 {
		return false
	}
	for i := 0; i < len(id); i++ {
		c := id[i]
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f')) {
			return false
		}
	}
	return true
}

func (s *Service) Join(ctx context.Context, charID int64) (map[string]interface{}, []int64, []int64) {
	if s.groups == nil {
		return map[string]interface{}{"err": 1}, nil, nil
	}
	grp, err := s.groups.GetGroupByMember(ctx, charID)
	if err != nil || grp == nil {
		return map[string]interface{}{"err": 1}, nil, nil
	}

	s.mu.Lock()
	url, key, secret := s.livekitURL, s.apiKey, s.apiSecret
	if url == "" || key == "" || secret == "" {
		s.mu.Unlock()
		return map[string]interface{}{"err": 2}, nil, nil
	}
	if prevRoom, exists := s.charRoom[charID]; exists && prevRoom != grp.ID {
		if set := s.rooms[prevRoom]; set != nil {
			delete(set, charID)
		}
	}
	if s.rooms[grp.ID] == nil {
		s.rooms[grp.ID] = make(map[int64]bool)
	}
	s.rooms[grp.ID][charID] = true
	s.charRoom[charID] = grp.ID
	voiceMembers := s.sortedRoomMembersLocked(grp.ID)
	s.mu.Unlock()

	token, signErr := signLiveKitJWT(key, secret, strconv.FormatInt(charID, 10), fmt.Sprintf("team-%d", grp.ID))
	if signErr != nil {
		return map[string]interface{}{"err": 3}, nil, nil
	}
	return map[string]interface{}{
		"url":   url,
		"token": token,
	}, groupMemberIDs(grp), voiceMembers
}

func (s *Service) Leave(ctx context.Context, charID int64) ([]int64, []int64) {
	var grp *domaingroup.Group
	if s.groups != nil {
		grp, _ = s.groups.GetGroupByMember(ctx, charID)
	}
	s.mu.Lock()
	roomID, ok := s.charRoom[charID]
	if ok {
		delete(s.charRoom, charID)
		if set := s.rooms[roomID]; set != nil {
			delete(set, charID)
		}
	} else if grp != nil {
		roomID = grp.ID
	}
	voiceMembers := s.sortedRoomMembersLocked(roomID)
	s.mu.Unlock()

	var recipients []int64
	if grp != nil {
		recipients = groupMemberIDs(grp)
	}
	return recipients, voiceMembers
}

func (s *Service) UploadMessage(ctx context.Context, charID int64, b64, mime string, durMs int) map[string]interface{} {
	if s.store == nil {
		return map[string]interface{}{"err": 6}
	}
	if !allowedVoiceMimes[mime] {
		return map[string]interface{}{"err": 2}
	}
	if durMs < voiceMinDurMs || durMs > voiceMaxDurMs {
		return map[string]interface{}{"err": 4}
	}
	raw, decErr := base64.StdEncoding.DecodeString(b64)
	if decErr != nil || len(raw) == 0 || len(raw) > voiceMaxBytes {
		return map[string]interface{}{"err": 5}
	}

	now := time.Now()
	s.mu.Lock()
	last := s.lastUpload[charID]
	if !last.IsZero() && now.Sub(last) < voiceUploadGap {
		s.mu.Unlock()
		return map[string]interface{}{"err": 3}
	}
	s.lastUpload[charID] = now
	s.mu.Unlock()

	recentCount, _, err := s.store.CountRecentVoiceMessages(ctx, charID)
	if err == nil && recentCount >= voiceMaxPerHour {
		return map[string]interface{}{"err": 3}
	}

	buf := make([]byte, 16)
	if _, randErr := rand.Read(buf); randErr != nil {
		return map[string]interface{}{"err": 7}
	}
	id := hex.EncodeToString(buf)
	sec := int(math.Round(float64(durMs) / 1000.0))
	if sec < 1 {
		sec = 1
	}
	if sec > 30 {
		sec = 30
	}

	if saveErr := s.store.SaveVoiceMessage(ctx, id, charID, mime, sec, len(raw), raw, now.Add(voiceMessageExpiry)); saveErr != nil {
		return map[string]interface{}{"err": 7}
	}
	return map[string]interface{}{
		"id":  id,
		"sec": sec,
	}
}

func (s *Service) GetMessage(ctx context.Context, id string) ([]byte, string, bool, error) {
	if s.store == nil || !IsValidVoiceID(id) {
		return nil, "", false, nil
	}
	return s.store.GetVoiceMessage(ctx, id)
}

func (s *Service) sortedRoomMembersLocked(roomID int64) []int64 {
	set := s.rooms[roomID]
	out := make([]int64, 0, len(set))
	for cid := range set {
		out = append(out, cid)
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}

func groupMemberIDs(grp *domaingroup.Group) []int64 {
	if grp == nil {
		return nil
	}
	out := make([]int64, 0, len(grp.Members))
	for _, m := range grp.Members {
		if m.CharID > 0 {
			out = append(out, m.CharID)
		}
	}
	return out
}

func signLiveKitJWT(apiKey, apiSecret, identity, roomName string) (string, error) {
	now := time.Now().Unix()
	headerJSON, _ := json.Marshal(map[string]interface{}{
		"alg": "HS256",
		"typ": "JWT",
	})
	claimsJSON, _ := json.Marshal(map[string]interface{}{
		"iss": apiKey,
		"sub": identity,
		"nbf": now,
		"iat": now,
		"exp": now + 14400,
		"video": map[string]interface{}{
			"roomJoin":     true,
			"room":         roomName,
			"canPublish":   true,
			"canSubscribe": true,
		},
	})
	signingInput := base64.RawURLEncoding.EncodeToString(headerJSON) + "." + base64.RawURLEncoding.EncodeToString(claimsJSON)
	mac := hmac.New(sha256.New, []byte(apiSecret))
	_, _ = mac.Write([]byte(signingInput))
	sig := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
	return signingInput + "." + sig, nil
}
