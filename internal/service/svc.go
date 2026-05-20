package service

import (
	"github.com/jd-opensource/joylive-control-plane/internal/repository"
	"github.com/jd-opensource/joylive-control-plane/pkg/jwt"
	"github.com/jd-opensource/joylive-control-plane/pkg/log"
	"github.com/spf13/viper"
)

type Service struct {
	conf   *viper.Viper
	logger *log.Logger
	jwt    *jwt.JWT
	tm     repository.Transaction
}

func NewService(
	conf *viper.Viper,
	logger *log.Logger,
	jwt *jwt.JWT,
	tm repository.Transaction,
) *Service {
	return &Service{
		conf:   conf,
		logger: logger,
		jwt:    jwt,
		tm:     tm,
	}
}
