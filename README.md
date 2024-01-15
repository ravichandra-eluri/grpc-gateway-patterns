# grpc-gateway-patterns

Production-ready gRPC + REST API patterns in Go — Protobuf definitions, HTTP/REST gateway, JWT auth interceptor, request logging, and Kubernetes deployment manifests.

---

## Architecture

```
Client (REST)                Client (gRPC)
      │  HTTP/JSON                 │  gRPC
      ▼                            ▼
┌──────────────┐           ┌──────────────────┐
│  HTTP Gateway│──gRPC────▶│   gRPC Server    │
│  :8080       │           │   :9090          │
└──────────────┘           │                  │
                           │  ┌────────────┐  │
                           │  │ UnaryAuth  │  │
                           │  │ (JWT)      │  │
                           │  ├────────────┤  │
                           │  │ UnaryLog   │  │
                           │  │ (zap)      │  │
                           │  ├────────────┤  │
                           │  │ OrderSvc   │  │
                           │  │ (in-memory)│  │
                           │  └────────────┘  │
                           └──────────────────┘
```

---

## Features

- **gRPC service** with manually-defined `ServiceDesc` — mirrors protoc-gen-go output without code generation
- **REST gateway** — HTTP/JSON proxy that translates to gRPC calls and forwards auth headers
- **JWT auth interceptor** — validates Bearer tokens on every RPC via gRPC metadata
- **Logging interceptor** — structured per-request logs with method, duration, and status code
- **Chain interceptors** — shows how to compose multiple `UnaryServerInterceptor` functions
- **JSON gRPC codec** — demonstrates custom codec registration to use plain Go structs over gRPC
- **Kubernetes manifests** — separate Deployments and Services for gRPC server and HTTP gateway

---

## Quick Start

### Run gRPC server

```bash
make run-server
# listening on :9090
```

### Run HTTP gateway (in another terminal)

```bash
make run-gateway
# listening on :8080, forwarding to localhost:9090
```

### Generate a token (for testing)

```bash
# Generate a test JWT (HS256, secret: dev-secret)
JWT=$(go run ./tools/token/main.go 2>/dev/null || \
  python3 -c "import base64,json,hmac,hashlib,time; \
  h=base64.urlsafe_b64encode(b'{\"alg\":\"HS256\",\"typ\":\"JWT\"}').rstrip(b'=').decode(); \
  p=base64.urlsafe_b64encode(json.dumps({'sub':'user1','exp':int(time.time())+3600}).encode()).rstrip(b'=').decode(); \
  s=base64.urlsafe_b64encode(hmac.new(b'dev-secret',f'{h}.{p}'.encode(),hashlib.sha256).digest()).rstrip(b'=').decode(); \
  print(f'{h}.{p}.{s}')")
```

### Call via REST

```bash
# Create an order
curl -X POST http://localhost:8080/v1/orders \
  -H "Authorization: Bearer $JWT" \
  -H "Content-Type: application/json" \
  -d '{"customer_id": "cust_123", "amount": 49.99}'

# Get an order
curl http://localhost:8080/v1/orders/ord_123456789 \
  -H "Authorization: Bearer $JWT"

# List orders
curl "http://localhost:8080/v1/orders?customer_id=cust_123" \
  -H "Authorization: Bearer $JWT"
```

---

## API

| Method | REST endpoint | gRPC method |
|--------|---------------|-------------|
| `POST` | `/v1/orders` | `OrderService/CreateOrder` |
| `GET` | `/v1/orders/{order_id}` | `OrderService/GetOrder` |
| `GET` | `/v1/orders?customer_id=` | `OrderService/ListOrders` |

All endpoints require `Authorization: Bearer <jwt>` header.

---

## Project Structure

```
grpc-gateway-patterns/
├── proto/
│   └── orders/v1/orders.proto       # Protobuf source of truth
├── internal/
│   ├── codec/
│   │   └── json.go                  # JSON gRPC codec (overrides default)
│   └── orders/
│       ├── types.go                 # Request/response types (proto-generated in prod)
│       ├── service.go               # Business logic — in-memory order store
│       └── grpc.go                  # ServiceDesc, handlers, gRPC client
├── interceptors/
│   ├── auth.go                      # JWT UnaryServerInterceptor
│   └── logging.go                   # Structured logging UnaryServerInterceptor
├── cmd/
│   ├── server/main.go               # gRPC server entrypoint
│   └── gateway/main.go              # HTTP gateway entrypoint
├── deploy/
│   ├── grpc-server.yaml             # K8s Deployment + Service for gRPC
│   └── gateway.yaml                 # K8s Deployment + Service for HTTP gateway
├── Dockerfile
├── Makefile
└── go.mod
```

---

## Key Patterns Demonstrated

**1. gRPC ServiceDesc without code generation**
Manually define `grpc.ServiceDesc` with handler functions — exactly what `protoc-gen-go` generates, written explicitly for learning.

**2. Interceptor chaining**
```go
grpc.ChainUnaryInterceptor(
    interceptors.UnaryLogging(log),
    interceptors.UnaryAuth(jwtSecret),
)
```

**3. Auth header forwarding (gateway → gRPC)**
HTTP `Authorization` header is propagated as gRPC metadata so the auth interceptor on the server side validates it transparently.

**4. Custom gRPC codec**
Registering a JSON codec under the `"proto"` name lets plain Go structs be used as gRPC message types — useful for services that don't use protobuf.

---

## Roadmap

- [ ] TLS for both gRPC server and HTTP gateway
- [ ] gRPC server reflection (for grpcurl)
- [ ] Rate limiting interceptor
- [ ] Prometheus metrics interceptor
- [ ] Server-side streaming example (watch orders)

---

## Author

**Ravi Chandra Eluri** — Sr. Golang Engineer · Kubernetes · OpenTelemetry  
[GitHub](https://github.com/ravichandra-eluri)
