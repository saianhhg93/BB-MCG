// Admin HTTP server exposes read/write endpoints for the web dashboard.
package adminhttp

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"sync"
	"time"

	"go.uber.org/zap"

	appactivity "mcgame-server/internal/application/activity"
	appmedal "mcgame-server/internal/application/medal"
	apptitle "mcgame-server/internal/application/title"
	"mcgame-server/internal/domain/character"
	"mcgame-server/internal/domain/item"
	"mcgame-server/internal/domain/pet"
	"mcgame-server/internal/domain/social"
	"mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/infrastructure/cache"
	"mcgame-server/internal/infrastructure/config"
	"mcgame-server/internal/infrastructure/rtmp"
	rtmputils "mcgame-server/internal/presentation/rtmp/utils"
)

type SessionProvider interface {
	GetOnlineSessionSnapshots() []rtmp.OnlineSessionSnapshot
	GetConnectionByCharacterID(characterID string) *rtmp.Connection
	BroadcastToAll(method string, data interface{})
}

type HotStateProvider interface {
	GetHotState(charID int64) *cache.PlayerHotState
}

type CharacterProvider interface {
	FindByID(ctx context.Context, id int64) (*character.Character, error)
}

type CharacterUpdater interface {
	Update(ctx context.Context, char *character.Character) error
}

type PlayerTransporter interface {
	TransportPlayer(charID int64, mapID, x, y int) bool
}

type CharacterCacheUpdater interface {
	UpdateCachedCharacter(charID int64, fn func(*character.Character)) *character.Character
}

type ItemProvider interface {
	FindByCharacterID(ctx context.Context, charID int64) ([]*item.Item, error)
	FindByCharacterAndSlotType(ctx context.Context, charID int64, slotType item.SlotType) ([]*item.Item, error)
	Create(ctx context.Context, it *item.Item) error
	Update(ctx context.Context, it *item.Item) error
	UpdateStack(ctx context.Context, id int64, stackCount int) error
	Delete(ctx context.Context, id int64) error
}

type ItemFinder interface {
	FindByID(ctx context.Context, id int64) (*item.Item, error)
}

type ItemTemplateProvider interface {
	GetEquipmentTemplate(templateID int) *models.EquiptTemplateTemplate
	GetItemTemplate(templateID int) *models.ItemTemplateTemplate
}

type PetProvider interface {
	FindByID(ctx context.Context, id int64) (*pet.Pet, error)
	FindByCharacterID(ctx context.Context, characterID int64) ([]*pet.Pet, error)
	Save(ctx context.Context, p *pet.Pet) error
	Delete(ctx context.Context, id int64) error
}

type PlayerDataSaver interface {
	SavePlayer(ctx context.Context, charID int64) error
}

type StatFeatureStore interface {
	ListCharacterFeatureStates(ctx context.Context, charID int64) ([]*statfeature.CharacterFeatureState, error)
	UpsertCharacterFeatureState(ctx context.Context, state *statfeature.CharacterFeatureState) error
}

type RelationshipStore interface {
	ListByCharacterAll(ctx context.Context, characterID int64) ([]*social.Relationship, error)
	CreateTyped(ctx context.Context, rel *social.Relationship) error
	Create(ctx context.Context, rel *social.Relationship) error
	UpdateIntimacy(ctx context.Context, id int64, intimacy int) error
	UpdateNickname(ctx context.Context, id int64, nickname string) error
	UpdateGroup(ctx context.Context, id int64, groupID int) error
	ChangeType(ctx context.Context, id int64, newType int) error
	DeleteByIDAny(ctx context.Context, id int64) error
	GetCharacterIDByName(ctx context.Context, name string) (int64, string, error)
}

type GameDataReloader interface {
	ReloadAll(ctx context.Context) (int, int, error)
	Stats() map[string]int
}

type StatRefresher interface {
	ApplyCharacterElementState(ctx context.Context, char *character.Character)
	ApplyCharacterMakerSetState(ctx context.Context, char *character.Character)
	AggregateEquipmentStats(ctx context.Context, charID int64) character.EquipmentStatBonuses
}

type ConfigReloader interface {
	Reload(ctx context.Context) error
}

type PetGranter interface {
	ContractPetsWithAwardQuality(ctx context.Context, charID int64, templateIDs []int, quality float64) ([]*pet.Pet, error)
}

type TitleGranter interface {
	GrantTitle(ctx context.Context, characterID int64, titleID int) (apptitle.GrantResult, error)
}

type MedalManager interface {
	GetAdminSnapshot(ctx context.Context, charID int64) (*appmedal.AdminSnapshot, error)
	AdminAddMedal(ctx context.Context, charID int64, medalID, count int) (int, int, error)
	AdminRemoveMedal(ctx context.Context, charID int64, slot, medalID, count int) (*appmedal.AdminRemoveResult, error)
}

type WebSocketHandler interface {
	ServeWebSocket(w http.ResponseWriter, r *http.Request, appName string)
}

type Server struct {
	config                config.AdminHTTPConfig
	environment           string
	logger                *zap.Logger
	sessionProvider       SessionProvider
	hotStateProvider      HotStateProvider
	characterProvider     CharacterProvider
	characterUpdater      CharacterUpdater
	characterCacheUpdater CharacterCacheUpdater
	playerTransporter     PlayerTransporter
	itemProvider          ItemProvider
	itemFinder            ItemFinder
	templateProvider      ItemTemplateProvider
	petProvider           PetProvider
	playerDataSaver       PlayerDataSaver
	statFeatureStore      StatFeatureStore
	relationshipStore     RelationshipStore
	activityService       *appactivity.StartedActivityService
	gameDataReloader      GameDataReloader
	configReloader        ConfigReloader
	statRefresher         StatRefresher
	petGranter            PetGranter
	titleGranter          TitleGranter
	medalManager          MedalManager
	activePetReader       rtmputils.ActivePetReader
	voiceProvider         VoiceMessageProvider
	wsHandler             WebSocketHandler
	onGameDataReload      func()
	server                *http.Server
	adminServer           *http.Server
}

type playerSessionItem struct {
	CharacterID int64  `json:"characterId"`
	AccountID   string `json:"accountId"`
	Username    string `json:"username"`
	MapID       int    `json:"mapId"`
	ChannelID   int    `json:"channelId"`
	LastActive  string `json:"lastActiveAt"`
	ConnectedAt string `json:"connectedAt"`
	Position    struct {
		X int `json:"x"`
		Y int `json:"y"`
	} `json:"position"`
}

type playerSessionsResponse struct {
	OK          bool                `json:"ok"`
	Items       []playerSessionItem `json:"items"`
	Total       int                 `json:"total"`
	RefreshedAt string              `json:"refreshedAt"`
}

func NewServer(
	cfg config.AdminHTTPConfig,
	environment string,
	logger *zap.Logger,
	sessionProvider SessionProvider,
	hotStateProvider HotStateProvider,
	characterProvider CharacterProvider,
	characterUpdater CharacterUpdater,
	characterCacheUpdater CharacterCacheUpdater,
	playerTransporter PlayerTransporter,
	itemProvider ItemProvider,
	itemFinder ItemFinder,
	templateProvider ItemTemplateProvider,
	petProvider PetProvider,
	playerDataSaver PlayerDataSaver,
	statFeatureStore StatFeatureStore,
	relationshipStore RelationshipStore,
	activityService *appactivity.StartedActivityService,
) *Server {
	return &Server{
		config:                cfg,
		environment:           environment,
		logger:                logger,
		sessionProvider:       sessionProvider,
		hotStateProvider:      hotStateProvider,
		characterProvider:     characterProvider,
		characterUpdater:      characterUpdater,
		characterCacheUpdater: characterCacheUpdater,
		playerTransporter:     playerTransporter,
		itemProvider:          itemProvider,
		itemFinder:            itemFinder,
		templateProvider:      templateProvider,
		petProvider:           petProvider,
		playerDataSaver:       playerDataSaver,
		statFeatureStore:      statFeatureStore,
		relationshipStore:     relationshipStore,
		activityService:       activityService,
	}
}

func (s *Server) SetGameDataReloader(reloader GameDataReloader) {
	s.gameDataReloader = reloader
}

func (s *Server) SetConfigReloader(reloader ConfigReloader) {
	s.configReloader = reloader
}

func (s *Server) SetStatRefresher(refresher StatRefresher) {
	s.statRefresher = refresher
}

func (s *Server) SetPetGranter(granter PetGranter) {
	s.petGranter = granter
}

func (s *Server) SetTitleGranter(granter TitleGranter) {
	s.titleGranter = granter
}

func (s *Server) SetMedalManager(manager MedalManager) {
	s.medalManager = manager
}

func (s *Server) SetActivePetReader(reader rtmputils.ActivePetReader) {
	s.activePetReader = reader
}

func (s *Server) SetWebSocketHandler(handler WebSocketHandler) {
	s.wsHandler = handler
}

func (s *Server) SetOnGameDataReload(fn func()) {
	s.onGameDataReload = fn
}

const defaultHTTPReadHeaderTimeout = 10 * time.Second

func (s *Server) PublicHandler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/voice/", s.handleVoiceMessage)
	mux.HandleFunc("/tcn", s.handleWebSocketTCN)
	mux.HandleFunc("/scene", s.handleWebSocketScene)
	mux.HandleFunc("/health", s.handleHealth)
	return mux
}

func (s *Server) AdminHandler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/admin/players/sessions", s.requireAdminAuth(s.handlePlayerSessions))
	mux.HandleFunc("/api/admin/players/send-item", s.requireAdminAuth(s.handlePlayerSendItem))
	mux.HandleFunc("/api/admin/players/action", s.requireAdminAuth(s.handlePlayerAction))
	mux.HandleFunc("/api/admin/activities/broadcast", s.requireAdminAuth(s.handleActivityBroadcast))
	mux.HandleFunc("/api/admin/gamedata/reload", s.requireAdminAuth(s.handleGameDataReload))
	mux.HandleFunc("/health", s.handleHealth)
	return mux
}

func (s *Server) Start() error {
	s.server = &http.Server{
		Addr:              s.config.Address(),
		Handler:           s.PublicHandler(),
		ReadHeaderTimeout: defaultHTTPReadHeaderTimeout,
	}

	adminAddr := s.config.AdminAddress()
	s.adminServer = &http.Server{
		Addr:              adminAddr,
		Handler:           s.AdminHandler(),
		ReadHeaderTimeout: defaultHTTPReadHeaderTimeout,
	}

	if s.config.Secret == "" {
		s.logger.Warn("Admin HTTP secret is empty; all /api/admin/* requests will be rejected (fail-closed)")
	} else if s.config.Secret == "admin" {
		s.logger.Warn("Admin HTTP secret uses default value; configure ADMIN_DASHBOARD_SECRET before production")
	}

	errCh := make(chan error, 2)
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		s.logger.Info("Public HTTP/WebSocket server starting", zap.String("addr", s.config.Address()))
		if err := s.server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()
	go func() {
		defer wg.Done()
		s.logger.Info("Internal Admin HTTP server starting", zap.String("addr", adminAddr))
		if err := s.adminServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()

	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case err := <-errCh:
		return err
	case <-done:
		return nil
	}
}

func (s *Server) Stop() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if s.server != nil {
		_ = s.server.Shutdown(ctx)
	}
	if s.adminServer != nil {
		_ = s.adminServer.Shutdown(ctx)
	}
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("OK"))
}

func (s *Server) handleWebSocketTCN(w http.ResponseWriter, r *http.Request) {
	if s.wsHandler == nil {
		http.Error(w, "websocket bridge not configured", http.StatusServiceUnavailable)
		return
	}
	s.wsHandler.ServeWebSocket(w, r, "tcn")
}

func (s *Server) handleWebSocketScene(w http.ResponseWriter, r *http.Request) {
	if s.wsHandler == nil {
		http.Error(w, "websocket bridge not configured", http.StatusServiceUnavailable)
		return
	}
	s.wsHandler.ServeWebSocket(w, r, "scene")
}

func (s *Server) handlePlayerSessions(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	snapshots := s.sessionProvider.GetOnlineSessionSnapshots()
	items := make([]playerSessionItem, 0, len(snapshots))

	for _, snapshot := range snapshots {
		item := playerSessionItem{
			CharacterID: snapshot.CharacterIDNum,
			AccountID:   snapshot.AccountID,
			Username:    snapshot.Username,
			MapID:       snapshot.MapID,
			ChannelID:   snapshot.ChannelID,
			LastActive:  snapshot.LastActive.UTC().Format(time.RFC3339Nano),
			ConnectedAt: snapshot.ConnectedAt.UTC().Format(time.RFC3339Nano),
		}

		if s.hotStateProvider != nil {
			if hotState := s.hotStateProvider.GetHotState(snapshot.CharacterIDNum); hotState != nil {
				item.Position.X = int(hotState.PosX)
				item.Position.Y = int(hotState.PosY)
				if hotState.MapID > 0 {
					item.MapID = int(hotState.MapID)
				}
			}
		}

		items = append(items, item)
	}

	s.writeJSON(w, http.StatusOK, playerSessionsResponse{
		OK:          true,
		Items:       items,
		Total:       len(items),
		RefreshedAt: time.Now().UTC().Format(time.RFC3339Nano),
	})
}

func (s *Server) writeJSON(w http.ResponseWriter, status int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func (s *Server) storeReady(w http.ResponseWriter, ready bool, name string) bool {
	if ready {
		return true
	}
	s.writeJSON(w, http.StatusNotImplemented, adminErrorResponse{OK: false, Message: name + " not configured"})
	return false
}
