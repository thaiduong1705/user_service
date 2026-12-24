package api

import (
	"user_service/docs"
	"user_service/internal/api/middleware"
	healthcheckhandler "user_service/internal/handler/healthcheck"
	userhandler "user_service/internal/handler/user"
	healthcheckrepo "user_service/internal/repository/healthcheck"
	"user_service/internal/repository/ratelimit"
	userrepo "user_service/internal/repository/user"
	healthcheckservice "user_service/internal/service/healthcheck"
	userservice "user_service/internal/service/user"
	"github.com/thaiduong1705/common_pkgs/jwt"
	"github.com/thaiduong1705/common_pkgs/utils"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"gorm.io/gorm"

	_ "user_service/docs"
)

// Engine is the HTTP server of the application.
type Engine interface {
	Start() error
	ServeHTTP(http.ResponseWriter, *http.Request)
}

type engine struct {
	app  *gin.Engine
	cfg  *Config
	rdb  *redis.Client
	db   *gorm.DB
	jwtG jwt.Generator
	jwtV jwt.Validator
}

// NewEngine builds the Engine and registers all routes.
func NewEngine(cfg *Config, rdb *redis.Client, db *gorm.DB, jwtG jwt.Generator, jwtV jwt.Validator) Engine {
	app := gin.Default()
	app.ContextWithFallback = true

	e := &engine{
		app:  app,
		cfg:  cfg,
		rdb:  rdb,
		db:   db,
		jwtG: jwtG,
		jwtV: jwtV,
	}
	e.initRoutes()

	return e
}

// Start runs the HTTP server on the configured port and blocks until it stops.
func (e *engine) Start() error {

	return e.app.Run(":" + e.cfg.Port)
}

// ServeHTTP lets the engine be used as an http.Handler, e.g. with httptest in tests.
func (e *engine) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	e.app.ServeHTTP(w, r)
}

func (e *engine) initRoutes() {
	rtRepo := ratelimit.NewRatelimitRepository(e.rdb)
	rtMid := middleware.NewRateLimit(rtRepo)
	authMid := middleware.NewAuthMiddleware(e.jwtV)

	passwordUtil := utils.NewPasswordUtil()

	healthRepo := healthcheckrepo.NewRepository(e.rdb, e.db)
	healthService := healthcheckservice.NewService(e.cfg.ServiceName, e.cfg.InstanceId, healthRepo)
	healthHandler := healthcheckhandler.NewHandler(healthService)

	userRepo := userrepo.NewRepository(e.db)
	userService := userservice.NewService(userRepo, passwordUtil, e.jwtG)
	userHandler := userhandler.NewHandler(userService, passwordUtil)

	docs.SwaggerInfo.BasePath = e.cfg.BasePath
	e.app.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	e.app.GET("/health-check", healthHandler.Check)

	v1 := e.app.Group("/v1")
	{
		v1.POST("/users/register", userHandler.Register)
		v1.POST("/users/login", userHandler.Login)
	}

	privateV1 := e.app.Group("/v1", authMid.Auth(), rtMid.CheckRateLimit())
	{
		privateV1.GET("/self/info", userHandler.GetMyInfo)
		privateV1.PUT("/self/info", userHandler.UpdateMyInfo)
	}
}
