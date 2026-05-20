package repository

import (
	"context"

	"github.com/jd-opensource/joylive-control-plane/internal/model"
)

type RouteRepository interface {
	GetRoutes(ctx context.Context, spaceCode, targetServiceId string) ([]*model.Route, error)
	//Query(ctx context.Context, params v1.RouteQuery) (*[]model.Route, error)
}

func NewRouteRepository(
	repository *Repository,
) RouteRepository {
	return &routeRepository{
		Repository: repository,
	}
}

type routeRepository struct {
	*Repository
}

func (r *routeRepository) GetRoutes(ctx context.Context, spaceCode, targetServiceId string) ([]*model.Route, error) {
	queryResult := make([]*model.Route, 0)
	result := r.Repository.DB(ctx).Preload("Details").Where("space_code = ? AND target_service_id = ? AND enabled > 0",
		spaceCode, targetServiceId).Find(&queryResult)
	if result.Error != nil {
		return nil, result.Error
	}
	return queryResult, nil
}

//func (r *routeRepository) Query(ctx context.Context, params v1.RouteQuery) (*[]model.Route, error) {
//	var space model.Space
//	result := r.Repository.DB(ctx).Where("code = ?", params.Space).Limit(1).Find(&space)
//	if result.Error != nil {
//		return nil, result.Error
//	}
//	var service model.Service
//	result = r.Repository.DB(ctx).Where("space_id = ? AND name = ?", space.ID, params.Service).Limit(1).Find(&service)
//	if result.Error != nil {
//		return nil, result.Error
//	}
//	queryResult := make([]model.Route, 0)
//	result = r.Repository.DB(ctx).Where("source_application = ?", service.ID).Find(&queryResult)
//	if result.Error != nil {
//		return nil, result.Error
//	}
//	return &queryResult, nil
//}
