package gamedata

import (
	"context"
	"sync/atomic"

	"go.uber.org/zap"

	"mcgame-server/internal/gamedata/models"
)

// Manager provides access to all game data templates
type Manager struct {
	repo   Repository
	cache  atomic.Pointer[Cache]
	logger *zap.Logger
}

// NewManager creates a new GameDataManager
func NewManager(repo Repository, logger *zap.Logger) *Manager {
	if logger == nil {
		logger = zap.NewNop()
	}
	m := &Manager{
		repo:   repo,
		logger: logger,
	}
	m.cache.Store(NewCache(logger))
	return m
}

func (m *Manager) LoadAll(ctx context.Context) error {
	_, _, err := m.ReloadAll(ctx)
	return err
}

func (m *Manager) ReloadAll(ctx context.Context) (int, int, error) {
	m.logger.Info("Loading game data into cache...")

	tableNames, err := m.repo.GetTableNames(ctx)
	if err != nil {
		return 0, 0, err
	}

	nextCache := NewCache(m.logger)
	totalRecords := 0
	for _, tableName := range tableNames {
		records, err := m.repo.GetAllByTable(ctx, tableName)
		if err != nil {
			m.logger.Warn("Failed to load table",
				zap.String("table", tableName),
				zap.Error(err))
			continue
		}

		if err := nextCache.LoadTable(tableName, records); err != nil {
			m.logger.Warn("Failed to cache table",
				zap.String("table", tableName),
				zap.Error(err))
			continue
		}

		totalRecords += len(records)
	}

	m.cache.Store(nextCache)
	m.logger.Info("Game data loaded",
		zap.Int("tables", len(tableNames)),
		zap.Int("total_records", totalRecords))

	return len(tableNames), totalRecords, nil
}

// GetCache returns the underlying cache for direct access
func (m *Manager) GetCache() *Cache {
	return m.cache.Load()
}

// GetRepository returns the underlying repository
func (m *Manager) GetRepository() Repository {
	return m.repo
}

// Stats returns statistics about loaded data
func (m *Manager) Stats() map[string]int {
	return m.cache.Load().Stats()
}

// Lookup methods - delegate to cache

func (m *Manager) GetClass(id int) *models.ClassTemplate {
	return m.cache.Load().GetClass(id)
}

func (m *Manager) GetAllClasses() []*models.ClassTemplate {
	return m.cache.Load().GetAllClasses()
}

func (m *Manager) GetCreature(id int) *models.CreatureTemplate {
	return m.cache.Load().GetCreature(id)
}

func (m *Manager) GetAllCreatures() []*models.CreatureTemplate {
	return m.cache.Load().GetAllCreatures()
}

func (m *Manager) GetCreatureLootByCreatureID(creatureID int) []*models.CreatureLootTemplate {
	return m.cache.Load().GetCreatureLootByCreatureID(creatureID)
}

func (m *Manager) GetEquipment(id int) *models.EquiptTemplateTemplate {
	return m.cache.Load().GetEquipment(id)
}

func (m *Manager) GetAllEquipment() []*models.EquiptTemplateTemplate {
	return m.cache.Load().GetAllEquipment()
}

func (m *Manager) GetAllCreatureHearts() []*models.CreaturehHeartTemplate {
	return m.cache.Load().GetAllCreatureHearts()
}

func (m *Manager) GetItem(id int) *models.ItemTemplateTemplate {
	return m.cache.Load().GetItem(id)
}

func (m *Manager) GetAllItems() []*models.ItemTemplateTemplate {
	return m.cache.Load().GetAllItems()
}

func (m *Manager) GetArtifactUpgrade(tid, level int) *models.ArtifactTemplate {
	return m.cache.Load().GetArtifactUpgrade(tid, level)
}

func (m *Manager) GetArtifactUpgradesByTid(tid int) []*models.ArtifactTemplate {
	return m.cache.Load().GetArtifactUpgradesByTid(tid)
}

func (m *Manager) ArtifactCumulativeSpirit(tid, throughLevel int) int64 {
	return m.cache.Load().ArtifactCumulativeSpirit(tid, throughLevel)
}

func (m *Manager) GetSkillIDsByUseEnv(useEnv int) []int {
	return m.cache.Load().GetSkillIDsByUseEnv(useEnv)
}

func (m *Manager) GetMineralTemplate(id int) *models.MineralTemplateTemplate {
	return m.cache.Load().GetMineralTemplate(id)
}

func (m *Manager) GetDiary(id int) *models.DiaryTemplate {
	return m.cache.Load().GetDiary(id)
}

func (m *Manager) GetMap(id int) *models.MapTemplate {
	return m.cache.Load().GetMap(id)
}

func (m *Manager) GetAllMaps() []*models.MapTemplate {
	return m.cache.Load().GetAllMaps()
}

func (m *Manager) GetNPC(id int) *models.NpcTemplate {
	return m.cache.Load().GetNPC(id)
}

func (m *Manager) GetAllNPCs() []*models.NpcTemplate {
	return m.cache.Load().GetAllNPCs()
}

func (m *Manager) GetNPCsByMapID(mapID int) []*models.NpcTemplate {
	return m.cache.Load().GetNPCsByMapID(mapID)
}

func (m *Manager) GetNPCsByName(name string) []*models.NpcTemplate {
	return m.cache.Load().GetNPCsByName(name)
}

func (m *Manager) GetBuilding(id int) *models.BuildingTemplate {
	return m.cache.Load().GetBuilding(id)
}

func (m *Manager) GetAllBuildings() []*models.BuildingTemplate {
	return m.cache.Load().GetAllBuildings()
}

func (m *Manager) GetExtendPositionsByMapID(mapID int) []*models.ExtendPositionTemplate {
	return m.cache.Load().GetExtendPositionsByMapID(mapID)
}

func (m *Manager) GetSkill(id int) *models.SkillTemplate {
	return m.cache.Load().GetSkill(id)
}

func (m *Manager) GetAllSkills() []*models.SkillTemplate {
	return m.cache.Load().GetAllSkills()
}

func (m *Manager) GetCreatureSkills(cid int) []*models.CreatureSkillTemplate {
	return m.cache.Load().GetCreatureSkills(cid)
}

func (m *Manager) GetQuest(id int) *models.QuestTemplate {
	return m.cache.Load().GetQuest(id)
}

func (m *Manager) GetAllQuests() []*models.QuestTemplate {
	return m.cache.Load().GetAllQuests()
}

func (m *Manager) GetQuestAwards(questID int) []*models.QuestAwardTemplate {
	return m.cache.Load().GetQuestAwards(questID)
}

func (m *Manager) GetItemAwardsByItemID(itemID int) []*models.ItemAwardTemplate {
	return m.cache.Load().GetItemAwardsByItemID(itemID)
}

func (m *Manager) GetQuestPre(questID int) []*models.QuestPreTemplate {
	return m.cache.Load().GetQuestPre(questID)
}

func (m *Manager) GetQuestRequire(questID int) []*models.QuestRequireTemplate {
	return m.cache.Load().GetQuestRequire(questID)
}

func (m *Manager) GetBuff(id int) *models.BuffTemplate {
	return m.cache.Load().GetBuff(id)
}

func (m *Manager) GetShop(id int) *models.ShopTemplate {
	return m.cache.Load().GetShop(id)
}

func (m *Manager) GetAllShops() []*models.ShopTemplate {
	return m.cache.Load().GetAllShops()
}

func (m *Manager) GetShopSlot(id int) *models.ShopSlotTemplate {
	return m.cache.Load().GetShopSlot(id)
}

func (m *Manager) GetAllShopSlots() []*models.ShopSlotTemplate {
	return m.cache.Load().GetAllShopSlots()
}

func (m *Manager) GetCredit(id int) *models.CreditTemplate {
	return m.cache.Load().GetCredit(id)
}

func (m *Manager) GetAllCredits() []*models.CreditTemplate {
	return m.cache.Load().GetAllCredits()
}

func (m *Manager) GetCreditsByShopID(shopID int) []*models.CreditTemplate {
	return m.cache.Load().GetCreditsByShopID(shopID)
}

func (m *Manager) GetPmRight(id int) *models.PmRightTemplate {
	return m.cache.Load().GetPmRight(id)
}

func (m *Manager) GetAllPmRights() []*models.PmRightTemplate {
	return m.cache.Load().GetAllPmRights()
}

func (m *Manager) GetShopSlotsBySid(sid int) []*models.ShopSlotTemplate {
	return m.cache.Load().GetShopSlotsBySid(sid)
}

func (m *Manager) GetMount(id int) *models.MountTemplate {
	return m.cache.Load().GetMount(id)
}

func (m *Manager) FindMountByTypeAndLevel(mountType int, level int) *models.MountTemplate {
	return m.cache.Load().FindMountByTypeAndLevel(mountType, level)
}

func (m *Manager) GetMountDress(id int) *models.MountDressTemplate {
	return m.cache.Load().GetMountDress(id)
}

func (m *Manager) GetPetTalent(id int) *models.PetTalentTemplate {
	return m.cache.Load().GetPetTalent(id)
}

func (m *Manager) GetAllPetTalents() []*models.PetTalentTemplate {
	return m.cache.Load().GetAllPetTalents()
}

func (m *Manager) FindPetTalentBySidLv(sid, lv int) *models.PetTalentTemplate {
	return m.cache.Load().FindPetTalentBySidLv(sid, lv)
}

func (m *Manager) GetPetSoul(id int) *models.PetSoulTemplate {
	return m.cache.Load().GetPetSoul(id)
}

func (m *Manager) GetAchievement(id int) *models.AchievementTemplate {
	return m.cache.Load().GetAchievement(id)
}

func (m *Manager) GetAllAchievements() []*models.AchievementTemplate {
	return m.cache.Load().GetAllAchievements()
}

func (m *Manager) GetAchievementRequiresByAchievementID(achievementID int) []*models.AchievementRequireTemplate {
	return m.cache.Load().GetAchievementRequiresByAchievementID(achievementID)
}

func (m *Manager) GetTitle(id int) *models.TitleTemplate {
	return m.cache.Load().GetTitle(id)
}

func (m *Manager) FindPetGuardByLevSid(level, sid int) *models.PetGuardTemplate {
	return m.cache.Load().FindPetGuardByLevSid(level, sid)
}

func (m *Manager) GetAllTitles() []*models.TitleTemplate {
	return m.cache.Load().GetAllTitles()
}

func (m *Manager) FindUniqueTitleByName(name string) *models.TitleTemplate {
	return m.cache.Load().FindUniqueTitleByName(name)
}

func (m *Manager) GetPetStone(id int) *models.PetStoneTemplate {
	return m.cache.Load().GetPetStone(id)
}

func (m *Manager) GetAllPetStones() []*models.PetStoneTemplate {
	return m.cache.Load().GetAllPetStones()
}

func (m *Manager) GetFairyTempalte(id int) *models.FairyTempalteTemplate {
	return m.cache.Load().GetFairyTempalte(id)
}

func (m *Manager) GetAllFairyTempaltes() []*models.FairyTempalteTemplate {
	return m.cache.Load().GetAllFairyTempaltes()
}

func (m *Manager) GetStarsTemplate(id int) *models.StarsTemplateTemplate {
	return m.cache.Load().GetStarsTemplate(id)
}

func (m *Manager) FindStarsTemplateByTypeAndLevel(starType int, level int) *models.StarsTemplateTemplate {
	return m.cache.Load().FindStarsTemplateByTypeAndLevel(starType, level)
}

func (m *Manager) GetAwakening(id int) *models.AwakeningTemplate {
	return m.cache.Load().GetAwakening(id)
}

func (m *Manager) GetAwakeningSkill(id int) *models.AwakeningSkillTemplate {
	return m.cache.Load().GetAwakeningSkill(id)
}

func (m *Manager) GetSoul(id int) *models.SoulTemplate {
	return m.cache.Load().GetSoul(id)
}

func (m *Manager) GetMedal(id int) *models.MedalTemplate {
	return m.cache.Load().GetMedal(id)
}

func (m *Manager) FindMedalByJoin(joinTid string, sid, level int) *models.MedalTemplate {
	return m.cache.Load().FindMedalByJoin(joinTid, sid, level)
}

func (m *Manager) GetExplorerMedal(id int) *models.ExplorerMedalTemplate {
	return m.cache.Load().GetExplorerMedal(id)
}

func (m *Manager) GetWarSprite(id int) *models.WarSpriteTemplate {
	return m.cache.Load().GetWarSprite(id)
}

func (m *Manager) GetPrsTree(id int) *models.PrsTreeTemplate {
	return m.cache.Load().GetPrsTree(id)
}

func (m *Manager) GetAllPrsTrees() []*models.PrsTreeTemplate {
	return m.cache.Load().GetAllPrsTrees()
}

func (m *Manager) GetPrsShow(id int) *models.PrsShowTemplate {
	return m.cache.Load().GetPrsShow(id)
}

func (m *Manager) GetPrsChip(id int) *models.PrsChipTemplate {
	return m.cache.Load().GetPrsChip(id)
}

func (m *Manager) GetSceneItemInstance(id int) *models.SceneitemInstanceTemplate {
	return m.cache.Load().GetSceneItemInstance(id)
}

func (m *Manager) GetSceneItemInstanceByTid(tid int) *models.SceneitemInstanceTemplate {
	return m.cache.Load().GetSceneItemInstanceByTid(tid)
}

// Query methods

// GetQuestsByLevel returns all quests available for a level range
func (m *Manager) GetQuestsByLevel(minLevel, maxLevel int) []*models.QuestTemplate {
	all := m.cache.Load().GetAllQuests()
	result := make([]*models.QuestTemplate, 0)
	for _, q := range all {
		qMinLevel := int(q.MinLevel)
		if qMinLevel >= minLevel && qMinLevel <= maxLevel {
			result = append(result, q)
		}
	}
	return result
}

// GetCreaturesByMap returns all creatures that spawn on a map
// Note: This requires looking up TBL_MAP_CREATURE table
func (m *Manager) GetCreaturesByMap(mapID int) []*models.CreatureTemplate {
	mapCreatures := m.cache.Load().GetMapCreaturesByMapID(mapID)
	result := make([]*models.CreatureTemplate, 0, len(mapCreatures))
	for _, mc := range mapCreatures {
		if creature := m.cache.Load().GetCreature(int(mc.Cid)); creature != nil {
			result = append(result, creature)
		}
	}
	return result
}

func (m *Manager) GetAllMapCreatures() []*models.MapCreatureTemplate {
	return m.cache.Load().GetAllMapCreatures()
}

func (m *Manager) GetAllNpcCreatures() []*models.NpcCreatureTemplate {
	return m.cache.Load().GetAllNpcCreatures()
}

func (m *Manager) GetMapCreaturesByMapID(mapID int) []*models.MapCreatureTemplate {
	return m.cache.Load().GetMapCreaturesByMapID(mapID)
}

func (m *Manager) GetNpcCreaturesByNid(nid int) []*models.NpcCreatureTemplate {
	return m.cache.Load().GetNpcCreaturesByNid(nid)
}

func (m *Manager) GetEquiptSuit(id int) *models.EquiptSuitTemplate {
	return m.cache.Load().GetEquiptSuit(id)
}

func (m *Manager) GetSkillPoolByPI(pi int) []*models.SkillPoolTemplate {
	return m.cache.Load().GetSkillPoolByPI(pi)
}

func (m *Manager) GetCreatureHandbookByMapID(mapID int) []*models.CreatureHandbookTemplate {
	return m.cache.Load().GetCreatureHandbookByMapID(mapID)
}

func (m *Manager) GetAllCreatureHandbooks() []*models.CreatureHandbookTemplate {
	return m.cache.Load().GetAllCreatureHandbooks()
}

func (m *Manager) GetCreatureHandbookByCreatureID(cid int) *models.CreatureHandbookTemplate {
	return m.cache.Load().GetCreatureHandbookByCreatureID(cid)
}

func (m *Manager) GetCreatureHandbookByEvolvedID(cid int) *models.CreatureHandbookTemplate {
	return m.cache.Load().GetCreatureHandbookByEvolvedID(cid)
}

func (m *Manager) GetRecipePlan(id int) *models.RecipePlanTemplate {
	return m.cache.Load().GetRecipePlan(id)
}

func (m *Manager) GetDress(id int) *models.DressTemplate {
	return m.cache.Load().GetDress(id)
}

func (m *Manager) GetAllDresses() []*models.DressTemplate {
	return m.cache.Load().GetAllDresses()
}

func (m *Manager) GetRecipe(id int) *models.RecipeTemplate {
	return m.cache.Load().GetRecipe(id)
}

func (m *Manager) GetAllRecipes() []*models.RecipeTemplate {
	return m.cache.Load().GetAllRecipes()
}

func (m *Manager) GetRecipePlansByRecipeID(recipeID int) []*models.RecipePlanTemplate {
	return m.cache.Load().GetRecipePlansByRecipeID(recipeID)
}

func (m *Manager) PlansByType(t int) []*models.PlanTemplate {
	return m.cache.Load().PlansByType(t)
}

func (m *Manager) GetCarveAward(id int) *models.CarveAwardTemplate {
	return m.cache.Load().GetCarveAward(id)
}

func (m *Manager) GetDecoHole(id int) *models.DecoHoleTemplate {
	return m.cache.Load().GetDecoHole(id)
}

func (m *Manager) GetDecoRune(id int) *models.DecoRuneTemplate {
	return m.cache.Load().GetDecoRune(id)
}

func (m *Manager) GetDecoShow(id int) *models.DecoShowTemplate {
	return m.cache.Load().GetDecoShow(id)
}

func (m *Manager) GetDecoShowsBySuitID(suitID int) []*models.DecoShowTemplate {
	return m.cache.Load().GetDecoShowsBySuitID(suitID)
}

func (m *Manager) GetAllHeiyaoshiPoints() []*models.HeiyaoshiPointTemplate {
	return m.cache.Load().GetAllHeiyaoshiPoints()
}

func (m *Manager) GetAllHeiyaoshiPointLinks() []*models.HeiyaoshiPointLinkTemplate {
	return m.cache.Load().GetAllHeiyaoshiPointLinks()
}

func (m *Manager) GetAllHeiyaoshiAreas() []*models.HeiyaoshiAreaTemplate {
	return m.cache.Load().GetAllHeiyaoshiAreas()
}

func (m *Manager) GetAllHeiyaoshiAreaAttrs() []*models.HeiyaoshiAreaAttributeTemplate {
	return m.cache.Load().GetAllHeiyaoshiAreaAttrs()
}

func (m *Manager) GetAllHeiyaoshiFullBuffs() []*models.HeiyaoshiFullBuffTemplate {
	return m.cache.Load().GetAllHeiyaoshiFullBuffs()
}
