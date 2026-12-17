// Thread-safe lookup getters on Cache and Manager for Phase 3 pet sublimation, contract, handbook, carve, and item templates.
package gamedata

import "mcgame-server/internal/gamedata/models"

func (c *Cache) GetSublimationPet(id int) *models.SublimationPetTemplate {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.sublimationPet[id]
}

func (c *Cache) GetPetContract(id int) *models.PetContractTemplate {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.petContracts[id]
}

func (c *Cache) GetCreatureHandbook(id int) *models.CreatureHandbookTemplate {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.creatureHbook[id]
}

func (c *Cache) GetCarve(id int) *models.CarveTemplate {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.carves[id]
}

func (c *Cache) GetCarveMaster(id int) *models.CarveMasterTemplate {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.carveMasters[id]
}

func (c *Cache) GetAllItemTemplates() []*models.ItemTemplateTemplate {
	c.mu.RLock()
	defer c.mu.RUnlock()
	out := make([]*models.ItemTemplateTemplate, 0, len(c.items))
	for _, item := range c.items {
		out = append(out, item)
	}
	return out
}

func (m *Manager) GetSublimationPet(id int) *models.SublimationPetTemplate {
	return m.cache.Load().GetSublimationPet(id)
}

func (m *Manager) GetPetContract(id int) *models.PetContractTemplate {
	return m.cache.Load().GetPetContract(id)
}

func (m *Manager) GetCreatureHandbook(id int) *models.CreatureHandbookTemplate {
	return m.cache.Load().GetCreatureHandbook(id)
}

func (m *Manager) GetCarve(id int) *models.CarveTemplate {
	return m.cache.Load().GetCarve(id)
}

func (m *Manager) GetCarveMaster(id int) *models.CarveMasterTemplate {
	return m.cache.Load().GetCarveMaster(id)
}

func (m *Manager) GetAllItemTemplates() []*models.ItemTemplateTemplate {
	return m.cache.Load().GetAllItemTemplates()
}
