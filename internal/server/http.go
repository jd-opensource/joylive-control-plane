package server

import (
	"github.com/gin-gonic/gin"
	apiV1 "github.com/jd-opensource/joylive-control-plane/api/v1"
	"github.com/jd-opensource/joylive-control-plane/docs"
	"github.com/jd-opensource/joylive-control-plane/internal/handler"
	"github.com/jd-opensource/joylive-control-plane/internal/middleware"
	"github.com/jd-opensource/joylive-control-plane/pkg/jwt"
	"github.com/jd-opensource/joylive-control-plane/pkg/log"
	"github.com/jd-opensource/joylive-control-plane/pkg/server/http"
	"github.com/spf13/viper"
	swaggerfiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func NewHTTPServer(
	logger *log.Logger,
	conf *viper.Viper,
	jwt *jwt.JWT,
	allHandler *handler.AllHandler,
	serviceHandler *handler.ServiceHandler,
	spaceHandler *handler.SpaceHandler,
	applicationHandler *handler.ApplicationHandler,
	agentHandler *handler.AgentHandler,
) *http.Server {
	gin.SetMode(gin.DebugMode)
	s := http.NewServer(
		gin.Default(),
		logger,
		http.WithServerHost(conf.GetString("http.host")),
		http.WithServerPort(conf.GetInt("http.port")),
	)

	// swagger doc
	docs.SwaggerInfo.BasePath = "/v1"
	s.GET("/swagger/*any", ginSwagger.WrapHandler(
		swaggerfiles.Handler,
		//ginSwagger.URL(fmt.Sprintf("http://localhost:%d/swagger/doc.json", conf.GetInt("app.http.port"))),
		ginSwagger.DefaultModelsExpandDepth(-1),
		ginSwagger.PersistAuthorization(true),
	))

	s.Use(
		middleware.CORSMiddleware(),
		middleware.ResponseLogMiddleware(logger),
		middleware.RequestLogMiddleware(logger),
		//middleware.SignMiddleware(log),
	)
	s.GET("/", func(ctx *gin.Context) {
		logger.WithContext(ctx).Info("hello")
		apiV1.HandleSuccess(ctx, map[string]interface{}{
			":)": "Service is normal!",
		})
	})

	v1 := s.Group("/v1")
	{
		// No route group has permission
		noAuthRouter := v1.Group("/")
		{
			noAuthRouter.GET("/space/:space/service/:service/version/:version", allHandler.GetAll)
			noAuthRouter.GET("/namespaces", spaceHandler.GetSpaceCodes)
			noAuthRouter.GET("/spaces", spaceHandler.GetSpaces)
			noAuthRouter.GET("/ns/:namespaceId/service/:service/version/:version", serviceHandler.GetService)
			noAuthRouter.GET("/ns/:namespaceId/services", serviceHandler.GetServices)
			noAuthRouter.GET("/application/:application", applicationHandler.GetApplicationByName)
			noAuthRouter.GET("/ns/:namespaceId/application/:application", applicationHandler.GetApplication)
			noAuthRouter.GET("/ns/:namespaceId/application/:application/environments", applicationHandler.GetApplicationEnvironments)
			noAuthRouter.GET("/agentUrl", agentHandler.GetAgentUrl)
		}
	}

	return s
}
