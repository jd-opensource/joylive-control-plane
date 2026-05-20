package repository

import (
	"context"

	"github.com/jd-opensource/joylive-control-plane/internal/model"
	"github.com/meshware/suit-kit-golang/pkg/utils"
	"gorm.io/gorm"
)

type LoadBalanceRepository interface {
	GetLoadBalances(ctx context.Context, spaceCode, sourceApplication string, targetService *model.ServiceForm) ([]*model.LoadBalance, error)
	//Query(ctx context.Context, params v1.LoadBalanceQuery) (*[]model.LoadBalance, error)
}

func NewLoadBalanceRepository(
	repository *Repository,
) LoadBalanceRepository {
	return &loadBalanceRepository{
		Repository: repository,
	}
}

type loadBalanceRepository struct {
	*Repository
}

func (r *loadBalanceRepository) GetLoadBalances(ctx context.Context, spaceCode, sourceApplication string, targetService *model.ServiceForm) ([]*model.LoadBalance, error) {
	var queryResult []*model.LoadBalance
	baseQuery := func(db *gorm.DB) *gorm.DB {
		return db.Where("enabled > 0")
	}

	db := baseQuery(r.Repository.DB(ctx))
	if !utils.IsEmptyOrBlank(spaceCode) {
		db = db.Where("space_code = ?", spaceCode)
	}
	if !utils.IsEmptyOrBlank(sourceApplication) {
		db = db.Where("source_application = ?", sourceApplication)
	}
	if !utils.IsEmptyOrBlank(targetService.ID) {
		db = db.Where("target_service_id = ?", targetService.ID)
	}
	if err := db.Find(&queryResult).Error; err != nil {
		return nil, err
	}

	if len(queryResult) == 0 && !utils.IsEmptyOrBlank(targetService.ID) {
		if targetService.ApplicationServices != nil && len(targetService.ApplicationServices) > 0 {
			app := ""
			for _, applicationService := range targetService.ApplicationServices {
				if applicationService != nil && applicationService.Role == "provider" && applicationService.Application != nil {
					app = applicationService.Application.Name
					break
				}
			}
			db = baseQuery(r.Repository.DB(ctx)).
				Where("space_code = ?", spaceCode).
				Where("source_application = ?", app).
				Where("target_service_id = ?", targetService.ID)
			if err := db.Find(&queryResult).Error; err != nil {
				return nil, err
			}
		}
	}
	return queryResult, nil
}
