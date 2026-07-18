package stateguard

import (
	"context"

	configsvc "github.com/manufacturing-base/backend-go/internal/service/config"
)

// Guard 状态转换校验：优先 DB state_machine_configs，失败时回退 domain 硬编码。
type Guard struct {
	cfg *configsvc.ConfigService
}

func New(cfg *configsvc.ConfigService) *Guard {
	return &Guard{cfg: cfg}
}

// CanTransition entityType 与 state_machine_configs.entity_type 对齐（如 purchase_order）。
func (g *Guard) CanTransition(ctx context.Context, entityType, from, to string, fallback func(string, string) bool) bool {
	if g != nil && g.cfg != nil {
		ok, err := g.cfg.CanTransition(ctx, entityType, from, to)
		if err == nil {
			return ok
		}
	}
	if fallback != nil {
		return fallback(from, to)
	}
	return false
}
