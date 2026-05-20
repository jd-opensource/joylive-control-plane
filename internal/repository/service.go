package repository

import (
	"context"
	"errors"

	v1 "github.com/jd-opensource/joylive-control-plane/api/v1"
	"github.com/jd-opensource/joylive-control-plane/internal/model"
	"gorm.io/gorm"
)

type ServiceRepository interface {
	GetService(ctx context.Context, spaceCode, serviceName string) (*model.Service, error)
	GetServicesByApplication(ctx context.Context, spaceCode, application string) ([]*model.Service, error)
	GetServices(ctx context.Context, spaceCode string) ([]*model.Service, error)
}

func NewServiceRepository(
	repository *Repository,
) ServiceRepository {
	return &serviceRepository{
		Repository: repository,
	}
}

type serviceRepository struct {
	*Repository
}

// GetService 根据服务名获取服务
func (r *serviceRepository) GetService(ctx context.Context, spaceCode, serviceName string) (*model.Service, error) {
	var service model.Service
	if err := r.DB(ctx).
		Preload("ApplicationServices.Application").
		Preload("ServiceAliases").
		Preload("ServiceGroups").
		Where("space_code = ? AND name = ?", spaceCode, serviceName).
		First(&service).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, v1.ErrNotFound
		}
		return nil, err
	}
	return &service, nil
}

// GetServicesByApplication 根据应用获取服务列表
func (r *serviceRepository) GetServicesByApplication(ctx context.Context, spaceCode, application string) ([]*model.Service, error) {
	var services []*model.Service

	query := r.db.WithContext(ctx).
		Preload("ApplicationServices.Application").
		Preload("ServiceAliases").
		Joins("JOIN application_service ON application_service.service_id = service.id").
		Joins("JOIN application ON application.id = application_service.application_id").
		Where("service.space_code = ?", spaceCode)

	if application != "" {
		query = query.Where("application.name = ?", application)
	}

	if err := query.Distinct("service.id").Find(&services).Error; err != nil {
		return nil, err
	}

	return services, nil
}

// GetServices 获取服务列表
func (r *serviceRepository) GetServices(ctx context.Context, spaceCode string) ([]*model.Service, error) {
	queryResult := make([]*model.Service, 0)
	result := r.Repository.DB(ctx).
		Preload("ApplicationServices.Application").
		Preload("ServiceAliases").
		Where("space_code = ?", spaceCode).
		Find(&queryResult)
	if result.Error != nil {
		return nil, result.Error
	}
	return queryResult, nil
}
