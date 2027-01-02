// Battle encounter creation and participant setup.
package combat

import (
	"context"
	"fmt"
	"math"
	"slices"

	"mcgame-server/internal/domain/character"
	"mcgame-server/internal/domain/combat"
	domainelement "mcgame-server/internal/domain/element"
	domainpet "mcgame-server/internal/domain/pet"
	"mcgame-server/internal/domain/stats"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

func (s *Service) initBattleFieldID(ctx context.Context, battle *combat.Battle, charID int64) {
	if s.battleLogRepo != nil {
		logID, err := s.battleLogRepo.CreateInitial(ctx, battle)
		if err != nil {
			s.logger.Warn("Failed to create initial battle log", zap.Error(err))
			battle.BattleFieldID = fmt.Sprintf("%d_%d", battle.CreatedAt.UnixMilli(), charID)
			return
		}
		battle.LogID = logID
		battle.BattleFieldID = fmt.Sprintf("%d_%d", logID, charID)
		return
	}
	battle.BattleFieldID = fmt.Sprintf("%d_%d", battle.CreatedAt.UnixMilli(), charID)
}

func playerBattlePositions(playerInFront bool) ([]combat.BattlePosition, []combat.BattlePosition) {
	if playerInFront {
		return combat.PlayerPetPositions, combat.PlayerCharPositions
	}
	return combat.PlayerCharPositions, combat.PlayerPetPositions
}

func copyCharStatsToParticipant(p *combat.Participant, c *character.Character) {
	p.Level = c.Level
	p.MaxHP = c.MaxHP
	p.CurrentHP = c.CurrentHP
	if p.MaxHP > 0 && p.CurrentHP > p.MaxHP {
		p.CurrentHP = p.MaxHP
	}
	p.MaxMP = c.MaxMP
	p.CurrentMP = c.CurrentMP
	p.MaxSP = c.MaxSP
	if p.MaxSP <= 0 {
		p.MaxSP = stats.FixedMaxSP
	}
	p.CurrentSP = combat.ClampSP(c.CurrentSP, p.MaxSP)
	p.Attack = c.Attack
	p.Defense = c.Defense
	p.MagicAttack = c.MagicAttack
	p.MagicDefense = c.MagicDefense
	p.Speed = c.Speed
	p.Spirit = c.Spirit
	p.Agility = c.Agility
	p.Hit = c.Hit
	p.Dodge = c.Dodge
	p.Critical = c.Critical
	critBonus := c.FinalCriticalDamage
	if critBonus == 0 && c.CriticalDmg > combat.BaseCriticalDamage {
		critBonus = float64(c.CriticalDmg - combat.BaseCriticalDamage)
	}
	p.CriticalDmg, p.CriticalDmgFraction = splitRate(float64(combat.BaseCriticalDamage) + max(0, critBonus))
	p.Counter, p.CounterFraction = splitRate(c.FinalCounter)
	p.Combo, p.ComboFraction = splitRate(c.FinalCombo)
	p.HitFraction = c.ExactHit() - float64(c.Hit)
	p.DodgeFraction = c.ExactDodge() - float64(c.Dodge)
	p.PraDef = int(math.Round(c.FinalDefy))
	p.PraMagDef = p.PraDef
	p.ReduceHurt1, p.Reduce1Fraction = splitRate(c.FinalReduceHurt1)
	p.ReduceHurt2, p.Reduce2Fraction = splitRate(c.FinalReduceHurt2)
	p.FinalCutPhyPct = c.FinalPraDef
	p.FinalCutMagPct = c.FinalPraMagDef
	p.ResiCritical = int(math.Round(c.FinalResiCritical))
	p.ResiDefy = int(math.Round(c.FinalResiDefy))
	p.EnhPhyHurt = int(math.Round(c.FinalEnhPhyHurt))
	p.EnhMagicHurt = int(math.Round(c.FinalEnhMagicHurt))
	p.PraDefPct = c.FinalDefy
	p.PraMagDefPct = c.FinalDefy
	p.ResiCriticalPct = c.FinalResiCritical
	p.ResiDefyPct = c.FinalResiDefy
	p.EnhPhyHurtPct = c.FinalEnhPhyHurt
	p.EnhMagicHurtPct = c.FinalEnhMagicHurt
	if c.FinalCritical > 0 {
		p.CriticalPct = c.FinalCritical
	} else {
		p.CriticalPct = float64(c.Critical)
	}
	p.BreakRebornPct = c.FinalBreakReborn
	p.RebornPct = c.FinalRebornRate
	p.DebuffResistPct = c.FinalDebuffResiRate
	p.DebuffAccuracyPct = c.FinalDebuffSuccRate
	p.Ee = c.Ee
	p.Ef = c.Ef
	p.En = c.En
	p.Element = parseCharacterElementID(c.Ee)
}

func (s *Service) addPetParticipant(ctx context.Context, battle *combat.Battle, charID int64, position int) {
	battlePet, err := s.getBattlePet(ctx, charID)
	if err != nil || battlePet == nil {
		return
	}

	petParticipant := s.buildPetParticipantFromPet(ctx, battlePet, charID, position)
	if petParticipant == nil {
		return
	}

	battle.AddParticipant(petParticipant)

	s.logger.Debug("Pet joined battle",
		zap.Int64("pet_id", battlePet.ID),
		zap.String("pet_name", battlePet.Name))
}

func (s *Service) buildPetParticipantFromPet(ctx context.Context, battlePet *domainpet.Pet, charID int64, position int) *combat.Participant {
	if battlePet == nil {
		return nil
	}

	petParticipant := combat.NewParticipant(
		fmt.Sprintf("pet_%d", battlePet.ID),
		battlePet.Name,
		combat.SidePlayer,
		false,
	)
	petParticipant.Level = battlePet.Level
	petParticipant.MaxHP = battlePet.MaxHP
	petParticipant.CurrentHP = battlePet.CurrentHP
	petParticipant.MaxMP = battlePet.MaxMP
	petParticipant.CurrentMP = battlePet.CurrentMP
	petParticipant.IsAlive = battlePet.CurrentHP > 0

	combatStats := battlePet.GetCombatStats()
	petParticipant.Attack = combatStats["attack"]
	petParticipant.Defense = combatStats["defense"]
	petParticipant.MagicAttack = combatStats["magicAttack"]
	petParticipant.MagicDefense = combatStats["magicDefense"]
	petParticipant.Speed = combatStats["speed"]
	petParticipant.Hit, petParticipant.HitFraction = splitRate(petPropFloat(battlePet.Property, "finalHit"))
	petParticipant.Dodge, petParticipant.DodgeFraction = splitRate(petPropFloat(battlePet.Property, "finalDodge"))
	petParticipant.Critical = combatStats["critical"]
	petParticipant.CriticalDmg, petParticipant.CriticalDmgFraction = splitRate(float64(combat.BaseCriticalDamage) + max(0, petPropFloat(battlePet.Property, "finalCriticalDamage")))
	petParticipant.Counter, petParticipant.CounterFraction = splitRate(petPropFloat(battlePet.Property, "finalCounter"))
	petParticipant.Combo, petParticipant.ComboFraction = splitRate(petPropFloat(battlePet.Property, "finalCombo"))
	petParticipant.PraDefPct = petPropFloat(battlePet.Property, "finalDefy")
	petParticipant.PraMagDefPct = petParticipant.PraDefPct
	petParticipant.PraDef = int(math.Round(petParticipant.PraDefPct))
	petParticipant.PraMagDef = petParticipant.PraDef
	petParticipant.ReduceHurt1, petParticipant.Reduce1Fraction = splitRate(petPropFloat(battlePet.Property, "finalReduceHurt1"))
	petParticipant.ReduceHurt2, petParticipant.Reduce2Fraction = splitRate(petPropFloat(battlePet.Property, "finalReduceHurt2"))
	petParticipant.FinalCutPhyPct = petPropFloat(battlePet.Property, "finalPraDef")
	petParticipant.FinalCutMagPct = petPropFloat(battlePet.Property, "finalPraMagDef")
	petParticipant.RebornPct = petPropFloat(battlePet.Property, "finalRebornRate")
	petParticipant.BreakRebornPct = petPropFloat(battlePet.Property, "finalBreakReborn")
	petParticipant.DebuffResistPct = petPropFloat(battlePet.Property, stats.KeyDebuffResist)
	petParticipant.DebuffAccuracyPct = petPropFloat(battlePet.Property, stats.KeyDebuffAccuracy)
	petParticipant.ResiCritical = combatStats["resiCritical"]
	petParticipant.ResiCriticalPct = petPropFloat(battlePet.Property, "finalResiCritical")
	petParticipant.ResiDefy = combatStats["resiDefy"]
	petParticipant.ResiDefyPct = petPropFloat(battlePet.Property, "finalResiDefy")
	petParticipant.EnhPhyHurt = combatStats["enhPhyHurt"]
	petParticipant.EnhPhyHurtPct = petPropFloat(battlePet.Property, "finalEnhPhyHurt")
	petParticipant.EnhMagicHurt = combatStats["enhMagicHurt"]
	petParticipant.EnhMagicHurtPct = petPropFloat(battlePet.Property, "finalEnhMagicHurt")
	if fc := petPropFloat(battlePet.Property, "finalCritical"); fc > 0 {
		petParticipant.CriticalPct = fc
	} else {
		petParticipant.CriticalPct = float64(petParticipant.Critical)
	}
	petParticipant.EffStats = battlePet.Effective()
	petParticipant.EntityType = combat.ParticipantTypePet
	petParticipant.EntityID = battlePet.ID
	petParticipant.Element = domainelement.NormalizeClientElementID(battlePet.Element)
	petParticipant.Position = position
	petParticipant.OwnerID = charID
	petParticipant.SkillOverrides = battlePet.StoneSkills()
	petParticipant.PetSkills = battlePet.BattleSkillIDs()
	petParticipant.Spirit = int(math.Round(petPropFloat(battlePet.Property, "finalEnergy")))

	if battlePet.CreatureData != nil {
		petParticipant.ResCode = creatureDataInt(battlePet.CreatureData["resCode"])
		petParticipant.IconCode = creatureDataInt(battlePet.CreatureData["iconCode"])
		petParticipant.ColorCode = creatureDataInt(battlePet.CreatureData["colorCode"])
		petParticipant.PetColor = creatureDataInt(battlePet.CreatureData["c"])
	}
	petParticipant.ShowPSV = battlePet.ShownPSVResCode()
	s.applyPetSublimationElementMods(ctx, petParticipant, battlePet)

	return petParticipant
}

func splitRate(value float64) (int, float64) {
	whole := int(math.Trunc(value))
	return whole, value - float64(whole)
}

func petPropFloat(props map[string]interface{}, key string) float64 {
	if props == nil {
		return 0
	}
	switch v := props[key].(type) {
	case float64:
		return v
	case float32:
		return float64(v)
	case int:
		return float64(v)
	case int64:
		return float64(v)
	case int32:
		return float64(v)
	default:
		return 0
	}
}

func (s *Service) getBattlePet(ctx context.Context, charID int64) (*domainpet.Pet, error) {
	if s.battlePetProvider != nil {
		pet, err := s.battlePetProvider.GetActivePet(ctx, charID)
		if err != nil {
			return nil, err
		}
		if pet == nil || pet.Life <= 0 {
			return nil, nil
		}
		s.populateBattlePetCreatureData(pet)
		return pet, nil
	}

	pets, err := s.petRepo.FindByCharacterID(ctx, charID)
	if err != nil {
		return nil, err
	}

	var followingPet *domainpet.Pet
	for _, candidate := range pets {
		if candidate == nil {
			continue
		}
		if candidate.ClientState() == int(domainpet.PetStateBattle) {
			if candidate.Life <= 0 {
				continue
			}
			s.populateBattlePetCreatureData(candidate)
			return candidate, nil
		}
		if candidate.IsFollowing && followingPet == nil && candidate.Life > 0 {
			followingPet = candidate
		}
	}

	if followingPet != nil {
		s.populateBattlePetCreatureData(followingPet)
	}

	return followingPet, nil
}

func (s *Service) populateBattlePetCreatureData(p *domainpet.Pet) {
	if p == nil || p.CreatureData != nil {
		return
	}

	gm := s.getGameDataManager()
	if gm == nil {
		return
	}

	creature := gm.GetCreature(p.TemplateID)
	if creature == nil {
		return
	}

	p.SetCreatureData(creature)
}

func (s *Service) BuildNPCTemplateForCharacter(ctx context.Context, charID int64, npcID int) (NPCTemplateData, error) {
	char, err := s.charRepo.FindByID(ctx, charID)
	if err != nil {
		return NPCTemplateData{}, err
	}

	npcEntity, err := s.npcRepo.FindByID(ctx, npcID)
	if err != nil {
		return NPCTemplateData{}, err
	}

	npcTemplate := NPCTemplateData{
		ID:   npcID,
		Name: npcEntity.Name,
	}

	gm2 := s.getGameDataManager()
	if gm2 != nil {
		mapLevel := 0
		if mt := gm2.GetMap(char.MapID); mt != nil {
			mapLevel = int(mt.Level)
			if mapLevel <= 0 {
				mapLevel = int(mt.Lv)
			}
		}
		mapCreatures := gm2.GetMapCreaturesByMapID(char.MapID)
		for _, mc := range mapCreatures {
			if int(mc.Cid) != npcID {
				continue
			}
			creature := gm2.GetCreature(npcID)
			if creature == nil {
				break
			}
			level := int(mc.Level)
			if level <= 0 {
				level = int(creature.UseLv)
			}
			if level <= 0 && mapLevel > 0 {
				level = mapLevel
			}
			if level <= 0 {
				level = 10
			}
			npcTemplate = CalculateCreatureStats(creature, level)
			npcTemplate.Exp = int(mc.Exp)
			npcTemplate.ExpMulti = mc.ExpMulti
			npcTemplate.BossFlag = int(mc.BossFlag)
			npcTemplate.WithCloud = int(mc.WithCloud)
			break
		}
	}
	if npcTemplate.Level <= 0 {
		npcTemplate.Level = 10
	}

	return npcTemplate, nil
}

func (s *Service) BuildCreatureTemplateForCharacter(ctx context.Context, charID int64, creatureID int) (NPCTemplateData, error) {
	char, err := s.charRepo.FindByID(ctx, charID)
	if err != nil {
		return NPCTemplateData{}, err
	}

	gm := s.getGameDataManager()
	if gm == nil {
		return NPCTemplateData{}, pkgerrors.ErrNotFound
	}

	creatureTemplate := gm.GetCreature(creatureID)
	if creatureTemplate == nil {
		return NPCTemplateData{}, pkgerrors.ErrNotFound
	}

	mapLevel := 0
	if mt := gm.GetMap(char.MapID); mt != nil {
		mapLevel = int(mt.Level)
		if mapLevel <= 0 {
			mapLevel = int(mt.Lv)
		}
	}

	for _, mc := range gm.GetMapCreaturesByMapID(char.MapID) {
		if int(mc.Cid) != creatureID {
			continue
		}

		level := int(mc.Level)
		if level <= 0 {
			level = int(creatureTemplate.UseLv)
		}
		if level <= 0 && mapLevel > 0 {
			level = mapLevel
		}
		if level <= 0 {
			level = 10
		}

		template := CalculateCreatureStats(creatureTemplate, level)
		template.Exp = int(mc.Exp)
		template.ExpMulti = mc.ExpMulti
		template.BossFlag = int(mc.BossFlag)
		template.WithCloud = int(mc.WithCloud)
		return template, nil
	}

	level := int(creatureTemplate.UseLv)
	if level <= 0 && mapLevel > 0 {
		level = mapLevel
	}
	if level <= 0 {
		level = 10
	}

	return CalculateCreatureStats(creatureTemplate, level), nil
}

func (s *Service) BuildCreatureTemplateAtLevel(ctx context.Context, charID int64, creatureID, level int) (NPCTemplateData, error) {
	char, err := s.charRepo.FindByID(ctx, charID)
	if err != nil {
		return NPCTemplateData{}, err
	}

	gm := s.getGameDataManager()
	if gm == nil {
		return NPCTemplateData{}, pkgerrors.ErrNotFound
	}

	creatureTemplate := gm.GetCreature(creatureID)
	if creatureTemplate == nil {
		return NPCTemplateData{}, pkgerrors.ErrNotFound
	}

	if level <= 0 {
		level = int(creatureTemplate.UseLv)
	}
	if level <= 0 {
		if mt := gm.GetMap(char.MapID); mt != nil {
			level = int(mt.Level)
			if level <= 0 {
				level = int(mt.Lv)
			}
		}
	}
	if level <= 0 {
		level = 10
	}

	return CalculateCreatureStats(creatureTemplate, level), nil
}

func (s *Service) StartPVEBattleWithRoster(ctx context.Context, charIDs []int64, mapID, channelID int, npcTemplates []NPCTemplateData, playerInFront bool) (*combat.Battle, error) {
	if len(charIDs) == 0 || len(npcTemplates) == 0 {
		return nil, pkgerrors.ErrInvalidInput
	}

	roster := normalizeBattleRoster(charIDs)
	for _, charID := range roster {
		existing, _ := s.battleRepo.GetByParticipant(fmt.Sprintf("%d", charID))
		if existing != nil && existing.IsActive() {
			if !s.resolveDefeatedPlayerBattle(ctx, charID, existing) {
				return nil, pkgerrors.ErrInBattle
			}
		}
	}

	battle := combat.NewBattle(combat.BattleTypePVE, mapID)
	battle.ChannelID = channelID
	playerPositions, petPositions := playerBattlePositions(playerInFront)
	if len(roster) > len(playerPositions) {
		roster = roster[:len(playerPositions)]
	}

	for index, charID := range roster {
		player, err := s.buildPlayerParticipant(ctx, charID, playerPositions[index].ToInt())
		if err != nil {
			return nil, err
		}
		battle.AddParticipant(player)
		s.addPetParticipant(ctx, battle, charID, petPositions[index].ToInt())
	}

	enemySlots := make([]combat.BattlePosition, 0, len(combat.EnemyCharPositions)+len(combat.EnemyPetPositions))
	enemySlots = append(enemySlots, combat.EnemyCharPositions...)
	enemySlots = append(enemySlots, combat.EnemyPetPositions...)

	for index, npcTemplate := range npcTemplates {
		if index >= len(enemySlots) {
			break
		}

		slot := enemySlots[index].ToInt()
		npcTemplate = NormalizeEncounterTemplateForPlayer(npcTemplate, partyReferenceLevel(battle.Participants))
		npcLevel := npcTemplate.Level
		if npcLevel <= 0 {
			npcLevel = 10
		}

		enemy := combat.NewParticipant(
			fmt.Sprintf("npc_%d", slot),
			npcTemplate.Name,
			combat.SideEnemy,
			true,
		)
		enemy.Level = npcLevel
		enemy.EntityType = combat.ParticipantTypeCreature
		enemy.EntityID = int64(npcTemplate.ID)
		enemy.ResCode = npcTemplate.ResCode
		enemy.IconCode = npcTemplate.IconCode
		enemy.ColorCode = npcTemplate.ColorCode
		enemy.BossFlag = npcTemplate.BossFlag
		enemy.WithCloud = npcTemplate.WithCloud
		enemy.Position = slot
		applyTemplateStats(enemy, npcTemplate)
		battle.AddParticipant(enemy)
	}

	s.applyBattleClassPassives(ctx, battle)
	battle.Start()
	s.initBattleFieldID(ctx, battle, roster[0])

	if err := s.battleRepo.Store(battle); err != nil {
		return nil, err
	}

	s.logger.Info("PVE battle started with roster",
		zap.String("battle_id", battle.ID),
		zap.String("battle_field_id", battle.BattleFieldID),
		zap.Int64s("character_ids", roster),
		zap.Int("enemy_count", len(npcTemplates)))

	return battle, nil
}

func (s *Service) StartStageBattle(
	ctx context.Context,
	charIDs []int64,
	mapID int,
	channelID int,
	enemyTemplates []NPCTemplateData,
	playerInFront bool,
	bossCtx *combat.BossContext,
) (*combat.Battle, error) {
	if len(charIDs) == 0 || len(enemyTemplates) == 0 {
		return nil, pkgerrors.ErrInvalidInput
	}

	roster := normalizeBattleRoster(charIDs)
	for _, charID := range roster {
		existing, _ := s.battleRepo.GetByParticipant(fmt.Sprintf("%d", charID))
		if existing != nil && existing.IsActive() {
			if !s.resolveDefeatedPlayerBattle(ctx, charID, existing) {
				return nil, pkgerrors.ErrInBattle
			}
		}
	}

	battle := combat.NewBattle(combat.BattleTypePVE, mapID)
	battle.ChannelID = channelID
	battle.BossCtx = bossCtx
	playerPositions, petPositions := playerBattlePositions(playerInFront)
	if len(roster) > len(playerPositions) {
		roster = roster[:len(playerPositions)]
	}

	for index, charID := range roster {
		player, err := s.buildPlayerParticipant(ctx, charID, playerPositions[index].ToInt())
		if err != nil {
			return nil, err
		}
		battle.AddParticipant(player)
		s.addPetParticipant(ctx, battle, charID, petPositions[index].ToInt())
	}

	enemySlots := make([]combat.BattlePosition, 0, len(combat.EnemyCharPositions)+len(combat.EnemyPetPositions))
	enemySlots = append(enemySlots, combat.EnemyCharPositions...)
	enemySlots = append(enemySlots, combat.EnemyPetPositions...)

	for index, npcTemplate := range enemyTemplates {
		if index >= len(enemySlots) {
			break
		}
		slot := enemySlots[index].ToInt()
		npcTemplate = NormalizeEncounterTemplateForPlayer(npcTemplate, partyReferenceLevel(battle.Participants))
		npcLevel := npcTemplate.Level
		if npcLevel <= 0 {
			npcLevel = 10
		}
		enemy := combat.NewParticipant(fmt.Sprintf("npc_%d", slot), npcTemplate.Name, combat.SideEnemy, true)
		enemy.Level = npcLevel
		enemy.EntityType = combat.ParticipantTypeCreature
		enemy.EntityID = int64(npcTemplate.ID)
		enemy.ResCode = npcTemplate.ResCode
		enemy.IconCode = npcTemplate.IconCode
		enemy.ColorCode = npcTemplate.ColorCode
		enemy.BossFlag = npcTemplate.BossFlag
		enemy.WithCloud = npcTemplate.WithCloud
		enemy.Position = slot
		applyTemplateStats(enemy, npcTemplate)
		battle.AddParticipant(enemy)
	}

	s.applyBattleClassPassives(ctx, battle)
	applyBattleRules(battle)
	battle.Start()
	s.initBattleFieldID(ctx, battle, roster[0])

	if err := s.battleRepo.Store(battle); err != nil {
		return nil, err
	}
	return battle, nil
}

func (s *Service) buildPlayerParticipant(ctx context.Context, charID int64, position int) (*combat.Participant, error) {
	char, err := s.charRepo.FindByID(ctx, charID)
	if err != nil {
		return nil, err
	}
	char = char.Clone()

	gm := s.getGameDataManager()
	if gm != nil {
		if ct := gm.GetClass(char.ClassID); ct != nil {
			char.SetClassAptitudes(
				int(ct.AptStrength),
				int(ct.AptAgility),
				int(ct.AptStamina),
				int(ct.AptIntelligence),
				int(ct.AptEnergy),
			)
		}
	}

	char.RecalculateStats()
	if s.equipStatsProvider != nil {
		if elemProvider, ok := s.equipStatsProvider.(interface {
			ApplyCharacterElementState(context.Context, *character.Character)
		}); ok {
			elemProvider.ApplyCharacterElementState(ctx, char)
		}
		bonuses := s.equipStatsProvider.AggregateEquipmentStats(ctx, charID)
		char.ApplyEquipmentBonuses(bonuses)
	}

	player := combat.NewParticipant(fmt.Sprintf("%d", charID), char.Name, combat.SidePlayer, false)
	copyCharStatsToParticipant(player, char)
	player.EffStats = char.Effective()
	if s.skillRepo != nil {
		if learned, err := s.skillRepo.FindByCharacterID(ctx, charID); err == nil && len(learned) > 0 {
			player.LearnedSkillIDs = make([]int, 0, len(learned))
			for _, cs := range learned {
				if cs != nil && cs.SkillID > 0 {
					player.LearnedSkillIDs = append(player.LearnedSkillIDs, cs.SkillID)
				}
			}
		}
	}
	s.applyArtifactEffects(ctx, player, charID)
	s.applyPlayerClassPassives(ctx, player, charID)
	s.applyFairySkills(ctx, player, charID, char.ClassID)
	s.applyCharacterSublimationElementMods(ctx, player, charID)
	player.EntityType = combat.ParticipantTypeCharacter
	player.EntityID = charID
	player.Position = position

	if gm != nil {
		classTemplate := gm.GetClass(char.ClassID)
		if classTemplate != nil {
			if char.Gender == 1 {
				player.ResCode = int(classTemplate.ResCodeFemale)
				player.IconCode = int(classTemplate.IconCodeFemale)
			} else {
				player.ResCode = int(classTemplate.ResCodeMale)
				player.IconCode = int(classTemplate.IconCodeMale)
			}
		}
	}
	s.applyBattleAppearance(ctx, player, char)

	return player, nil
}

func normalizeBattleRoster(charIDs []int64) []int64 {
	roster := make([]int64, 0, len(charIDs))
	for _, charID := range charIDs {
		if charID <= 0 || slices.Contains(roster, charID) {
			continue
		}
		roster = append(roster, charID)
	}
	return roster
}

func partyReferenceLevel(participants []*combat.Participant) int {
	for _, participant := range participants {
		if participant == nil {
			continue
		}
		if participant.Side != combat.SidePlayer || participant.EntityType != combat.ParticipantTypeCharacter {
			continue
		}
		if participant.Level > 0 {
			return participant.Level
		}
	}
	return 1
}

func (s *Service) BuildNPCTemplatesForCharacter(ctx context.Context, charID int64, npcID int) ([]NPCTemplateData, *combat.BossContext, error) {
	char, err := s.charRepo.FindByID(ctx, charID)
	if err != nil {
		return nil, nil, err
	}

	var bossCtx *combat.BossContext
	if s.scheduleBoss != nil {
		if cfg, ok := s.scheduleBoss.LookupConfig(npcID); ok && cfg != nil {
			bossCtx = &combat.BossContext{
				BossNID: npcID,
				Source:  "schedule",
				Tier:    string(cfg.Tier),
			}
		}
	}

	gm := s.getGameDataManager()
	if gm != nil {
		mapLevel := 0
		if mt := gm.GetMap(char.MapID); mt != nil {
			mapLevel = int(mt.Level)
			if mapLevel <= 0 {
				mapLevel = int(mt.Lv)
			}
		}
		if rows := gm.GetNpcCreaturesByNid(npcID); len(rows) > 0 {
			templates := make([]NPCTemplateData, 0, len(rows))
			for _, row := range rows {
				cid := int(row.Cid)
				creature := gm.GetCreature(cid)
				if creature == nil {
					continue
				}
				level := int(row.Level)
				if level <= 0 {
					level = int(creature.UseLv)
				}
				if level <= 0 && mapLevel > 0 {
					level = mapLevel
				}
				if level <= 0 {
					level = 10
				}
				tpl := CalculateCreatureStats(creature, level)
				tpl.ID = cid
				tpl.Exp = int(row.Exp)
				tpl.ExpMulti = row.ExpMulti
				tpl.BossFlag = int(row.BossFlag)
				if tpl.Name == "" {
					tpl.Name = fmt.Sprintf("Boss #%d", cid)
				}
				templates = append(templates, tpl)
			}
			if len(templates) > 0 {
				return templates, bossCtx, nil
			}
		}
	}

	tpl, err := s.BuildNPCTemplateForCharacter(ctx, charID, npcID)
	if err != nil {
		return nil, nil, err
	}
	return []NPCTemplateData{tpl}, bossCtx, nil
}

func (s *Service) StartPVEBattle(ctx context.Context, charID int64, npcID, channelID int, playerInFront bool) (*combat.Battle, error) {
	char, err := s.charRepo.FindByID(ctx, charID)
	if err != nil {
		return nil, err
	}
	char = char.Clone()
	npcTemplates, bossCtx, err := s.BuildNPCTemplatesForCharacter(ctx, charID, npcID)
	if err != nil {
		return nil, err
	}
	battle, err := s.StartPVEBattleWithRoster(ctx, []int64{charID}, char.MapID, channelID, npcTemplates, playerInFront)
	if err != nil {
		return nil, err
	}
	if bossCtx != nil {
		battle.BossCtx = bossCtx
	}
	return battle, nil
}

func (s *Service) StartPVEBattleWithTemplate(ctx context.Context, charID int64, mapID, channelID int, npcTemplate NPCTemplateData, playerInFront bool) (*combat.Battle, error) {
	return s.StartPVEBattleWithRoster(ctx, []int64{charID}, mapID, channelID, []NPCTemplateData{npcTemplate}, playerInFront)
}

func (s *Service) StartPVEBattleWithMultipleEnemies(ctx context.Context, charID int64, mapID, channelID int, npcTemplates []NPCTemplateData, playerInFront bool) (*combat.Battle, error) {
	return s.StartPVEBattleWithRoster(ctx, []int64{charID}, mapID, channelID, npcTemplates, playerInFront)
}
