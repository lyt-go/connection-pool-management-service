package service

import (
	"connectionpool/internal/config"
	"connectionpool/internal/store"
	"connectionpool/pkg/logger"
)

func newEvaluatorService() *Service {
	return New(store.NewMemoryStore(), logger.NewLevel(logger.LevelError), &config.Config{MaxPageSize: 100})
}
