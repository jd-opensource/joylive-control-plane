package repository

import (
	"context"

	"github.com/jd-opensource/joylive-control-plane/internal/model"
)

type InvocationRepository interface {
	GetInvocations(ctx context.Context, spaceCode, sourceApplication, targetServiceId string) ([]*model.Invocation, error)
}

func NewInvocationRepository(
	repository *Repository,
) InvocationRepository {
	return &invocationRepository{
		Repository: repository,
	}
}

type invocationRepository struct {
	*Repository
}

func (r *invocationRepository) GetInvocations(ctx context.Context, spaceCode, sourceApplication, targetServiceId string) ([]*model.Invocation, error) {
	queryResult := make([]*model.Invocation, 0)
	db := r.Repository.DB(ctx)
	if len(spaceCode) > 0 {
		db = db.Where("space_code = ?", spaceCode)
	}
	if len(sourceApplication) > 0 {
		db = db.Where("source_application = ?", sourceApplication)
	}
	if len(targetServiceId) > 0 {
		db = db.Where("target_service_id = ?", targetServiceId)
	}
	result := db.Where("enabled > 0").Find(&queryResult)
	if result.Error != nil {
		return nil, result.Error
	}
	return queryResult, nil
}
