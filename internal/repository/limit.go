package repository

import (
	"context"

	"github.com/jd-opensource/joylive-control-plane/internal/model"
)

type LimitRepository interface {
	GetLimits(ctx context.Context, spaceCode, serviceId, limitType string) ([]*model.Limit, error)
}

func NewLimitRepository(
	repository *Repository,
) LimitRepository {
	return &limitRepository{
		Repository: repository,
	}
}

type limitRepository struct {
	*Repository
}

func (r *limitRepository) GetLimits(ctx context.Context, spaceCode, serviceId, limitType string) ([]*model.Limit, error) {
	queryResult := make([]*model.Limit, 0)
	result := r.Repository.DB(ctx).Where("space_code = ? AND target_service_id = ? AND type = ? AND enabled > 0", spaceCode, serviceId, limitType).Find(&queryResult)
	if result.Error != nil {
		return nil, result.Error
	}
	return queryResult, nil
}
