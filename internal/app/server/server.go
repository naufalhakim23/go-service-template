package server

import (
	"context"
	"errors"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"

	"github.com/naufalhakim23/go-service-template/internal/app/handler"
	"github.com/naufalhakim23/go-service-template/internal/app/service"
	"github.com/naufalhakim23/go-service-template/internal/pkg"
)

const shutdownTimeout = 15 * time.Second

type IServer interface {
	ServerRun()
	Handler() *echo.Echo
}

type Server struct {
	option pkg.OptionsApplication
	svc    *service.Service
}

func NewServer(opt pkg.OptionsApplication, svc *service.Service) IServer {
	return &Server{option: opt, svc: svc}
}

// Handler builds the routed Echo instance. Tests mount this directly instead of
// binding a port.
func (s *Server) Handler() *echo.Echo {
	e := echo.New()
	e.Use(middleware.Recover())
	e.Use(middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins: []string{"*"},
		AllowHeaders: []string{echo.HeaderOrigin, echo.HeaderContentType, echo.HeaderAccept},
	}))

	Router(handler.HandlerOptions{
		OptionsApplication: s.option,
		Service:            s.svc,
	}, e)

	return e
}

// ServerRun serves until SIGINT or SIGTERM, then drains in-flight requests.
func (s *Server) ServerRun() {
	address := ":" + s.option.Config.Application.Port
	httpServer := &http.Server{
		Addr:    address,
		Handler: s.Handler(),
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	go func() {
		s.option.Logger.Info("server listening", "address", address)

		if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			s.option.Logger.Error("failed to start server", "error", err)
			stop()
		}
	}()

	<-ctx.Done()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()

	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		s.option.Logger.Error("shutdown failed", "error", err)
		return
	}

	s.option.Logger.Info("server shut down gracefully")
}
