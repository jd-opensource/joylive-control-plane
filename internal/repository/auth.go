package repository

import (
	"context"

	"github.com/jd-opensource/joylive-control-plane/internal/model"
)

type AuthRepository interface {
	GetAuths(ctx context.Context, spaceCode, serviceId string) ([]*model.Auth, error)
}

func NewAuthRepository(
	repository *Repository,
) AuthRepository {
	return &authRepository{
		Repository: repository,
	}
}

type authRepository struct {
	*Repository
}

func (r *authRepository) GetAuths(ctx context.Context, spaceCode, serviceId string) ([]*model.Auth, error) {
	queryResult := make([]*model.Auth, 0)
	result := r.Repository.DB(ctx).Where("space_code = ? AND target_service_id = ? AND enabled > 0", spaceCode, serviceId).Find(&queryResult)
	if result.Error != nil {
		return nil, result.Error
	}
	return queryResult, nil
}
