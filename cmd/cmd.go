package cmd

import (
	"log/slog"
	"os"

	"github.com/naufalhakim23/go-service-template/config"
	"github.com/naufalhakim23/go-service-template/internal/app/repository"
	"github.com/naufalhakim23/go-service-template/internal/app/server"
	"github.com/naufalhakim23/go-service-template/internal/app/service"
	"github.com/naufalhakim23/go-service-template/internal/pkg"
	"github.com/naufalhakim23/go-service-template/migrations"
	"github.com/naufalhakim23/go-service-template/pkg/driver"
)

// Execute is the composition root: everything is constructed here and passed
// down, so no package reaches for a global.
func Execute() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	cfg, err := config.LoadConfiguration(".env")
	if err != nil {
		logger.Error("failed to load configuration", "error", err)
		os.Exit(1)
	}

	logger = logger.With("app", cfg.Application.Name, "env", cfg.Application.Env)

	db, err := driver.NewPostgresDatabaseDriver(driver.PostgresOption{
		DSN:             cfg.Database.DSN,
		MaxOpenConns:    cfg.Database.MaxOpenConns,
		MaxIdleConns:    cfg.Database.MaxIdleConns,
		ConnMaxLifetime: cfg.Database.ConnMaxLifetime,
	})
	if err != nil {
		logger.Error("failed to connect to database", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	if err := migrations.Run(db); err != nil {
		logger.Error("failed to run migrations", "error", err)
		os.Exit(1)
	}

	options := pkg.OptionsApplication{
		Config: cfg,
		DB:     db,
		Logger: logger,
	}

	repo := repositoryConnector(repository.RepositoryOption{OptionsApplication: options})

	svc := serviceConnector(service.ServiceOption{
		OptionsApplication: options,
		Repository:         repo,
	})

	server.NewServer(options, svc).ServerRun()
}

func repositoryConnector(opt repository.RepositoryOption) *repository.Repository {
	return &repository.Repository{
		Item: repository.InitiateItemRepository(opt),
	}
}

func serviceConnector(opt service.ServiceOption) *service.Service {
	return &service.Service{
		Item: service.InitiateItemService(opt),
	}
}
