package main

import (
	"flag"
	"net"
	"os"
	"os/signal"
	"syscall"

	"go.uber.org/zap"
	"google.golang.org/grpc"

	_ "github.com/ravichandra-eluri/grpc-gateway-patterns/internal/codec"
	"github.com/ravichandra-eluri/grpc-gateway-patterns/internal/orders"
	"github.com/ravichandra-eluri/grpc-gateway-patterns/interceptors"
)

func main() {
	addr      := flag.String("addr", ":9090", "gRPC listen address")
	jwtSecret := flag.String("jwt-secret", "change-me-in-production", "JWT signing secret")
	flag.Parse()

	log, _ := zap.NewProduction()
	defer log.Sync()

	srv := grpc.NewServer(
		grpc.ChainUnaryInterceptor(
			interceptors.UnaryLogging(log),
			interceptors.UnaryAuth(*jwtSecret),
		),
	)

	orders.RegisterServer(srv, orders.NewService())

	lis, err := net.Listen("tcp", *addr)
	if err != nil {
		log.Fatal("listen failed", zap.Error(err))
	}

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)

	go func() {
		log.Info("gRPC server listening", zap.String("addr", *addr))
		if err := srv.Serve(lis); err != nil {
			log.Error("server error", zap.Error(err))
		}
	}()

	<-quit
	log.Info("shutting down gRPC server")
	srv.GracefulStop()
}
