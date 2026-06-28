package server

import (
	"context"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"google.golang.org/grpc"
	pb "searchcloud233-server/proto"
	"searchcloud233-server/internal/config"
	"searchcloud233-server/internal/observability"
)

type Server struct {
	cfg     *config.Config
	grpcSrv *grpc.Server
	httpSrv *http.Server
	ln      net.Listener
	metrics *observability.Metrics
	logger  *observability.Logger
}

func New(cfg *config.Config) *Server {
	return &Server{
		cfg:     cfg,
		metrics: observability.NewMetrics(),
		logger:  observability.NewLogger("info"),
	}
}

func (s *Server) Start() error {
	if err := s.cfg.Validate(); err != nil {
		return err
	}

	s.logger.Info("starting server", "addr", s.cfg.Server.Addr)

	var err error
	s.ln, err = net.Listen("tcp", s.cfg.Server.Addr)
	if err != nil {
		return err
	}

	s.grpcSrv = grpc.NewServer()
	grpcServer := NewGRPCServer()
	pb.RegisterSearchCloudServer(s.grpcSrv, grpcServer)

	gateway := NewRESTGateway(grpcServer)
	restAddr := s.cfg.Server.RESTAddr
	if restAddr == "" {
		restAddr = ":8080"
	}
	s.httpSrv = &http.Server{
		Addr:    restAddr,
		Handler: gateway.Handler(),
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	go func() {
		s.logger.Info("gRPC listening", "addr", s.cfg.Server.Addr)
		if err := s.grpcSrv.Serve(s.ln); err != nil {
			s.logger.Error("gRPC serve failed", "error", err)
		}
	}()

	go func() {
		s.logger.Info("REST listening", "addr", restAddr)
		if err := s.httpSrv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			s.logger.Error("REST serve failed", "error", err)
		}
	}()

	return nil
}

func (s *Server) Stop() {
	s.logger.Info("shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := s.httpSrv.Shutdown(ctx); err != nil {
		s.logger.Error("HTTP shutdown error", "error", err)
	}

	s.grpcSrv.GracefulStop()
	s.logger.Info("server stopped")
}

func Run(cfg *config.Config) {
	srv := New(cfg)
	if err := srv.Start(); err != nil {
		log.Fatalf("server start: %v", err)
	}

	ch := make(chan os.Signal, 1)
	signal.Notify(ch, syscall.SIGINT, syscall.SIGTERM)
	sig := <-ch

	srv.logger.Info("received signal", "signal", sig)
	srv.Stop()
}
