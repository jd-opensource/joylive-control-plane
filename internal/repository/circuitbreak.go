package repository

import (
	"context"

	"github.com/jd-opensource/joylive-control-plane/internal/model"
)

type CircuitBreakRepository interface {
	GetCircuitBreaks(ctx context.Context, spaceCode, sourceApplication, targetServiceId string) ([]*model.CircuitBreak, error)
}

func NewCircuitBreakRepository(
	repository *Repository,
) CircuitBreakRepository {
	return &circuitBreakRepository{
		Repository: repository,
	}
}

type circuitBreakRepository struct {
	*Repository
}

func (r *circuitBreakRepository) GetCircuitBreaks(ctx context.Context, spaceCode, sourceApplication, targetServiceId string) ([]*model.CircuitBreak, error) {
	queryResult := make([]*model.CircuitBreak, 0)
	result := r.Repository.DB(ctx).Where("space_code = ? AND  source_application = ? AND target_service_id = ? AND enabled > 0",
		spaceCode, sourceApplication, targetServiceId).Find(&queryResult)
	if result.Error != nil {
		return nil, result.Error
	}
	return queryResult, nil
}
