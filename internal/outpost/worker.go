package outpost

import (
	"context"
	"gotest/internal/background"
	"log/slog"
)

type RewardStore interface {
	DeliverNextReward(context.Context) (bool, error)
}

func DeliverRewards(ctx context.Context, store RewardStore, logger *slog.Logger) {
	background.Deliver(ctx, store.DeliverNextReward, logger, "outpost reward delivery failed")
}
