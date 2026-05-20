package repository

import (
	"context"

	"github.com/jd-opensource/joylive-control-plane/internal/model"
	"gorm.io/gorm"
)

type LaneRepository interface {
	GetLaneSpaceById(ctx context.Context, spaceId string) (*model.LaneSpace, error)
	GetLaneSpaces(ctx context.Context) ([]*model.LaneSpace, error)
	GetLanesBySpaceId(ctx context.Context, laneSpaceId string) ([]*model.Lane, error)
}

func NewLaneRepository(
	repository *Repository,
) LaneRepository {
	return &laneRepository{
		Repository: repository,
	}
}

type laneRepository struct {
	*Repository
}

func (r *laneRepository) GetLaneSpaces(ctx context.Context) ([]*model.LaneSpace, error) {
	queryResult := make([]*model.LaneSpace, 0)
	result := r.Repository.DB(ctx).Find(&queryResult)
	if result.Error != nil {
		return nil, result.Error
	}
	return queryResult, nil
}

func (r *laneRepository) GetLaneSpaceById(ctx context.Context, laneSpaceId string) (*model.LaneSpace, error) {
	var entity model.LaneSpace
	result := r.Repository.DB(ctx).Where("id = ?", laneSpaceId).Limit(1).Find(&entity)
	if result.Error != nil {
		return nil, result.Error
	}
	return &entity, nil
}

func (r *laneRepository) GetLanesBySpaceId(ctx context.Context, laneSpaceId string) ([]*model.Lane, error) {
	queryResult := make([]*model.Lane, 0)
	result := r.Repository.DB(ctx).Preload("Rules", func(db *gorm.DB) *gorm.DB {
		return db.Order("lane_rule.created_at ASC").Where("enabled > 0")
	}).Where("lane_space_id = ? AND enabled > 0", laneSpaceId).Find(&queryResult)
	if result.Error != nil {
		return nil, result.Error
	}
	return queryResult, nil
}
