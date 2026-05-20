package repository

import (
	"context"

	"github.com/jd-opensource/joylive-control-plane/internal/model"
)

type FaultRepository interface {
	GetFaults(ctx context.Context, spaceCode, sourceApplication, targetServiceId string) ([]*model.Fault, error)
}

func NewFaultRepository(
	repository *Repository,
) FaultRepository {
	return &faultRepository{
		Repository: repository,
	}
}

type faultRepository struct {
	*Repository
}

func (r *faultRepository) GetFaults(ctx context.Context, spaceCode, sourceApplication, targetServiceId string) ([]*model.Fault, error) {
	queryResult := make([]*model.Fault, 0)
	result := r.Repository.DB(ctx).Where("space_code = ? AND source_application = ? AND target_service_id = ? AND enabled > 0",
		spaceCode, sourceApplication, targetServiceId).Find(&queryResult)
	if result.Error != nil {
		return nil, result.Error
	}
	return queryResult, nil
}
