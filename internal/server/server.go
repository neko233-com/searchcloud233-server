package server

import (
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"google.golang.org/grpc"
	pb "searchcloud233-server/proto"
	"searchcloud233-server/internal/config"
)

type Server struct {
	cfg     *config.Config
	grpcSrv *grpc.Server
	httpSrv *http.Server
	ln      net.Listener
}

func New(cfg *config.Config) *Server {
	return &Server{cfg: cfg}
}

func (s *Server) Start() error {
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
	}

	go func() {
		log.Printf("SearchCloud233 gRPC listening on %s", s.cfg.Server.Addr)
		if err := s.grpcSrv.Serve(s.ln); err != nil {
			log.Fatalf("grpc serve: %v", err)
		}
	}()

	go func() {
		log.Printf("SearchCloud233 REST listening on %s", restAddr)
		if err := s.httpSrv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Printf("REST serve: %v", err)
		}
	}()

	return nil
}

func (s *Server) Stop() {
	s.grpcSrv.GracefulStop()
}

func Run(cfg *config.Config) {
	srv := New(cfg)
	if err := srv.Start(); err != nil {
		log.Fatalf("server start: %v", err)
	}

	ch := make(chan os.Signal, 1)
	signal.Notify(ch, syscall.SIGINT, syscall.SIGTERM)
	<-ch

	srv.Stop()
	log.Println("server stopped")
}
