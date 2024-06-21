package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"

	_ "github.com/ravichandra-eluri/grpc-gateway-patterns/internal/codec"
	"github.com/ravichandra-eluri/grpc-gateway-patterns/internal/orders"
)

func main() {
	httpAddr  := flag.String("http-addr", ":8080", "HTTP gateway listen address")
	grpcAddr  := flag.String("grpc-addr", "localhost:9090", "Upstream gRPC server address")
	flag.Parse()

	log, _ := zap.NewProduction()
	defer log.Sync()

	//nolint:staticcheck
	conn, err := grpc.Dial(*grpcAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatal("dial gRPC server failed", zap.Error(err))
	}
	defer conn.Close()

	client := orders.NewClient(conn)
	mux := http.NewServeMux()

	// POST /v1/orders → CreateOrder
	mux.HandleFunc("POST /v1/orders", func(w http.ResponseWriter, r *http.Request) {
		var req orders.CreateOrderRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, err)
			return
		}
		resp, err := client.CreateOrder(forwardAuth(r), &req)
		writeJSON(w, resp, err)
	})

	// GET /v1/orders/{order_id} → GetOrder
	mux.HandleFunc("GET /v1/orders/{order_id}", func(w http.ResponseWriter, r *http.Request) {
		req := &orders.GetOrderRequest{OrderID: r.PathValue("order_id")}
		resp, err := client.GetOrder(forwardAuth(r), req)
		writeJSON(w, resp, err)
	})

	// GET /v1/orders → ListOrders
	mux.HandleFunc("GET /v1/orders", func(w http.ResponseWriter, r *http.Request) {
		req := &orders.ListOrdersRequest{
			CustomerID: r.URL.Query().Get("customer_id"),
		}
		resp, err := client.ListOrders(forwardAuth(r), req)
		writeJSON(w, resp, err)
	})

	srv := &http.Server{Addr: *httpAddr, Handler: mux}

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)

	go func() {
		log.Info("HTTP gateway listening", zap.String("addr", *httpAddr), zap.String("upstream", *grpcAddr))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Error("gateway error", zap.Error(err))
		}
	}()

	<-quit
	log.Info("shutting down gateway")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	srv.Shutdown(ctx)
}

// forwardAuth passes the HTTP Authorization header as gRPC metadata.
func forwardAuth(r *http.Request) context.Context {
	token := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
	if token == "" {
		return r.Context()
	}
	return metadata.AppendToOutgoingContext(r.Context(), "authorization", fmt.Sprintf("Bearer %s", token))
}

func writeJSON(w http.ResponseWriter, v any, err error) {
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, code int, err error) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
}
