// The guarding fairy in the login cData. Both clients draw the follower from cData.fairy.resCode.
package auth

import "context"

type fairyVisualProvider interface {
	GuardVisual(ctx context.Context, charID int64) map[string]interface{}
}

func (h *Handler) SetFairyVisualProvider(provider fairyVisualProvider) {
	h.fairyVisuals = provider
}

func (h *Handler) applyFairyCData(ctx context.Context, charID int64, cData map[string]interface{}) {
	if h.fairyVisuals == nil {
		return
	}
	if visual := h.fairyVisuals.GuardVisual(ctx, charID); visual != nil {
		cData["fairy"] = visual
	}
}
