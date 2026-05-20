package service

import (
	"context"

	"github.com/spf13/viper"
)

type AgentService interface {
	GetAgentUrl(ctx context.Context) (string, error)
}

func NewAgentService(
	service *Service,
	conf *viper.Viper,
) AgentService {
	return &agentService{
		Service: service,
		conf:    conf,
	}
}

type agentService struct {
	*Service
	conf *viper.Viper
}

func (s *agentService) GetAgentUrl(ctx context.Context) (string, error) {
	return s.conf.GetString("agent.defaultUrl"), nil
}
