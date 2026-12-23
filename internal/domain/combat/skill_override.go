// Skill overrides: a participant's cast of a base skill runs its empowered version while MP covers the higher cost.
package combat

func (tp *TurnProcessor) empoweredSkillCommand(actor *Participant, cmd *BattleCommand) *BattleCommand {
	if actor == nil || cmd == nil {
		return cmd
	}
	empoweredID := actor.SkillOverrides[cmd.SkillID]
	if empoweredID <= 0 {
		return cmd
	}
	info := tp.getSkillInfo(empoweredID)
	if info == nil || info.Template == nil || info.Kind == 2 || info.Template.MPCost > actor.CurrentMP {
		return cmd
	}
	empowered := *cmd
	empowered.SkillID = empoweredID
	return &empowered
}
