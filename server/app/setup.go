package app

import (
	"fmt"
	"os"
	"strings"
	"time"

	"tuneslap/config"
	"tuneslap/database"
	"tuneslap/router"
	"tuneslap/seed"
	"tuneslap/tasks"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/compress"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/healthcheck"
	"github.com/gofiber/fiber/v2/middleware/helmet"
	"github.com/gofiber/fiber/v2/middleware/limiter"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
)

// SetupApp configures and returns a Fiber app instance without starting the server
func SetupApp() (*fiber.App, error) {
	// load env
	err := config.LoadENV()
	if err != nil {
		return nil, fmt.Errorf("error loading env: %w", err)
	}

	// validate required config
	err = config.ValidateRequiredConfig()
	if err != nil {
		return nil, fmt.Errorf("config validation failed: %w", err)
	}

	// start database
	err = database.StartMongoDB()
	if err != nil {
		return nil, fmt.Errorf("error starting MongoDB: %w", err)
	}

	// start redis
	database.InitRedis()

	// start asynq client
	tasks.InitClient()

	// seed demo data if in demo mode
	err = seed.EnsureDemoData()
	if err != nil {
		return nil, fmt.Errorf("error seeding demo data: %w", err)
	}

	// seed E2E test data if in E2E test mode
	err = seed.EnsureE2EData()
	if err != nil {
		return nil, fmt.Errorf("error seeding E2E test data: %w", err)
	}

	// create app
	app := fiber.New()

	// configure timeouts
	app.Server().ReadTimeout = 10 * time.Second
	app.Server().WriteTimeout = 10 * time.Second

	// attach middleware
	attachMiddleware(app)

	// setup routes
	router.SetupRoutes(app)

	return app, nil
}

// SetupAndRunApp sets up the app and starts the server
func SetupAndRunApp() error {
	app, err := SetupApp()
	if err != nil {
		return err
	}

	// defer closing services
	defer func() {
		database.CloseMongoDB()
		database.CloseRedis()
		tasks.CloseClient()
		tasks.CloseScheduler()
	}()

	// start the background worker in a goroutine
	go tasks.StartWorker()

	// start the scheduler in a goroutine (only runs in demo mode)
	go tasks.StartScheduler()

	// get the port and start
	port := os.Getenv("PORT")
	if port == "" {
		port = "8082" // default port
	}

	return app.Listen(":" + port)
}

// rateLimitMax is the number of requests one client may make per 30 seconds.
// The E2E suite drives every test from one address, so it gets a higher limit.
func rateLimitMax() int {
	if config.IsE2ETestMode() {
		return 1000
	}
	return 30
}

// attachMiddleware attaches all middleware to the Fiber app
func attachMiddleware(app *fiber.App) {
	// recover middleware - returns JSON error responses for API routes
	app.Use(recover.New(recover.Config{
		EnableStackTrace: true,
		StackTraceHandler: func(c *fiber.Ctx, e interface{}) {
			// Log the error with stack trace
			fmt.Printf("[Panic Recovery] %v\n", e)
		},
	}))

	// logger middleware
	app.Use(logger.New(logger.Config{
		Format:     "[${ip}]:${port} ${status} - ${method} ${path} ${latency}\n",
		TimeFormat: "2006-01-02 15:04:05",
		TimeZone:   "America/New_York",
	}))

	// cors middleware
	app.Use(cors.New(cors.Config{
		AllowOrigins:     config.GetCORSAllowedOrigins(),
		AllowHeaders:     "Origin, Content-Type, Accept, Authorization",
		AllowCredentials: true,
	}))

	// rate limit middleware
	app.Use(limiter.New(limiter.Config{
		Max:               rateLimitMax(),
		KeyGenerator:      clientIPKey(os.Getenv("TRUSTED_PROXIES")),
		Expiration:        30 * time.Second,
		LimiterMiddleware: limiter.SlidingWindow{},
	}))

	// compress responses middleware
	app.Use(compress.New(compress.Config{
		Level: compress.LevelBestSpeed,
	}))

	// helmet middleware
	app.Use(helmet.New())

	// healthcheck middleware
	app.Use(healthcheck.New())

	// accept json on api routes middleware
	app.Use(func(c *fiber.Ctx) error {
		// if path contains /api
		if strings.Contains(c.Path(), "/api") {
			c.Accepts("application/json")
			return c.Next()
		}
		return c.Next()
	})
}
