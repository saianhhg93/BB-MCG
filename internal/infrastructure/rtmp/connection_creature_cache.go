// Client creature template cache tracking for safe onAddPet preloading.
package rtmp

import "time"

const maxEmbeddedSWFCreatureID = 2330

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
