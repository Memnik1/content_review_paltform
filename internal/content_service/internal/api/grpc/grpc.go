package grpc

import (
	"emperror.dev/errors"
	"fmt"
	googleGrpc "google.golang.org/grpc"
	"google.golang.org/grpc/health"
	"google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/keepalive"
	"log/slog"
	"net"
	"time"
)

type Grpc struct {
	server *googleGrpc.Server
	port   string
}

func NewGrpcServer(port string) *Grpc {
	s := googleGrpc.NewServer(
		googleGrpc.KeepaliveParams(keepalive.ServerParameters{
			MaxConnectionIdle: time.Minute,
			Timeout:           time.Second,
			MaxConnectionAge:  time.Minute,
			Time:              time.Minute,
		}),
	)
	healthServer := health.NewServer()
	grpc_health_v1.RegisterHealthServer(s, healthServer)
	return &Grpc{
		server: s,
		port:   port,
	}
}

func (s *Grpc) GetServer() *googleGrpc.Server {
	return s.server
}

func (s *Grpc) RunGrpcServer(
	configGrpc ...func(grpcServer *googleGrpc.Server),
) error {
	addr := fmt.Sprintf(":%s", s.port)
	l, err := net.Listen("tcp", addr)
	if err != nil {
		return errors.WrapIf(err, "net.Listen")
	}
	if len(configGrpc) > 0 {
		grpcFunc := configGrpc[0]
		if grpcFunc != nil {
			grpcFunc(s.server)
		}
	}
	slog.Info(fmt.Sprintf("[grpcServer.RunGrpcServer] gRPC server is listening on port: %s", s.port))
	err = s.server.Serve(l)
	if err != nil {
		slog.Info(
			fmt.Sprintf(
				"[grpcServer_RunGrpcServer.Serve] grpc server serve error: %+v",
				err,
			),
		)
	}
	return err
}

func (s *Grpc) GracefulShutdown() {
	s.server.Stop()
	s.server.GracefulStop()
}
