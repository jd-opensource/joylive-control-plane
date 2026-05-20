package repository

import (
	"context"

	"github.com/jd-opensource/joylive-control-plane/internal/model"
)

type ServiceAliasRepository interface {
	GetServiceAliases(ctx context.Context, serviceId string) ([]*model.ServiceAlias, error)
}

func NewServiceAliasRepository(
	repository *Repository,
) ServiceAliasRepository {
	return &serviceAliasRepository{
		Repository: repository,
	}
}

type serviceAliasRepository struct {
	*Repository
}

func (r *serviceAliasRepository) GetServiceAliases(ctx context.Context, serviceId string) ([]*model.ServiceAlias, error) {
	queryResult := make([]*model.ServiceAlias, 0)
	result := r.Repository.DB(ctx).
		Where("service_id = ?", serviceId).
		Find(&queryResult)
	if result.Error != nil {
		return nil, result.Error
	}
	return queryResult, nil
}
