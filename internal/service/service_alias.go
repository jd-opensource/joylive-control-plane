package service

import (
	"context"

	"github.com/jd-opensource/joylive-control-plane/internal/model"
	"github.com/jd-opensource/joylive-control-plane/internal/repository"
)

type ServiceAliasService interface {
	GetServiceAliases(ctx context.Context, serviceId string) ([]*model.ServiceAlias, error)
}

func NewServiceAliasService(
	service *Service,
	serviceAliasRepository repository.ServiceAliasRepository,
) ServiceAliasService {
	return &serviceAliasService{
		Service:                service,
		serviceAliasRepository: serviceAliasRepository,
	}
}

type serviceAliasService struct {
	*Service
	serviceAliasRepository repository.ServiceAliasRepository
}

func (s *serviceAliasService) GetServiceAliases(ctx context.Context, serviceId string) ([]*model.ServiceAlias, error) {
	return s.serviceAliasRepository.GetServiceAliases(ctx, serviceId)
}
