// Thread-safe lookup getters on Cache and Manager for Phase 2 equipment sublimation and monster heart templates.
package gamedata

import "mcgame-server/internal/gamedata/models"

func (c *Cache) GetSublimation(id int) *models.SublimationTemplate {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.sublimations[id]
}

func (c *Cache) GetCreaturehHeart(id int) *models.CreaturehHeartTemplate {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.creatureHeart[id]
}

func (c *Cache) GetCreaturehCombine(id int) *models.CreaturehCombineTemplate {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.creatureComb[id]
}

func (c *Cache) GetAllCreaturehCombines() []*models.CreaturehCombineTemplate {
	c.mu.RLock()
	defer c.mu.RUnlock()
	out := make([]*models.CreaturehCombineTemplate, 0, len(c.creatureComb))
	for _, comb := range c.creatureComb {
		out = append(out, comb)
	}
	return out
}

func (c *Cache) GetCreaturehContain(id int) *models.CreaturehContainTemplate {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.creatureCont[id]
}

func (c *Cache) GetCreaturehPoint(id int) *models.CreaturehPointTemplate {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.creaturePoint[id]
}

func (m *Manager) GetSublimation(id int) *models.SublimationTemplate {
	return m.cache.Load().GetSublimation(id)
}

func (m *Manager) GetCreaturehHeart(id int) *models.CreaturehHeartTemplate {
	return m.cache.Load().GetCreaturehHeart(id)
}

func (m *Manager) GetCreaturehCombine(id int) *models.CreaturehCombineTemplate {
	return m.cache.Load().GetCreaturehCombine(id)
}

func (m *Manager) GetAllCreaturehCombines() []*models.CreaturehCombineTemplate {
	return m.cache.Load().GetAllCreaturehCombines()
}

func (m *Manager) GetCreaturehContain(id int) *models.CreaturehContainTemplate {
	return m.cache.Load().GetCreaturehContain(id)
}

func (m *Manager) GetCreaturehPoint(id int) *models.CreaturehPointTemplate {
	return m.cache.Load().GetCreaturehPoint(id)
}
