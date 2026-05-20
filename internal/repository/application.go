package repository

import (
	"context"
	"errors"

	v1 "github.com/jd-opensource/joylive-control-plane/api/v1"
	"github.com/jd-opensource/joylive-control-plane/internal/model"
	"gorm.io/gorm"
)

type ApplicationRepository interface {
	GetApplication(ctx context.Context, spaceCode, appName string) (*model.Application, error)
}

func NewApplicationRepository(
	repository *Repository,
) ApplicationRepository {
	return &applicationRepository{
		Repository: repository,
	}
}

type applicationRepository struct {
	*Repository
}

func (r *applicationRepository) GetApplication(ctx context.Context, spaceCode, appName string) (*model.Application, error) {
	var service model.Application
	db := r.DB(ctx).
		Preload("ApplicationServices.Service")
	if err := db.Where("name = ?", appName).First(&service).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, v1.ErrNotFound
		}
		return nil, err
	}
	return &service, nil
}
