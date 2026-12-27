// Open-sourced by BaoLT

// Scene manager for multiplayer room tracking with channel and dungeon-instance isolation.
// Each channel (line) is isolated; within a channel, rooms are keyed by (mapID, instanceRunID).
// Thread-safe with RWMutex for concurrent access; leave hooks always run after releasing mu.
package rtmp

import (
	"sync"

	"go.uber.org/zap"
)

type sceneRoomKey struct {
	mapID      int
	instanceID int64
}

type SceneManager struct {
	mu               sync.RWMutex
	channels         map[int]map[sceneRoomKey]map[uint32]*Connection
	connInstance     map[uint32]int64
	connLastInstance map[uint32]int64
	isRunMapFn       func(runID int64, mapID int) bool
	onLeaveRunFn     func(runID, charID int64, oldMapID, newMapID int)
	logger           *zap.Logger
}

func NewSceneManager() *SceneManager {
	return &SceneManager{
		channels:         make(map[int]map[sceneRoomKey]map[uint32]*Connection),
		connInstance:     make(map[uint32]int64),
		connLastInstance: make(map[uint32]int64),
		logger:           zap.NewNop(),
	}
}

func (sm *SceneManager) SetLogger(logger *zap.Logger) {
	sm.logger = logger
}

func (sm *SceneManager) SetInstanceHooks(
	isRunMap func(runID int64, mapID int) bool,
	onLeave func(runID, charID int64, oldMapID, newMapID int),
) {
	sm.mu.Lock()
	defer sm.mu.Unlock()
	sm.isRunMapFn = isRunMap
	sm.onLeaveRunFn = onLeave
}

func (sm *SceneManager) ForgetConnection(connID uint32) {
	sm.mu.Lock()
	defer sm.mu.Unlock()
	delete(sm.connInstance, connID)
	delete(sm.connLastInstance, connID)
}

func (sm *SceneManager) AddToScene(channelID, mapID int, conn *Connection) {
	var leaveRunID, leaveCharID int64
	var leaveFn func(runID, charID int64, oldMapID, newMapID int)

	sm.mu.Lock()
	instanceID := conn.GetInstanceRunID()
	if instanceID > 0 && mapID > 0 && sm.isRunMapFn != nil && !sm.isRunMapFn(instanceID, mapID) {
		leaveRunID = instanceID
		leaveCharID = conn.GetCharacterID()
		leaveFn = sm.onLeaveRunFn
		conn.SetInstanceRunID(0)
		instanceID = 0
	}

	key := sceneRoomKey{mapID: mapID, instanceID: instanceID}
	if sm.channels[channelID] == nil {
		sm.channels[channelID] = make(map[sceneRoomKey]map[uint32]*Connection)
	}
	if sm.channels[channelID][key] == nil {
		sm.channels[channelID][key] = make(map[uint32]*Connection)
	}
	sm.channels[channelID][key][conn.ID] = conn
	sm.connInstance[conn.ID] = instanceID
	sm.connLastInstance[conn.ID] = instanceID
	roomSize := len(sm.channels[channelID][key])
	sm.mu.Unlock()

	sm.logger.Info("Player joined room",
		zap.Int("channel_id", channelID),
		zap.Int("room_id", mapID),
		zap.Int64("instance_id", instanceID),
		zap.Uint32("conn_id", conn.ID),
		zap.Int("room_size", roomSize))

	if leaveFn != nil && leaveRunID > 0 && leaveCharID > 0 {
		leaveFn(leaveRunID, leaveCharID, 0, mapID)
	}
}

func (sm *SceneManager) RemoveFromScene(channelID, mapID int, connID uint32) {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	instanceID := sm.resolveConnInstanceLocked(connID)
	key := sceneRoomKey{mapID: mapID, instanceID: instanceID}
	wasSize := 0
	if channel, ok := sm.channels[channelID]; ok {
		if room, ok := channel[key]; ok {
			wasSize = len(room)
			delete(room, connID)
			if len(room) == 0 {
				delete(channel, key)
			}
			if len(channel) == 0 {
				delete(sm.channels, channelID)
			}
		}
	}
	sm.connLastInstance[connID] = instanceID
	delete(sm.connInstance, connID)

	nowSize := 0
	if channel, ok := sm.channels[channelID]; ok {
		if room, ok := channel[key]; ok {
			nowSize = len(room)
		}
	}

	sm.logger.Info("Player left room",
		zap.Int("channel_id", channelID),
		zap.Int("room_id", mapID),
		zap.Int64("instance_id", instanceID),
		zap.Uint32("conn_id", connID),
		zap.Int("room_was", wasSize),
		zap.Int("room_now", nowSize))
}

func (sm *SceneManager) MoveToScene(channelID, oldMapID, newMapID int, conn *Connection) {
	var leaveRunID, leaveCharID int64
	var leaveFn func(runID, charID int64, oldMapID, newMapID int)

	sm.mu.Lock()
	oldInstanceID := sm.resolveConnInstanceLocked(conn.ID)
	oldKey := sceneRoomKey{mapID: oldMapID, instanceID: oldInstanceID}
	oldRoomSize := 0
	if channel, ok := sm.channels[channelID]; ok {
		if room, ok := channel[oldKey]; ok {
			oldRoomSize = len(room)
			delete(room, conn.ID)
			if len(room) == 0 {
				delete(channel, oldKey)
			}
		}
	}

	newInstanceID := conn.GetInstanceRunID()
	if newInstanceID > 0 && newMapID > 0 && sm.isRunMapFn != nil && !sm.isRunMapFn(newInstanceID, newMapID) {
		leaveRunID = newInstanceID
		leaveCharID = conn.GetCharacterID()
		leaveFn = sm.onLeaveRunFn
		conn.SetInstanceRunID(0)
		newInstanceID = 0
	}

	newKey := sceneRoomKey{mapID: newMapID, instanceID: newInstanceID}
	if sm.channels[channelID] == nil {
		sm.channels[channelID] = make(map[sceneRoomKey]map[uint32]*Connection)
	}
	if sm.channels[channelID][newKey] == nil {
		sm.channels[channelID][newKey] = make(map[uint32]*Connection)
	}
	sm.channels[channelID][newKey][conn.ID] = conn
	sm.connInstance[conn.ID] = newInstanceID
	sm.connLastInstance[conn.ID] = newInstanceID

	newRoomSize := len(sm.channels[channelID][newKey])
	remainingInOld := 0
	if channel, ok := sm.channels[channelID]; ok {
		if room, ok := channel[oldKey]; ok {
			remainingInOld = len(room)
		}
	}
	sm.mu.Unlock()

	sm.logger.Info("Player moved between rooms",
		zap.Uint32("conn_id", conn.ID),
		zap.Int("channel_id", channelID),
		zap.Int("old_room_id", oldMapID),
		zap.Int("new_room_id", newMapID),
		zap.Int64("old_instance_id", oldInstanceID),
		zap.Int64("new_instance_id", newInstanceID),
		zap.Int("old_room_was", oldRoomSize),
		zap.Int("old_room_now", remainingInOld),
		zap.Int("new_room_size", newRoomSize))

	if leaveFn != nil && leaveRunID > 0 && leaveCharID > 0 {
		leaveFn(leaveRunID, leaveCharID, oldMapID, newMapID)
	}
}

func (sm *SceneManager) resolveConnInstanceLocked(connID uint32) int64 {
	if connID == 0 {
		return 0
	}
	if inst, ok := sm.connInstance[connID]; ok {
		return inst
	}
	if inst, ok := sm.connLastInstance[connID]; ok {
		return inst
	}
	return 0
}

func (sm *SceneManager) GetSceneConnections(channelID, mapID int, excludeConnID uint32) []*Connection {
	sm.mu.RLock()
	instanceID := sm.resolveConnInstanceLocked(excludeConnID)
	sm.mu.RUnlock()
	return sm.GetSceneConnectionsForInstance(channelID, mapID, instanceID, excludeConnID)
}

func (sm *SceneManager) GetSceneConnectionsForInstance(channelID, mapID int, instanceID int64, excludeConnID uint32) []*Connection {
	sm.mu.RLock()
	defer sm.mu.RUnlock()

	key := sceneRoomKey{mapID: mapID, instanceID: instanceID}
	var room map[uint32]*Connection
	if channel, ok := sm.channels[channelID]; ok {
		room = channel[key]
	}
	if room == nil {
		return nil
	}

	result := make([]*Connection, 0, len(room))
	for connID, conn := range room {
		if excludeConnID == 0 || connID != excludeConnID {
			result = append(result, conn)
		}
	}
	return result
}

func (sm *SceneManager) BroadcastToScene(channelID, mapID int, excludeConnID uint32, callback string, args ...any) {
	conns := sm.GetSceneConnections(channelID, mapID, excludeConnID)
	sm.sendToConnections(conns, callback, args...)
}

func (sm *SceneManager) BroadcastToSceneInstance(channelID, mapID int, instanceID int64, excludeConnID uint32, callback string, args ...any) {
	conns := sm.GetSceneConnectionsForInstance(channelID, mapID, instanceID, excludeConnID)
	sm.sendToConnections(conns, callback, args...)
}

func (sm *SceneManager) sendToConnections(conns []*Connection, callback string, args ...any) {
	for _, conn := range conns {
		if err := conn.SendCallback(callback, args...); err != nil {
			sm.logger.Error("Failed to send callback",
				zap.Uint32("conn_id", conn.ID),
				zap.String("callback", callback),
				zap.Error(err))
		}
	}
}

func (sm *SceneManager) GetScenePlayerCount(channelID, mapID int) int {
	return sm.GetScenePlayerCountForInstance(channelID, mapID, 0)
}

func (sm *SceneManager) GetScenePlayerCountForInstance(channelID, mapID int, instanceID int64) int {
	sm.mu.RLock()
	defer sm.mu.RUnlock()

	key := sceneRoomKey{mapID: mapID, instanceID: instanceID}
	if channel, ok := sm.channels[channelID]; ok {
		if room, ok := channel[key]; ok {
			return len(room)
		}
	}
	return 0
}

func (sm *SceneManager) GetConnectionRoom(channelID int, connID uint32) int {
	sm.mu.RLock()
	defer sm.mu.RUnlock()

	if channel, ok := sm.channels[channelID]; ok {
		for key, room := range channel {
			if _, exists := room[connID]; exists {
				return key.mapID
			}
		}
	}
	return 0
}

func (sm *SceneManager) IsConnectionInRoom(channelID, mapID int, connID uint32) bool {
	sm.mu.RLock()
	defer sm.mu.RUnlock()

	instanceID := sm.resolveConnInstanceLocked(connID)
	key := sceneRoomKey{mapID: mapID, instanceID: instanceID}
	if channel, ok := sm.channels[channelID]; ok {
		if room, ok := channel[key]; ok {
			_, exists := room[connID]
			return exists
		}
	}
	return false
}

func (sm *SceneManager) GetSceneCharacterIDs(channelID, mapID int, instanceID int64) map[int64]struct{} {
	sm.mu.RLock()
	defer sm.mu.RUnlock()

	result := make(map[int64]struct{})
	key := sceneRoomKey{mapID: mapID, instanceID: instanceID}
	if channel, ok := sm.channels[channelID]; ok {
		if room, ok := channel[key]; ok {
			for _, conn := range room {
				if charID := conn.GetCharacterID(); charID > 0 {
					result[charID] = struct{}{}
				}
			}
		}
	}
	return result
}
