// Client creature template cache tracking for safe onAddPet preloading.
package rtmp

import (
	"strconv"
	"time"
)

const maxEmbeddedSWFCreatureID = 2330

func IsEmbeddedSWFSkillID(skillID int) bool {
	if skillID <= 0 {
		return true
	}
	if skillID >= 7057 && skillID <= 7099 {
		return false
	}
	if skillID == 72005 {
		return false
	}
	return true
}

func (c *Connection) HasLoadedCreatureTemplate(creatureID int) bool {
	if creatureID <= 0 || creatureID <= maxEmbeddedSWFCreatureID {
		return true
	}
	if c == nil {
		return false
	}
	c.creatureCacheMu.Lock()
	defer c.creatureCacheMu.Unlock()
	if c.loadedCreatureTemplates == nil {
		return false
	}
	return c.loadedCreatureTemplates[creatureID]
}

func (c *Connection) MarkCreatureTemplateLoaded(creatureID int) {
	if c == nil || creatureID <= 0 {
		return
	}
	c.creatureCacheMu.Lock()
	if c.loadedCreatureTemplates == nil {
		c.loadedCreatureTemplates = make(map[int]bool)
	}
	c.loadedCreatureTemplates[creatureID] = true
	var waiters []chan struct{}
	if c.creatureTemplateWaiters != nil {
		waiters = c.creatureTemplateWaiters[creatureID]
		delete(c.creatureTemplateWaiters, creatureID)
	}
	c.creatureCacheMu.Unlock()

	for _, ch := range waiters {
		close(ch)
	}
}

func (c *Connection) WaitForCreatureTemplateLoaded(creatureID int, timeout time.Duration) bool {
	if creatureID <= 0 || creatureID <= maxEmbeddedSWFCreatureID {
		return true
	}
	if c == nil {
		return false
	}
	c.creatureCacheMu.Lock()
	if c.loadedCreatureTemplates != nil && c.loadedCreatureTemplates[creatureID] {
		c.creatureCacheMu.Unlock()
		return true
	}
	ch := make(chan struct{})
	if c.creatureTemplateWaiters == nil {
		c.creatureTemplateWaiters = make(map[int][]chan struct{})
	}
	c.creatureTemplateWaiters[creatureID] = append(c.creatureTemplateWaiters[creatureID], ch)
	c.creatureCacheMu.Unlock()

	select {
	case <-ch:
		return true
	case <-c.closeChan:
		return false
	case <-time.After(timeout):
		return false
	}
}

func (c *Connection) HasLoadedSkillTemplate(skillID int) bool {
	if IsEmbeddedSWFSkillID(skillID) {
		return true
	}
	if c == nil {
		return false
	}
	c.creatureCacheMu.Lock()
	defer c.creatureCacheMu.Unlock()
	if c.loadedSkillTemplates == nil {
		return false
	}
	return c.loadedSkillTemplates[skillID]
}

func (c *Connection) MarkSkillTemplateLoaded(skillID int) {
	if c == nil || skillID <= 0 {
		return
	}
	c.creatureCacheMu.Lock()
	if c.loadedSkillTemplates == nil {
		c.loadedSkillTemplates = make(map[int]bool)
	}
	c.loadedSkillTemplates[skillID] = true
	var waiters []chan struct{}
	if c.skillTemplateWaiters != nil {
		waiters = c.skillTemplateWaiters[skillID]
		delete(c.skillTemplateWaiters, skillID)
	}
	c.creatureCacheMu.Unlock()

	for _, ch := range waiters {
		close(ch)
	}
}

func (c *Connection) WaitForSkillTemplateLoaded(skillID int, timeout time.Duration) bool {
	if IsEmbeddedSWFSkillID(skillID) {
		return true
	}
	if c == nil {
		return false
	}
	c.creatureCacheMu.Lock()
	if c.loadedSkillTemplates != nil && c.loadedSkillTemplates[skillID] {
		c.creatureCacheMu.Unlock()
		return true
	}
	ch := make(chan struct{})
	if c.skillTemplateWaiters == nil {
		c.skillTemplateWaiters = make(map[int][]chan struct{})
	}
	c.skillTemplateWaiters[skillID] = append(c.skillTemplateWaiters[skillID], ch)
	c.creatureCacheMu.Unlock()

	select {
	case <-ch:
		return true
	case <-c.closeChan:
		return false
	case <-time.After(timeout):
		return false
	}
}

func (c *Connection) IsWebSocket() bool {
	if c == nil {
		return false
	}
	sess := c.GetSession()
	return sess != nil && sess.Protocol == "ws"
}

func PreloadCreatureTemplates(conn *Connection, creatures map[int]string, waitTimeout time.Duration) {
	if conn == nil || len(creatures) == 0 || conn.GetTransport() == nil {
		return
	}
	if conn.IsWebSocket() {
		return
	}
	missing := make([]int, 0, len(creatures))
	for tid, name := range creatures {
		if tid <= maxEmbeddedSWFCreatureID || conn.HasLoadedCreatureTemplate(tid) {
			continue
		}
		_ = conn.SendCallback("onSay", map[string]interface{}{
			"channelId": 4,
			"type":      12,
			"id":        tid,
			"name":      name,
			"msg":       "",
			"pmLevel":   0,
		})
		missing = append(missing, tid)
	}
	if waitTimeout <= 0 {
		return
	}
	for _, tid := range missing {
		conn.WaitForCreatureTemplateLoaded(tid, waitTimeout)
	}
}

func extractPetAddMeta(petDTO map[string]interface{}) (int, string) {
	if petDTO == nil {
		return 0, ""
	}
	src := petDTO
	if dataMap, ok := petDTO["data"].(map[string]interface{}); ok && dataMap != nil {
		src = dataMap
	}
	tid := 0
	switch v := src["tid"].(type) {
	case int:
		tid = v
	case int32:
		tid = int(v)
	case int64:
		tid = int(v)
	case float64:
		tid = int(v)
	case string:
		if parsed, err := strconv.Atoi(v); err == nil {
			tid = parsed
		}
	}
	name, _ := src["petName"].(string)
	if name == "" {
		name, _ = src["name"].(string)
	}
	return tid, name
}

func SendOnAddPet(conn *Connection, petDTO map[string]interface{}, tid int, name string, waitTimeout time.Duration) error {
	if conn == nil || petDTO == nil {
		return nil
	}
	if tid <= 0 || name == "" {
		parsedTID, parsedName := extractPetAddMeta(petDTO)
		if tid <= 0 {
			tid = parsedTID
		}
		if name == "" {
			name = parsedName
		}
	}
	if tid > maxEmbeddedSWFCreatureID && !conn.IsWebSocket() && conn.GetTransport() != nil && !conn.HasLoadedCreatureTemplate(tid) {
		PreloadCreatureTemplates(conn, map[int]string{tid: name}, waitTimeout)
	}
	return conn.SendCallback("onAddPet", petDTO)
}
