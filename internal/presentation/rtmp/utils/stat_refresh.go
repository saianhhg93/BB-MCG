// Shared character stat-refresh helper. RefreshAndPushCharacterStats clones the
// character, recomputes element and maker-set state, aggregates bonuses once,
// emits onUPP followed by onInitViewProp, and returns the refreshed clone.
package utils

import (
	"context"
	"reflect"

	domainchar "mcgame-server/internal/domain/character"
	"mcgame-server/internal/infrastructure/rtmp"
)

type StatRefreshService interface {
	ApplyCharacterElementState(ctx context.Context, char *domainchar.Character)
	ApplyCharacterMakerSetState(ctx context.Context, char *domainchar.Character)
	AggregateEquipmentStats(ctx context.Context, charID int64) domainchar.EquipmentStatBonuses
}

func isNilStatRefreshService(service StatRefreshService) bool {
	if service == nil {
		return true
	}
	v := reflect.ValueOf(service)
	switch v.Kind() {
	case reflect.Ptr, reflect.Interface, reflect.Map, reflect.Slice, reflect.Func, reflect.Chan:
		return v.IsNil()
	default:
		return false
	}
}

func sendInitViewPropPayload(sender interface {
	SendCallback(string, ...interface{}) error
}, payload interface{}) {
	if sender == nil {
		return
	}
	_ = sender.SendCallback("onInitViewProp", payload)
}

func RefreshAndPushCharacterStats(ctx *rtmp.RPCContext, service StatRefreshService, char *domainchar.Character) *domainchar.Character {
	if ctx == nil || ctx.Connection == nil || char == nil {
		return char
	}
	snapshot := char.Clone()
	if isNilStatRefreshService(service) {
		_ = ctx.Connection.SendCallback("onUPP", domainchar.BuildStatRefreshUPPPayload(snapshot))
		sendInitViewPropPayload(ctx.Connection, domainchar.BuildViewPropertiesFromBase(snapshot))
		return snapshot
	}
	service.ApplyCharacterElementState(ctx.Context, snapshot)
	service.ApplyCharacterMakerSetState(ctx.Context, snapshot)
	bonuses := service.AggregateEquipmentStats(ctx.Context, snapshot.ID)
	_ = ctx.Connection.SendCallback("onUPP", domainchar.BuildStatRefreshUPPPayloadWithEquipment(snapshot, bonuses))
	sendInitViewPropPayload(ctx.Connection, domainchar.BuildViewPropertiesWithEquipment(snapshot, bonuses))
	return snapshot
}
