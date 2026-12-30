// BattleService runs background tasks for battle management.
// Periodically checks for turn timeouts, processes NPC turns, and cleans up stale battles.
// Uses ticker pattern with graceful shutdown via stopChan.
package battle

import (
	"context"
	"sync"
	"time"

	"mcgame-server/internal/domain/combat"
	"mcgame-server/pkg/guard"

	"go.uber.org/zap"
)

const (
	DefaultTurnTimeout     = 30 * time.Second
	DefaultPVPTurnTimeout  = 25 * time.Second
	DefaultCheckInterval   = 5 * time.Second
	DefaultStaleTimeout    = 10 * time.Minute
	DefaultCleanupInterval = 1 * time.Minute
)

type BattleRepositoryInterface interface {
	GetAllActive() []*combat.Battle
	GetByID(battleID string) (*combat.Battle, error)
	Remove(battleID string) error
}

type TurnTimeoutHandler interface {
	HandleTurnTimeout(ctx context.Context, battle *combat.Battle, participantID string) (*combat.RoundResult, error)
}

type BattleFinisher interface {
	EndBattle(ctx context.Context, battle *combat.Battle, winner combat.Side) *combat.BattleResult
}

type ConnectionSender interface {
	SendCallback(method string, args ...interface{}) error
}

type BattleStats struct {
	ActiveBattles   int
	TimeoutCount    int
	CleanedUpCount  int
	ProcessedRounds int
}

type Config struct {
	TurnTimeout     time.Duration
	CheckInterval   time.Duration
	StaleTimeout    time.Duration
	CleanupInterval time.Duration
}

func DefaultConfig() Config {
	return Config{
		TurnTimeout:     DefaultTurnTimeout,
		CheckInterval:   DefaultCheckInterval,
		StaleTimeout:    DefaultStaleTimeout,
		CleanupInterval: DefaultCleanupInterval,
	}
}

type ConnectionResolver func(characterID string) ConnectionSender

type deadlineEntry struct {
	deadline time.Time
	armedAt  time.Time
	conn     ConnectionSender
}

type Service struct {
	battleRepo     BattleRepositoryInterface
	timeoutHandler TurnTimeoutHandler
	battleFinisher BattleFinisher
	config         Config
	stopChan       chan struct{}
	stopOnce       sync.Once
	logger         *zap.Logger

	mu    sync.RWMutex
	stats BattleStats

	turnDeadlines map[string]deadlineEntry
	deadlineMu    sync.RWMutex

	connResolver  ConnectionResolver
	roundFailures map[string]int
	failureMu     sync.Mutex
}

func NewService(
	repo BattleRepositoryInterface,
	timeoutHandler TurnTimeoutHandler,
	config Config,
	logger *zap.Logger,
) *Service {
	return &Service{
		battleRepo:     repo,
		timeoutHandler: timeoutHandler,
		config:         config,
		stopChan:       make(chan struct{}),
		logger:         logger,
		turnDeadlines:  make(map[string]deadlineEntry),
		roundFailures:  make(map[string]int),
	}
}

func (s *Service) SetBattleFinisher(finisher BattleFinisher) {
	s.battleFinisher = finisher
}

func (s *Service) SetConnectionResolver(resolver ConnectionResolver) {
	s.connResolver = resolver
}

func (s *Service) Start(ctx context.Context) {
	checkTicker := time.NewTicker(s.config.CheckInterval)
	cleanupTicker := time.NewTicker(s.config.CleanupInterval)

	go func() {
		defer checkTicker.Stop()
		defer cleanupTicker.Stop()

		for {
			select {
			case <-checkTicker.C:
				guard.Do(s.logger, "battle turn timeouts", func() { s.checkTurnTimeouts(ctx) })
				guard.Do(s.logger, "stuck battle recovery", func() { s.recoverStuckBattles(ctx) })
			case <-cleanupTicker.C:
				guard.Do(s.logger, "stale battle cleanup", func() { s.cleanupStaleBattles(ctx) })
			case <-s.stopChan:
				s.logger.Info("BattleService stopping")
				return
			case <-ctx.Done():
				s.logger.Info("BattleService context cancelled")
				return
			}
		}
	}()

	s.logger.Info("BattleService started",
		zap.Duration("check_interval", s.config.CheckInterval),
		zap.Duration("turn_timeout", s.config.TurnTimeout),
		zap.Duration("stale_timeout", s.config.StaleTimeout))
}

func (s *Service) Stop() {
	s.stopOnce.Do(func() {
		close(s.stopChan)
	})
}

func (s *Service) incrementTimeoutCount() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.stats.TimeoutCount++
}

func (s *Service) GetStats() BattleStats {
	s.mu.RLock()
	defer s.mu.RUnlock()

	battles := s.battleRepo.GetAllActive()
	return BattleStats{
		ActiveBattles:   len(battles),
		TimeoutCount:    s.stats.TimeoutCount,
		CleanedUpCount:  s.stats.CleanedUpCount,
		ProcessedRounds: s.stats.ProcessedRounds,
	}
}

func (s *Service) OnRoundProcessed() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.stats.ProcessedRounds++
}
