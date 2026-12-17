// Thread-safe Cache and Manager lookup getters for Phase 6C Feast and MYTC static tables.
package gamedata

import "mcgame-server/internal/gamedata/models"

func (c *Cache) GetFeast(id int) *models.FeastTemplate {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.feasts[id]
}

func (c *Cache) ListFeasts() []*models.FeastTemplate {
	c.mu.RLock()
	defer c.mu.RUnlock()
	out := make([]*models.FeastTemplate, 0, len(c.feasts))
	for _, f := range c.feasts {
		out = append(out, f)
	}
	return out
}

func (c *Cache) GetMytcSuit(id int) *models.MytcSuitTemplate {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.mytcSuits[id]
}

func (c *Cache) ListMytcSuits() []*models.MytcSuitTemplate {
	c.mu.RLock()
	defer c.mu.RUnlock()
	out := make([]*models.MytcSuitTemplate, 0, len(c.mytcSuits))
	for _, s := range c.mytcSuits {
		out = append(out, s)
	}
	return out
}

func (c *Cache) GetMytcDetail(id int) *models.MytcDetailTemplate {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.mytcDetails[id]
}

func (c *Cache) ListMytcDetails() []*models.MytcDetailTemplate {
	c.mu.RLock()
	defer c.mu.RUnlock()
	out := make([]*models.MytcDetailTemplate, 0, len(c.mytcDetails))
	for _, d := range c.mytcDetails {
		out = append(out, d)
	}
	return out
}

func (m *Manager) GetFeast(id int) *models.FeastTemplate {
	return m.cache.Load().GetFeast(id)
}

func (m *Manager) ListFeasts() []*models.FeastTemplate {
	return m.cache.Load().ListFeasts()
}

func (m *Manager) GetMytcSuit(id int) *models.MytcSuitTemplate {
	return m.cache.Load().GetMytcSuit(id)
}

func (m *Manager) ListMytcSuits() []*models.MytcSuitTemplate {
	return m.cache.Load().ListMytcSuits()
}

func (m *Manager) GetMytcDetail(id int) *models.MytcDetailTemplate {
	return m.cache.Load().GetMytcDetail(id)
}

func (m *Manager) ListMytcDetails() []*models.MytcDetailTemplate {
	return m.cache.Load().ListMytcDetails()
}
