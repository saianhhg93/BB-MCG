// Serialized save and eviction orchestration for PlayerCache, deleting Redis blobs before removing active sessions.
package cache

import (
	"context"
	"fmt"

	"mcgame-server/internal/application/center"

	"go.uber.org/zap"
)

func (c *PlayerCache) savePlayerSerialized(ctx context.Context, data *PlayerData) error {
	data.saveMu.Lock()
	defer data.saveMu.Unlock()

	if !data.IsDirty() {
		return nil
	}
	if err := c.saveToRedis(ctx, data); err != nil {
		c.logger.Warn("Failed to update Redis cache", zap.Int64("character_id", data.CharacterID), zap.Error(err))
	}
	return c.persistPlayerDataLocked(ctx, data)
}

func (c *PlayerCache) saveAndEvictSerialized(ctx context.Context, charID int64) error {
	c.mu.Lock()
	data, ok := c.activeSessions[charID]
	if !ok {
		c.mu.Unlock()
		return nil
	}
	c.pendingEvict[charID] = true
	c.mu.Unlock()

	data.saveMu.Lock()
	defer data.saveMu.Unlock()

	for attempt := 0; attempt < 3; attempt++ {
		if data.IsDirty() {
			if err := c.persistPlayerDataLocked(ctx, data); err != nil {
				c.logger.Error("Failed to persist player data on eviction",
					zap.Int64("character_id", charID),
					zap.Error(err))
				return err
			}
		}

		c.mu.RLock()
		stillPending := c.activeSessions[charID] == data && c.pendingEvict[charID]
		c.mu.RUnlock()
		if !stillPending {
			return nil
		}
		if data.IsDirty() {
			continue
		}

		if err := c.deleteFromRedis(ctx, charID); err != nil {
			c.logger.Error("Failed to delete player data from Redis before eviction",
				zap.Int64("character_id", charID),
				zap.Error(err))
			return err
		}

		c.mu.Lock()
		if c.activeSessions[charID] != data || !c.pendingEvict[charID] {
			c.mu.Unlock()
			return nil
		}
		if data.IsDirty() {
			c.mu.Unlock()
			continue
		}
		delete(c.activeSessions, charID)
		delete(c.pendingEvict, charID)
		c.mu.Unlock()

		c.logger.Info("Player data saved and evicted from cache", zap.Int64("character_id", charID))
		return nil
	}

	return fmt.Errorf("failed to evict player %d: session remained dirty", charID)
}

func (c *PlayerCache) saveAllDirtySerialized(ctx context.Context) (*center.SaveStats, error) {
	c.mu.RLock()
	charIDs := make([]int64, 0, len(c.activeSessions))
	for id := range c.activeSessions {
		charIDs = append(charIDs, id)
	}
	totalCached := len(c.activeSessions)
	c.mu.RUnlock()

	stats := &center.SaveStats{TotalCached: totalCached}

	for _, charID := range charIDs {
		c.mu.RLock()
		data, ok := c.activeSessions[charID]
		c.mu.RUnlock()
		if !ok {
			continue
		}

		data.saveMu.Lock()
		var persistErr error
		if data.IsDirty() {
			stats.DirtyCount++
			if err := c.saveToRedis(ctx, data); err != nil {
				c.logger.Warn("Failed to update Redis cache during SaveAllDirty",
					zap.Int64("character_id", charID),
					zap.Error(err))
			}
			persistErr = c.persistPlayerDataLocked(ctx, data)
			if persistErr != nil {
				c.logger.Error("Failed to persist player data",
					zap.Int64("character_id", charID),
					zap.Error(persistErr))
			} else {
				stats.SavedCount++
			}
		}

		if persistErr == nil {
			c.mu.RLock()
			canEvict := c.activeSessions[charID] == data && c.pendingEvict[charID]
			c.mu.RUnlock()
			if canEvict && !data.IsDirty() {
				if err := c.deleteFromRedis(ctx, charID); err != nil {
					c.logger.Warn("Failed to delete evicted player data from Redis, keeping session pending",
						zap.Int64("character_id", charID),
						zap.Error(err))
				} else {
					c.mu.Lock()
					if c.activeSessions[charID] == data && c.pendingEvict[charID] && !data.IsDirty() {
						delete(c.activeSessions, charID)
						delete(c.pendingEvict, charID)
					}
					c.mu.Unlock()
				}
			}
		}
		data.saveMu.Unlock()
	}

	return stats, nil
}
