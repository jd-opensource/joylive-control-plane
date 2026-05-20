package repository

import (
	"context"
	"errors"

	v1 "github.com/jd-opensource/joylive-control-plane/api/v1"
	"github.com/jd-opensource/joylive-control-plane/internal/model"
	"gorm.io/gorm"
)

type ServiceGroupRepository interface {
	GetServiceGroup(ctx context.Context, spaceCode, serviceName, group string) (*model.ServiceGroup, error)
	GetServiceGroups(ctx context.Context, spaceCode, serviceName string) ([]*model.ServiceGroup, error)
}

func NewServiceGroupRepository(
	repository *Repository,
) ServiceGroupRepository {
	return &serviceGroupRepository{
		Repository: repository,
	}
}

type serviceGroupRepository struct {
	*Repository
}

func (r *serviceGroupRepository) GetServiceGroup(ctx context.Context, spaceCode, serviceName, group string) (*model.ServiceGroup, error) {
	var serviceGroup model.ServiceGroup
	if err := r.DB(ctx).
		Joins("JOIN service ON service_group.service_id = service.id").
		Where("service.space_code = ? AND service.name = ?", spaceCode, serviceName).
		Where("code = ?", group).
		First(&serviceGroup).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, v1.ErrNotFound
		}
		return nil, err
	}
	return &serviceGroup, nil
}

func (r *serviceGroupRepository) GetServiceGroups(ctx context.Context, spaceCode, serviceName string) ([]*model.ServiceGroup, error) {
	queryResult := make([]*model.ServiceGroup, 0)
	result := r.Repository.DB(ctx).Joins("JOIN service ON service_group.service_id = service.id").
		Where("service.space_code = ? AND service.name = ?", spaceCode, serviceName).Find(&queryResult)
	if result.Error != nil {
		return nil, result.Error
	}
	return queryResult, nil
}
