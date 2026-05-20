package repository

import (
	"context"

	"github.com/jd-opensource/joylive-control-plane/internal/model"
)

type PermissionRepository interface {
	GetPermissions(ctx context.Context, spaceCode, serviceId string) ([]*model.Permission, error)
}

func NewPermissionRepository(
	repository *Repository,
) PermissionRepository {
	return &permissionRepository{
		Repository: repository,
	}
}

type permissionRepository struct {
	*Repository
}

func (r *permissionRepository) GetPermissions(ctx context.Context, spaceCode, serviceId string) ([]*model.Permission, error) {
	queryResult := make([]*model.Permission, 0)
	result := r.Repository.DB(ctx).Where("space_code = ? AND target_service_id = ? AND enabled > 0", spaceCode, serviceId).Find(&queryResult)
	if result.Error != nil {
		return nil, result.Error
	}
	return queryResult, nil
}
