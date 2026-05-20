package repository

import (
	"context"
	"errors"

	v1 "github.com/jd-opensource/joylive-control-plane/api/v1"
	"github.com/jd-opensource/joylive-control-plane/internal/model"
	"gorm.io/gorm"
)

type SpaceRepository interface {
	GetSpaces(ctx context.Context) ([]*model.Space, error)
	GetSpace(ctx context.Context, code string) (*model.Space, error)
}

func NewSpaceRepository(
	repository *Repository,
) SpaceRepository {
	return &spaceRepository{
		Repository: repository,
	}
}

type spaceRepository struct {
	*Repository
}

func (r *spaceRepository) GetSpaces(ctx context.Context) ([]*model.Space, error) {
	var spaces []*model.Space
	if err := r.DB(ctx).Find(&spaces).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, v1.ErrNotFound
		}
		return nil, err
	}
	return spaces, nil
}

func (r *spaceRepository) GetSpace(ctx context.Context, code string) (*model.Space, error) {
	var space model.Space
	if err := r.DB(ctx).
		Preload("SpaceRegistries.Registry").
		Preload("SpaceRegistries.RegistryK8s").
		Preload("SpaceRegistries.RegistryNacos").
		Preload("SpaceRegistries.RegistryRecord").
		Preload("SpaceRegistries.RegistryIstio").
		Preload("SpaceConfigCenters.Registry").
		Where("code = ?", code).First(&space).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, v1.ErrNotFound
		}
		return nil, err
	}
	return &space, nil
}
