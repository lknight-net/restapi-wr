package app

import (
	"context"
	"fmt"
	"os/signal"
	"restapi-watermark-remove/config"
	"restapi-watermark-remove/internal/database"
	"restapi-watermark-remove/internal/jwt"
	"restapi-watermark-remove/internal/logger"
	"restapi-watermark-remove/internal/repository"
	"restapi-watermark-remove/internal/server"
	"restapi-watermark-remove/internal/service"
	"syscall"
	"time"
)

func Run(cfg *config.Config) error {

	ctx, stop := signal.NotifyContext(
		context.Background(),
		syscall.SIGINT,
		syscall.SIGTERM,
	)
	defer stop()

	customLog := logger.NewLogger(cfg.Log.Level)

	customLog.Info("ИЗМЕНИТЬ В МИГРАЦИИ isEmailConfirmation НА false ПРИ РЕЛИЗЕ")

	db, err := database.ParseConfig(cfg.Database.User, cfg.Database.Password,
		cfg.Database.Host, cfg.Database.Port,
		cfg.Database.DatabaseName)
	if err != nil {
		customLog.ErrorContext(ctx, "failed to parse database config", "error", err)
		return fmt.Errorf("error parsing database config: %s", err)
	}

	db.SetMaxConns(cfg.Database.MaxConns)
	db.SetMaxIdleTime(cfg.Database.MaxIdleConns)
	db.SetMaxLifeTime(cfg.Database.MaxLifeTime)
	db.SetMinConns(cfg.Database.MinConns)

	db, err = db.Run(ctx)
	if err != nil {
		customLog.ErrorContext(ctx, "failed to run database", "error", err)
		return fmt.Errorf("error run database: %s", err)
	}

	//migrate, err := database.NewMigrator(cfg.Database.User, cfg.Database.Password,
	//	cfg.Database.Host, cfg.Database.Port,
	//	cfg.Database.DatabaseName)
	//if err != nil {
	//	customLog.ErrorContext(ctx, "failed to create migrator", "error", err)
	//}
	//
	//err = migrate.Up()
	//if err != nil {
	//	customLog.ErrorContext(ctx, "failed to up migrations: ", err)
	//}
	//
	//defer func(migrator *database.Migrator) {
	//	err := migrate.Close()
	//	if err != nil {
	//		customLog.ErrorContext(ctx, "failed to close migrations", "error", err)
	//	}
	//}(migrate)

	defer db.Close()

	jwtManager := jwt.NewJWTManager(cfg.JWT.Secret, cfg.JWT.ExpAccess, cfg.JWT.ExpRefresh)

	repos := repository.NewRepository(db.Pool, customLog)
	srvc := service.NewService(repos, cfg.SHA256.Salt, jwtManager, customLog)

	rout := server.NewRouter(srvc, jwtManager, customLog)

	httpServer := server.NewServer(cfg.Http.Port, rout)
	httpServer.SetIdleTimeout(cfg.Http.IdleTimeout)
	httpServer.SetReadTimeout(cfg.Http.ReadTimeout)
	httpServer.SetWriteTimeout(cfg.Http.WriteTimeout)

	serverErr := make(chan error, 1)

	go func() {
		serverErr <- httpServer.Run()
	}()

	select {
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(
			context.Background(),
			10*time.Second,
		)
		defer cancel()

		if err := httpServer.Shutdown(shutdownCtx); err != nil {
			customLog.ErrorContext(shutdownCtx, "failed to shutdown http server", "error", err)
			return fmt.Errorf("shutdown http server: %w", err)
		}

		return nil

	case err := <-serverErr:
		if err != nil {
			customLog.Error("error in http server", "error", err)
			return fmt.Errorf("http server stopped: %w", err)
		}
		return nil
	}
}
