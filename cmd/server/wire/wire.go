//go:build wireinject
// +build wireinject

package wire

import (
	"github.com/google/wire"
	"github.com/jd-opensource/joylive-control-plane/internal/handler"
	"github.com/jd-opensource/joylive-control-plane/internal/repository"
	"github.com/jd-opensource/joylive-control-plane/internal/server"
	"github.com/jd-opensource/joylive-control-plane/internal/service"
	"github.com/jd-opensource/joylive-control-plane/pkg/app"
	"github.com/jd-opensource/joylive-control-plane/pkg/jwt"
	"github.com/jd-opensource/joylive-control-plane/pkg/log"
	"github.com/jd-opensource/joylive-control-plane/pkg/server/grpc"
	"github.com/jd-opensource/joylive-control-plane/pkg/server/http"
	"github.com/spf13/viper"
)

var repositorySet = wire.NewSet(
	repository.NewDB,
	//repository.NewRedis,
	repository.NewRepository,
	repository.NewTransaction,
	repository.NewServiceRepository,
	repository.NewServiceGroupRepository,
	repository.NewServiceAliasRepository,
	repository.NewApplicationRepository,
	// 服务治理
	repository.NewSpaceRepository,
	repository.NewLoadBalanceRepository,
	repository.NewRouteRepository,
	repository.NewLimitRepository,
	repository.NewCircuitBreakRepository,
	repository.NewPermissionRepository,
	repository.NewInvocationRepository,
	repository.NewFaultRepository,
	repository.NewAuthRepository,
	// 泳道
	repository.NewLaneRepository,
)

var serviceSet = wire.NewSet(
	service.NewService,
	service.NewAgentService,
	service.NewSvcService,
	service.NewServiceGroupService,
	service.NewServiceAliasService,
	service.NewApplicationService,
	// 服务治理
	service.NewSpaceService,
	service.NewLoadBalanceService,
	service.NewRouteService,
	service.NewLimitService,
	service.NewCircuitBreakService,
	service.NewPermissionService,
	service.NewInvocationService,
	service.NewFaultService,
	service.NewAuthService,
	service.NewLaneService,
)

var handlerSet = wire.NewSet(
	handler.NewHandler,
	handler.NewAgentHandler,
	handler.NewServiceHandler,
	handler.NewApplicationHandler,
	// 服务治理
	handler.NewSpaceHandler,
	handler.NewAllHandler,
)

var serverSet = wire.NewSet(
	server.NewHTTPServer,
	server.NewJob,
	server.NewTask,
	server.NewGRPCServer,
)

// build App
func newApp(
	httpServer *http.Server,
	grpcServer *grpc.Server,
	job *server.Job,
	task *server.Task,
) *app.App {
	return app.NewApp(
		app.WithServer(httpServer, grpcServer, job, task),
		app.WithName("joylive-control-plane-server"),
	)
}

func NewWire(*viper.Viper, *log.Logger) (*app.App, func(), error) {
	panic(wire.Build(
		repositorySet,
		serviceSet,
		handlerSet,
		serverSet,
		jwt.NewJwt,
		newApp,
	))
}
