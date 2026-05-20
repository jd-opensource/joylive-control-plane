package server

import (
	"github.com/gin-gonic/gin"
	"github.com/jd-opensource/joylive-control-plane/pkg/log"
	"github.com/jd-opensource/joylive-control-plane/pkg/server/grpc"
	"github.com/spf13/viper"
)

func NewGRPCServer(
	logger *log.Logger,
	conf *viper.Viper,
) *grpc.Server {
	gin.SetMode(gin.DebugMode)
	s := grpc.NewServer(
		logger,
		conf.GetString("sync.type"),
		grpc.WithServerHost(conf.GetString("grpc.host")),
		grpc.WithServerPort(conf.GetInt("grpc.port")),
	)

	return s
}
