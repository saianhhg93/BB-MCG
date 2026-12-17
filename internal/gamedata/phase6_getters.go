// Thread-safe Cache and Manager lookup getters for Phase 6A Maze and Secret Treasure Hunt static tables.
package gamedata

import "mcgame-server/internal/gamedata/models"

func (c *Cache) GetMaze(id int) *models.MazeTemplate {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.mazes[id]
}

func (c *Cache) ListMazes() []*models.MazeTemplate {
	c.mu.RLock()
	defer c.mu.RUnlock()
	out := make([]*models.MazeTemplate, 0, len(c.mazes))
	for _, m := range c.mazes {
		out = append(out, m)
	}
	return out
}

func (c *Cache) GetMeventMap(id int) *models.MeventMapTemplate {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.meventMaps[id]
}

func (c *Cache) ListMeventMaps() []*models.MeventMapTemplate {
	c.mu.RLock()
	defer c.mu.RUnlock()
	out := make([]*models.MeventMapTemplate, 0, len(c.meventMaps))
	for _, m := range c.meventMaps {
		out = append(out, m)
	}
	return out
}

func (c *Cache) GetMeventType(id int) *models.MeventTypeTemplate {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.meventTypes[id]
}

func (c *Cache) ListMeventTypes() []*models.MeventTypeTemplate {
	c.mu.RLock()
	defer c.mu.RUnlock()
	out := make([]*models.MeventTypeTemplate, 0, len(c.meventTypes))
	for _, m := range c.meventTypes {
		out = append(out, m)
	}
	return out
}

func (c *Cache) GetAnswer(id int) *models.AnswerTemplate {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.answers[id]
}

func (c *Cache) ListAnswers() []*models.AnswerTemplate {
	c.mu.RLock()
	defer c.mu.RUnlock()
	out := make([]*models.AnswerTemplate, 0, len(c.answers))
	for _, a := range c.answers {
		out = append(out, a)
	}
	return out
}

func (m *Manager) GetMaze(id int) *models.MazeTemplate {
	return m.cache.Load().GetMaze(id)
}

func (m *Manager) ListMazes() []*models.MazeTemplate {
	return m.cache.Load().ListMazes()
}

func (m *Manager) GetMeventMap(id int) *models.MeventMapTemplate {
	return m.cache.Load().GetMeventMap(id)
}

func (m *Manager) ListMeventMaps() []*models.MeventMapTemplate {
	return m.cache.Load().ListMeventMaps()
}

func (m *Manager) GetMeventType(id int) *models.MeventTypeTemplate {
	return m.cache.Load().GetMeventType(id)
}

func (m *Manager) ListMeventTypes() []*models.MeventTypeTemplate {
	return m.cache.Load().ListMeventTypes()
}

func (m *Manager) GetAnswer(id int) *models.AnswerTemplate {
	return m.cache.Load().GetAnswer(id)
}

func (m *Manager) ListAnswers() []*models.AnswerTemplate {
	return m.cache.Load().ListAnswers()
}
