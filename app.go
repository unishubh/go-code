package main

import (
	"go-code/api"
	"go-code/async"
	"go-code/config"
	"go-code/infrastructure/workerpool"
	"go-code/repositories"
	"go-code/service"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

type App struct {
	router    *gin.Engine
	myService service.BookingService
	cfg       *config.AppConfig
}

func NewApp(router *gin.Engine, bookingService service.Service, cfg *config.AppConfig) *App {
	if cfg == nil {
		cfg = config.DefaultConfig()
	}
	app := &App{
		router:    router,
		myService: &bookingService,
		cfg:       cfg,
	}
	app.registerRoutes()
	return app
}

func (app *App) Run(addr string) error {
	if addr == "" {
		addr = app.cfg.Port
	}
	return app.router.Run(addr)
}

func CORSMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	}
}

func (app *App) registerRoutes() {
	handler := api.NewHandler(app.myService)

	router := app.router
	router.Use(CORSMiddleware())

	router.GET("/api/service1", handler.PerformBusinessLogic)

	v1 := router.Group("/api/v1")
	{
		booking := v1.Group("/booking")
		booking.GET("/status", handler.HealthCheck)

		// Add new feature route groups here during development.

		booking.POST("/", handler.CreateBooking)
		booking.GET("/:id", handler.GetBooking)
		booking.PUT("/assign", handler.AssignChauffer)
	}
}

func InitializeApp() (*App, error) {
	defaultLogger := logrus.New()

	appConfig, err := config.LoadConfig(defaultLogger)
	if err != nil {
		return nil, err
	}

	if appConfig.Mode == gin.ReleaseMode {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.Default()

	// var repo repositories.DBCalls
	// if appConfig.DbConfig != nil && appConfig.DbConfig.Hostname != "" {
	// 	dbCfg := appConfig.DbConfig
	// 	db, err := datastore.GetDatastore(
	// 		dbCfg.Hostname,
	// 		dbCfg.Username,
	// 		dbCfg.Password,
	// 		dbCfg.Database,
	// 		dbCfg.Port,
	// 		dbCfg.MaxOpenConnections,
	// 		defaultLogger,
	// 	)
	// 	if err != nil {
	// 		return nil, err
	// 	}
	pool := workerpool.NewPool(5, 2)
	repo := repositories.NewRepository()
	//}

	myService := service.NewService(repo, appConfig.Name, &pool)
	asyncHanlder := async.NewHandler(myService)

	pool.Start(asyncHanlder)
	return NewApp(router, *myService, appConfig), nil
}
