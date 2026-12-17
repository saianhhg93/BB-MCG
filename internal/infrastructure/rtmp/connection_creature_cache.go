// Client creature template cache tracking for safe onAddPet preloading.
package rtmp

import (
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

func PreloadCreatureTemplates(conn *Connection, creatures map[int]string, waitTimeout time.Duration) {
	if conn == nil || len(creatures) == 0 || conn.GetTransport() == nil {
		return
	}
	if sess := conn.GetSession(); sess != nil && sess.Protocol == "ws" {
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
