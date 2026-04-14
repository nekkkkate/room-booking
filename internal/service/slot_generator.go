package service

import (
	"context"
	"time"

	"go.uber.org/zap"
)

type SlotGenerator struct {
	schedSvc *ScheduleService
	logger   *zap.Logger
}

func NewSlotGenerator(schedSvc *ScheduleService, logger *zap.Logger) *SlotGenerator {
	return &SlotGenerator{
		schedSvc: schedSvc,
		logger:   logger,
	}
}

func (g *SlotGenerator) Start(ctx context.Context) {
	g.run(ctx)
	ticker := time.NewTicker(24 * time.Hour)
	go func() {
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				g.run(ctx)
			case <-ctx.Done():
				return
			}
		}
	}()
}

func (g *SlotGenerator) run(ctx context.Context) {
	if err := g.schedSvc.ExtendSlotsForAllRooms(ctx); err != nil {
		g.logger.Error("slot generator failed", zap.Error(err))
	} else {
		g.logger.Info("slot generator completed successfully")
	}
}
